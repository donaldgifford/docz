//go:build integration

// Package e2e holds the Phase 2 end-to-end proof: a fixture repo hand-onboarded
// through the real ingest pipeline into a real Postgres, then served by the real
// httpapi read endpoints. Only GitHub is faked (an in-memory RepoFetcher), so
// the test is hermetic while exercising fetch → parse → map → reconcile → serve.
package e2e

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/donaldgifford/docz/v2/internal/authorize"
	"github.com/donaldgifford/docz/v2/internal/httpapi"
	"github.com/donaldgifford/docz/v2/internal/ingest"
	"github.com/donaldgifford/docz/v2/internal/store"
)

var (
	testStore *store.Store
	testMux   http.Handler
)

func TestMain(m *testing.M) {
	os.Exit(runMain(m))
}

func runMain(m *testing.M) int {
	ctx := context.Background()

	ctr, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("docz_api"),
		postgres.WithUsername("docz"),
		postgres.WithPassword("secret"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Printf("start postgres: %v", err)
		return 1
	}
	defer func() {
		if terr := ctr.Terminate(ctx); terr != nil {
			log.Printf("terminate container: %v", terr)
		}
	}()

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Printf("connection string: %v", err)
		return 1
	}
	if err := store.Migrate(ctx, dsn); err != nil {
		log.Printf("migrate: %v", err)
		return 1
	}
	pool, err := store.NewPool(ctx, dsn)
	if err != nil {
		log.Printf("pool: %v", err)
		return 1
	}
	defer pool.Close()

	testStore = store.NewStore(pool)

	r := chi.NewRouter()
	httpapi.NewHandler(testStore).Mount(r, authorize.Middleware(authorize.NewAllReposAuthorizer(testStore)))
	testMux = r

	return m.Run()
}

// staticFetcher is an in-memory ingest.RepoFetcher returning a fixed snapshot.
type staticFetcher struct{ snap *ingest.RepoSnapshot }

func (f staticFetcher) FetchHead(_ context.Context, owner, name string) (*ingest.RepoHead, error) {
	return headOf(f.snap, owner, name), nil
}

func (f staticFetcher) FetchFiles(context.Context, *ingest.RepoHead) (*ingest.RepoSnapshot, error) {
	return f.snap, nil
}

// headOf is what FetchHead would have returned before snap was read.
func headOf(snap *ingest.RepoSnapshot, owner, name string) *ingest.RepoHead {
	return &ingest.RepoHead{
		Owner: owner, Name: name, HeadSHA: snap.HeadSHA, DefaultBranch: snap.DefaultBranch,
		ConfigYAML: snap.ConfigYAML, ConfigSHA: "config-" + snap.HeadSHA,
	}
}

const fixtureConfig = `---
docs_dir: docs
types:
  frameworks:
    enabled: true
    dir: frameworks
    id_prefix: FW
    id_width: 4
    statuses:
      - Draft
      - Adopted
    aliases:
      - fw
      - framework
`

func doc(id, title, body string) []byte {
	return docCreated(id, title, body, "2026-07-01")
}

// docCreated builds a fixture document with an explicit frontmatter date, for
// tests that need documents to differ by their authored date. One reconcile
// is one transaction, so every document a single ingest writes shares an
// updated_at to the microsecond — created is the only date that can vary
// within one onboard.
func docCreated(id, title, body, created string) []byte {
	return []byte("---\nid: " + id + "\ntitle: " + title +
		"\nstatus: Draft\nauthor: Jane\ncreated: " + created + "\n---\n\n" + body + "\n")
}

// fixtureOwner is the owner all fixture repos share.
const fixtureOwner = "acme"

// onboard seeds an installation and runs one ingest of snap for fixtureOwner/name.
func onboard(t *testing.T, name string, instID int64, snap *ingest.RepoSnapshot) store.ReconcileResult {
	t.Helper()
	if err := testStore.UpsertInstallation(t.Context(), store.InstallationInput{
		ID: instID, AccountLogin: fixtureOwner, AccountType: "Organization",
	}); err != nil {
		t.Fatalf("seed installation: %v", err)
	}
	res, err := ingest.NewService(testStore, staticFetcher{snap: snap}, nil).Run(t.Context(), instID, fixtureOwner, name)
	if err != nil {
		t.Fatalf("ingest %s/%s: %v", fixtureOwner, name, err)
	}
	return res.ReconcileResult
}

// getJSON GETs path against the real mux and decodes the body into dst.
func getJSON(t *testing.T, path string, dst any) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
	rec := httptest.NewRecorder()
	testMux.ServeHTTP(rec, req)
	if dst != nil && rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
			t.Fatalf("decode %s: %v (body %q)", path, err, rec.Body.String())
		}
	}
	return rec.Code
}

func TestE2EOnboardAndServe(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // hermetic doczcfg.Load

	snap := &ingest.RepoSnapshot{
		HeadSHA:       "head-1",
		DefaultBranch: "main",
		ConfigYAML:    []byte(fixtureConfig),
		ChangelogMD:   []byte("# Changelog\n"),
		ChangelogSHA:  "cl-1",
		Blobs: []ingest.BlobEntry{
			{Path: "docs/frameworks/0001-intro.md", GitSHA: "g1", Content: doc("FW-0001", "Intro", "# Intro")},
			{Path: "docs/frameworks/0002-next.md", GitSHA: "g2", Content: doc("FW-0002", "Next", "# Next")},
		},
	}
	res := onboard(t, "serve", 900, snap)
	if res.DocsUpserted != 2 || res.TypesUpserted != 1 {
		t.Fatalf("onboard result = %+v, want 2 docs / 1 type", res)
	}

	t.Run("repo list and detail", func(t *testing.T) {
		var list struct {
			Repos []struct{ Repo string } `json:"repos"`
		}
		if code := getJSON(t, "/api/v1/repos", &list); code != http.StatusOK {
			t.Fatalf("list repos status = %d", code)
		}
		if !containsRepo(list.Repos, "acme/serve") {
			t.Errorf("repo list %+v missing acme/serve", list.Repos)
		}

		var detail struct {
			Repo          string                  `json:"repo"`
			LastSyncedSHA string                  `json:"last_synced_sha"`
			Config        json.RawMessage         `json:"config_snapshot"`
			Types         []struct{ Name string } `json:"types"`
		}
		if code := getJSON(t, "/api/v1/repos/acme/serve", &detail); code != http.StatusOK {
			t.Fatalf("repo detail status = %d", code)
		}
		if detail.LastSyncedSHA != "head-1" || len(detail.Types) != 1 || len(detail.Config) == 0 {
			t.Errorf("detail = %+v", detail)
		}

		// The served config_snapshot carries .docz.yaml key spellings
		// (docz v1.2.2 json tags, contract clause R11) — the spellings
		// docz-site's changelog:/api: snapshot gates read. Go field names
		// must never leak to the wire again.
		var snapshot map[string]json.RawMessage
		if err := json.Unmarshal(detail.Config, &snapshot); err != nil {
			t.Fatalf("decode config_snapshot: %v", err)
		}
		for _, key := range []string{"docs_dir", "changelog", "api"} {
			if _, ok := snapshot[key]; !ok {
				t.Errorf("config_snapshot missing yaml-spelled key %q (keys: %v)", key, mapKeys(snapshot))
			}
		}
		for _, stale := range []string{"DocsDir", "Changelog", "API"} {
			if _, ok := snapshot[stale]; ok {
				t.Errorf("config_snapshot carries Go field name %q, want yaml spellings only", stale)
			}
		}
	})

	t.Run("custom type addressable by name, prefix, and alias", func(t *testing.T) {
		for _, seg := range []string{"frameworks", "FW", "framework", "fw"} {
			var body struct {
				Docs []struct {
					DocID string `json:"doc_id"`
				} `json:"docs"`
			}
			code := getJSON(t, "/api/v1/repos/acme/serve/types/"+seg+"/docs", &body)
			if code != http.StatusOK {
				t.Fatalf("via %q: status = %d", seg, code)
			}
			if len(body.Docs) != 2 {
				t.Errorf("via %q: %d docs, want 2", seg, len(body.Docs))
			}
		}
	})

	t.Run("single doc returns raw markdown", func(t *testing.T) {
		var body struct {
			DocID   string `json:"doc_id"`
			Type    string `json:"type"`
			Created string `json:"created"`
			RawMD   string `json:"raw_md"`
		}
		code := getJSON(t, "/api/v1/repos/acme/serve/types/FW/docs/FW-0001", &body)
		if code != http.StatusOK {
			t.Fatalf("get doc status = %d", code)
		}
		if body.DocID != "FW-0001" || body.Type != "frameworks" || body.Created != "2026-07-01" {
			t.Errorf("doc = %+v", body)
		}
		if body.RawMD == "" {
			t.Error("raw_md is empty, want the document markdown")
		}
	})

	t.Run("unknown doc is 404", func(t *testing.T) {
		if code := getJSON(t, "/api/v1/repos/acme/serve/types/FW/docs/FW-9999", nil); code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", code)
		}
	})
}

func TestE2EContentHashGateAndDelete(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	d1 := ingest.BlobEntry{Path: "docs/frameworks/0001-intro.md", GitSHA: "g1", Content: doc("FW-0001", "Intro", "# Intro")}
	d2 := ingest.BlobEntry{Path: "docs/frameworks/0002-next.md", GitSHA: "g2", Content: doc("FW-0002", "Next", "# Next")}

	base := &ingest.RepoSnapshot{
		HeadSHA: "h1", DefaultBranch: "main", ConfigYAML: []byte(fixtureConfig),
		Blobs: []ingest.BlobEntry{d1, d2},
	}
	if res := onboard(t, "gate", 901, base); res.DocsUpserted != 2 {
		t.Fatalf("first onboard = %+v, want 2 upserted", res)
	}

	// Identical HEAD: the content-hash gate makes it a Postgres no-op.
	if res := onboard(t, "gate", 901, base); res.DocsUnchanged != 2 || res.DocsUpserted != 0 {
		t.Errorf("unchanged re-onboard = %+v, want 2 unchanged / 0 upserted", res)
	}

	// One doc changes, the other is removed from HEAD.
	changed := ingest.BlobEntry{Path: "docs/frameworks/0001-intro.md", GitSHA: "g1b", Content: doc("FW-0001", "Intro v2", "# Intro v2")}
	next := &ingest.RepoSnapshot{
		HeadSHA: "h2", DefaultBranch: "main", ConfigYAML: []byte(fixtureConfig),
		Blobs: []ingest.BlobEntry{changed},
	}
	res := onboard(t, "gate", 901, next)
	if res.DocsUpserted != 1 || res.DocsDeleted != 1 {
		t.Errorf("changed+deleted re-onboard = %+v, want 1 upserted / 1 deleted", res)
	}

	// The API now serves exactly one doc, the updated FW-0001.
	var body struct {
		Docs []struct {
			DocID string `json:"doc_id"`
		} `json:"docs"`
	}
	if code := getJSON(t, "/api/v1/repos/acme/gate/types/frameworks/docs", &body); code != http.StatusOK {
		t.Fatalf("list docs status = %d", code)
	}
	if len(body.Docs) != 1 || body.Docs[0].DocID != "FW-0001" {
		t.Errorf("docs after delete = %+v, want only FW-0001", body.Docs)
	}
}

func TestE2ERepoIndexServeAndRemoval(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	const indexBody = "# Acme Home\n\nWelcome to the wiki.\n"
	blobs := []ingest.BlobEntry{
		{Path: "docs/frameworks/0001-intro.md", GitSHA: "g1", Content: doc("FW-0001", "Intro", "# Intro")},
	}
	withIndex := &ingest.RepoSnapshot{
		HeadSHA: "h1", DefaultBranch: "main", ConfigYAML: []byte(fixtureConfig),
		IndexMD: []byte(indexBody), IndexSHA: "idx-1",
		Blobs: blobs,
	}
	onboard(t, "home", 902, withIndex)

	var body struct {
		Repo     string `json:"repo"`
		IndexMD  string `json:"index_md"`
		IndexSHA string `json:"index_sha"`
	}
	if code := getJSON(t, "/api/v1/repos/acme/home/index", &body); code != http.StatusOK {
		t.Fatalf("get index status = %d, want 200", code)
	}
	if body.Repo != "acme/home" || body.IndexMD != indexBody || body.IndexSHA != "idx-1" {
		t.Errorf("index = %+v, want the ingested body and sha", body)
	}

	// index.md removed at HEAD: the re-ingest clears the cached pair, so the
	// endpoint flips to 404 (the delete-at-HEAD path).
	withoutIndex := &ingest.RepoSnapshot{
		HeadSHA: "h2", DefaultBranch: "main", ConfigYAML: []byte(fixtureConfig),
		Blobs: blobs,
	}
	onboard(t, "home", 902, withoutIndex)

	if code := getJSON(t, "/api/v1/repos/acme/home/index", nil); code != http.StatusNotFound {
		t.Errorf("index after removal: status = %d, want 404", code)
	}
}

// TestE2ERepoChangelogServeAndDisable proves the opt-in changelog end to end:
// a repo whose .docz.yaml enables the changelog: block serves its cached file,
// and turning the block off at HEAD nulls the cache so the endpoint 404s
// (IMPL-0005).
func TestE2ERepoChangelogServeAndDisable(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	const changelogBody = "# Changelog\n\n## [1.0.0] - 2026-01-01\n\n### Features\n\n- init\n"
	// The fetcher is faked at the ingest boundary, so the enabled block is what
	// makes ingest record the resolved path; the body arrives on the snapshot
	// exactly as githubapp's targeted fetch would deliver it.
	const configWithChangelog = fixtureConfig + "changelog:\n  enabled: true\n  file: CHANGELOG.md\n"

	blobs := []ingest.BlobEntry{
		{Path: "docs/frameworks/0001-intro.md", GitSHA: "g1", Content: doc("FW-0001", "Intro", "# Intro")},
	}
	withChangelog := &ingest.RepoSnapshot{
		HeadSHA: "h1", DefaultBranch: "main", ConfigYAML: []byte(configWithChangelog),
		ChangelogMD: []byte(changelogBody), ChangelogSHA: "cl-1",
		Blobs: blobs,
	}
	onboard(t, "releases", 903, withChangelog)

	var body struct {
		Repo         string `json:"repo"`
		ChangelogMD  string `json:"changelog_md"`
		ChangelogSHA string `json:"changelog_sha"`
	}
	if code := getJSON(t, "/api/v1/repos/acme/releases/changelog", &body); code != http.StatusOK {
		t.Fatalf("get changelog status = %d, want 200", code)
	}
	if body.Repo != "acme/releases" || body.ChangelogMD != changelogBody || body.ChangelogSHA != "cl-1" {
		t.Errorf("changelog = %+v, want the ingested body and sha", body)
	}

	// Block disabled at HEAD: the re-ingest clears the cached triple, so the
	// endpoint flips to 404 — the changelog is desired state, not a cache that
	// lingers after opt-out.
	withoutChangelog := &ingest.RepoSnapshot{
		HeadSHA: "h2", DefaultBranch: "main", ConfigYAML: []byte(fixtureConfig),
		Blobs: blobs,
	}
	onboard(t, "releases", 903, withoutChangelog)

	if code := getJSON(t, "/api/v1/repos/acme/releases/changelog", nil); code != http.StatusNotFound {
		t.Errorf("changelog after opt-out: status = %d, want 404", code)
	}
}

// TestE2ERunbookType pins DESIGN-0019 §8 against a real Postgres: a repo that
// enables runbook with the short block serves it as a type, addressable by
// name, prefix, and the registry alias, with its documents behind it.
func TestE2ERunbookType(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // hermetic doczcfg.Load

	snap := &ingest.RepoSnapshot{
		HeadSHA:       "head-rb",
		DefaultBranch: "main",
		ConfigYAML:    []byte("docs_dir: docs\ntypes:\n  runbook:\n    enabled: true\n"),
		Blobs: []ingest.BlobEntry{
			{Path: "docs/runbook/0001-rotate.md", GitSHA: "rb1", Content: doc("RUNBOOK-0001", "Rotate", "# Rotate")},
		},
	}
	if res := onboard(t, "runbooks", 904, snap); res.DocsUpserted != 1 || res.TypesUpserted != 1 {
		t.Fatalf("onboard result = %+v, want 1 doc / 1 type", res)
	}

	var types struct {
		Types []struct {
			Name        string   `json:"name"`
			PluralLabel string   `json:"plural_label"`
			Aliases     []string `json:"aliases"`
		} `json:"types"`
	}
	if code := getJSON(t, "/api/v1/repos/acme/runbooks/types", &types); code != http.StatusOK {
		t.Fatalf("list types status = %d", code)
	}
	if len(types.Types) != 1 || types.Types[0].Name != "runbook" || types.Types[0].PluralLabel != "Runbooks" {
		t.Errorf("types = %+v, want runbook / Runbooks", types.Types)
	}

	for _, seg := range []string{"runbook", "RUNBOOK", "rb"} {
		var body struct {
			Docs []struct {
				DocID string `json:"doc_id"`
			} `json:"docs"`
		}
		if code := getJSON(t, "/api/v1/repos/acme/runbooks/types/"+seg+"/docs", &body); code != http.StatusOK {
			t.Fatalf("via %q: status = %d", seg, code)
		}
		if len(body.Docs) != 1 || body.Docs[0].DocID != "RUNBOOK-0001" {
			t.Errorf("via %q: docs = %+v, want RUNBOOK-0001", seg, body.Docs)
		}
	}

	var one struct {
		DocID string `json:"doc_id"`
		Type  string `json:"type"`
		RawMD string `json:"raw_md"`
	}
	if code := getJSON(t, "/api/v1/repos/acme/runbooks/types/rb/docs/RUNBOOK-0001", &one); code != http.StatusOK {
		t.Fatalf("get doc status = %d", code)
	}
	if one.Type != "runbook" || one.RawMD == "" {
		t.Errorf("doc = %+v, want type runbook with its markdown", one)
	}
}

func mapKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func containsRepo(repos []struct{ Repo string }, want string) bool {
	for _, r := range repos {
		if r.Repo == want {
			return true
		}
	}
	return false
}
