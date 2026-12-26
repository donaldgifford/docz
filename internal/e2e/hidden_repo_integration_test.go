//go:build integration

package e2e

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/google/go-github/v88/github"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/donaldgifford/docz/v2/api"
	"github.com/donaldgifford/docz/v2/internal/authorize"
	"github.com/donaldgifford/docz/v2/internal/httpapi"
	"github.com/donaldgifford/docz/v2/internal/ingest"
	"github.com/donaldgifford/docz/v2/internal/mcp"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/store"
	"github.com/donaldgifford/docz/v2/internal/webhook"
)

// warmCache is an allowed set resolved before the repository was hidden, as the
// real authorizer's cache holds one for AUTHZ_CACHE_TTL. It never expires.
type warmCache struct{ allowed authorize.AllowedRepos }

func (w warmCache) Allowed(context.Context, *http.Request) (authorize.AllowedRepos, error) {
	return w.allowed, nil
}

// noQueue drops jobs: the test runs its ingests itself.
type noQueue struct{}

func (noQueue) EnqueueIngest(context.Context, *queue.IngestJob) error { return nil }

// repoRoutes returns every route of the read API that names a repository, filled
// in for repo. It walks the contract, so a new route is covered or fails here.
func repoRoutes(t *testing.T, repo string) []string {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(api.Spec)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	fill := strings.NewReplacer("{owner}/{name}", repo, "{type}", "rfc", "{doc_id}", "RFC-0001", "{path}", "guides")

	var routes []string
	for path, item := range doc.Paths.Map() {
		// The admin routes report on hidden repositories; that is their job.
		if !strings.Contains(path, "{owner}/{name}") || strings.HasPrefix(path, "/api/v1/admin/") {
			continue
		}
		route := fill.Replace(path)
		if strings.Contains(route, "{") {
			t.Fatalf("route %s has a parameter this test does not know: add it", path)
		}
		for method := range item.Operations() {
			if method != http.MethodGet {
				t.Fatalf("%s %s: this test only knows how to read: add it", method, path)
			}
		}
		routes = append(routes, route)
	}
	slices.Sort(routes)
	return routes
}

// TestE2EHiddenRepository proves DESIGN-0031 §5: a repository removed from the
// App is gone for every reader at once, even one whose allowed set is cached;
// nothing of it is deleted; and its next ingest brings it all back.
func TestE2EHiddenRepository(t *testing.T) {
	const (
		instID = int64(9051)
		name   = "leaver"
		repo   = fixtureOwner + "/" + name
		word   = "Axolotl"
	)
	ctx := t.Context()
	meili := startMeili(t)
	if err := testStore.UpsertInstallation(ctx, store.InstallationInput{
		ID: instID, AccountLogin: fixtureOwner, AccountType: "Organization",
	}); err != nil {
		t.Fatalf("seed installation: %v", err)
	}
	snap := &ingest.RepoSnapshot{
		HeadSHA: "h1", DefaultBranch: "main",
		ConfigYAML: []byte("docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\napi:\n  enabled: true\nchangelog:\n  enabled: true\n"),
		IndexMD:    []byte("# Home"), IndexSHA: "i1",
		ChangelogMD: []byte("# Changelog"), ChangelogSHA: "c1",
		Blobs: []ingest.BlobEntry{
			{Path: "docs/rfc/0001-intro.md", GitSHA: "g1", Content: doc("RFC-0001", "Intro", "# Intro\n\n"+word+" design.")},
			{Path: "docs/guides/README.md", GitSHA: "g2", Content: []byte("# Guides\n\n" + word + " guide.\n")},
		},
	}
	run := func() int64 {
		t.Helper()
		res, err := ingest.NewService(testStore, staticFetcher{snap: snap}, meili).Run(ctx, instID, fixtureOwner, name)
		if err != nil {
			t.Fatalf("ingest %s: %v", repo, err)
		}
		return res.RepoID
	}
	gate := authorize.Middleware(warmCache{allowed: authorize.AllowedRepos{run()}})

	router := chi.NewRouter()
	httpapi.NewHandlerWithSearch(testStore, meili).Mount(router, gate)
	router.With(gate).Handle("/mcp", mcp.Handler(mcp.New(&mcp.Deps{Store: testStore, Searcher: meili, Version: "e2e"})))
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "e2e", Version: "0"}, nil).
		Connect(ctx, &sdk.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	// assertServed asks every surface for the repository.
	assertServed := func(want bool) {
		t.Helper()
		wantCode := http.StatusNotFound
		if want {
			wantCode = http.StatusOK
		}
		for _, route := range repoRoutes(t, repo) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, route, http.NoBody))
			if rec.Code != wantCode {
				t.Errorf("GET %s = %d, want %d", route, rec.Code, wantCode)
			}
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/repos", http.NoBody))
		if got := strings.Contains(rec.Body.String(), repo); got != want {
			t.Errorf("GET /api/v1/repos lists it = %v, want %v", got, want)
		}
		if got := len(searchHits(t, router, word)); (got == 2) != want || (got == 0) == want {
			t.Errorf("search found %d of its 2 documents, want served = %v", got, want)
		}

		tools, err := cs.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("list tools: %v", err)
		}
		args := map[string]map[string]any{
			mcp.ToolListDocs:        {"repo": repo},
			mcp.ToolGetDoc:          {"repo": repo, "id": "RFC-0001"},
			mcp.ToolGetPage:         {"repo": repo, "path": "guides"},
			mcp.ToolSearchDocs:      {"query": word},
			mcp.ToolListRepos:       nil,
			mcp.ToolGetImplProgress: {"repo": repo, "id": "RFC-0001"},
		}
		for _, tool := range tools.Tools {
			in, known := args[tool.Name]
			if !known {
				t.Fatalf("tool %s is new: say here how to ask it for a repository", tool.Name)
			}
			text, isErr := call(t, cs, tool.Name, in, nil)
			switch tool.Name {
			case mcp.ToolListRepos, mcp.ToolSearchDocs:
				if isErr || strings.Contains(text, repo) != want {
					t.Errorf("%s = %q (error %v), want it served = %v", tool.Name, text, isErr, want)
				}
			case mcp.ToolGetImplProgress:
				// The fixture has no plan, so only the hidden answer is checked.
				if !want && !strings.Contains(text, "repo not found") {
					t.Errorf("%s = %q, want repo not found", tool.Name, text)
				}
			default:
				if isErr == want || (!want && !strings.Contains(text, "repo not found")) {
					t.Errorf("%s = %q (error %v), want it served = %v", tool.Name, text, isErr, want)
				}
			}
		}
	}

	assertServed(true)

	secret := []byte("e2e")
	inst := &github.Installation{
		ID: github.Ptr(instID), Account: &github.User{Login: github.Ptr(fixtureOwner), Type: github.Ptr("Organization")},
	}
	hook := webhook.New(secret, testStore, noQueue{})
	deliver(t, hook, secret, "installation_repositories", "e2e-hidden-removed", &github.InstallationRepositoriesEvent{
		Action: github.Ptr("removed"), Installation: inst,
		RepositoriesRemoved: []*github.Repository{{FullName: github.Ptr(repo)}},
	})
	assertServed(false)

	// Nothing changed in the repository, so what comes back is what was kept.
	run()
	assertServed(true)

	deliver(t, hook, secret, "installation", "e2e-hidden-uninstalled", &github.InstallationEvent{
		Action: github.Ptr("deleted"), Installation: inst,
	})
	assertServed(false)
}
