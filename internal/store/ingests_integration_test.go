//go:build integration

package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

// register ingests a repository with one document and returns its id.
func register(t *testing.T, st *Store, installationID int64, owner, name string) int64 {
	t.Helper()
	res, err := st.ReconcileRepo(t.Context(), &ReconcileInput{
		Repo: RepoInput{
			InstallationID: installationID, Owner: owner, Name: name, DefaultBranch: "main",
			DocsDir: "docs", ConfigSnapshot: json.RawMessage(`{}`),
		},
		Documents: []DocumentInput{doc("0001", "h-"+name)},
	})
	if err != nil {
		t.Fatalf("reconcile %s/%s: %v", owner, name, err)
	}
	return res.RepoID
}

// tracked returns the owner's rows of ListTrackedRepos by repository name.
func tracked(t *testing.T, owner string) map[string]ListTrackedReposRow {
	t.Helper()
	rows, err := testStore.ListTrackedRepos(t.Context())
	if err != nil {
		t.Fatalf("ListTrackedRepos: %v", err)
	}
	byName := map[string]ListTrackedReposRow{}
	for i := range rows {
		if rows[i].Owner == owner {
			byName[rows[i].Name] = rows[i]
		}
	}
	return byName
}

func record(t *testing.T, o *IngestOutcome) {
	t.Helper()
	if err := testStore.RecordIngest(t.Context(), o); err != nil {
		t.Fatalf("RecordIngest(%+v): %v", o, err)
	}
}

func TestRecordIngest(t *testing.T) {
	const (
		inst  = int64(510)
		owner = "outcomes"
	)
	seedInstallation(t, inst)
	register(t, testStore, inst, owner, "served")

	// Nobody has seen a config in this one, so it must not appear.
	record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: "no-config", State: IngestRunning})

	rows := tracked(t, owner)
	if len(rows) != 1 {
		t.Fatalf("tracked = %v, want only the registered repository", rows)
	}
	if got := rows["served"]; got.State != "ingested" || !got.Registered || got.DocCount != 1 || !got.LastIngestedAt.Valid {
		t.Errorf("registered with no row = %+v, want ingested with one document", got)
	}

	record(t, &IngestOutcome{
		InstallationID: inst, Owner: owner, Name: "refused", State: IngestInvalidConfig,
		Reason: "access_missing", Message: "private",
		Config: &ConfigFacts{SHA: "c1", Private: true, Warnings: []string{"typo?"}},
	})
	// A later attempt that never read the config keeps what the config said.
	record(t, &IngestOutcome{
		InstallationID: inst, Owner: owner, Name: "refused", State: IngestFailed, Reason: ReasonGitHubUnavailable,
	})
	got := tracked(t, owner)["refused"]
	if got.State != "failed" || got.Reason != "github_unavailable" || got.Message != "" || got.Registered {
		t.Errorf("refused = %+v, want the later attempt", got)
	}
	if !got.Private || !got.Visible || string(got.Warnings) != `["typo?"]` {
		t.Errorf("refused = %+v, want the first attempt's config facts", got)
	}

	// A registered repository is served whatever its last ingest did.
	record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: "served", State: IngestFailed, Reason: ReasonConfigMissing})
	if got := tracked(t, owner)["served"]; got.State != "failed" || !got.Registered || got.Hidden {
		t.Errorf("served = %+v, want failed and still registered", got)
	}

	for _, name := range []string{"served", "refused"} {
		if err := testStore.ForgetIngest(t.Context(), owner, name); err != nil {
			t.Fatalf("ForgetIngest(%s): %v", name, err)
		}
	}
	rows = tracked(t, owner)
	if _, ok := rows["refused"]; ok || rows["served"].State != "failed" {
		t.Errorf("after forgetting both = %v, want only the registered one, untouched", rows)
	}
}

// Only a repository that was last recorded as public is hidden when an outcome
// asks for it, and a check reports the change without recording it.
func TestHidePrivatized(t *testing.T) {
	const (
		inst  = int64(516)
		owner = "privatized"
	)
	seedInstallation(t, inst)
	public, private := &ConfigFacts{}, &ConfigFacts{Private: true}

	tests := []struct {
		name          string
		before, after *ConfigFacts // before nil: nothing recorded
		ask           string
		want          bool
	}{
		{"made-private", public, private, "made private", true},
		{"not-asked", public, private, "", false},
		{"still-public", public, public, "made private", false},
		{"facts-unknown", public, nil, "made private", false},
		{"always-private", private, private, "made private", false},
		{"no-row", nil, private, "made private", false},
	}
	for _, tt := range tests {
		id := register(t, testStore, inst, owner, tt.name)
		if tt.before != nil {
			record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: tt.name, State: IngestIngested, Config: tt.before})
		}
		record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: tt.name, State: IngestRunning})

		if tt.before != nil {
			nowPrivate := tt.after != nil && tt.after.Private
			changed, err := testStore.RecordSeen(
				t.Context(), time.Now().Add(time.Minute), []SeenRepo{{ID: id, Private: nowPrivate}}, "",
			)
			if err != nil {
				t.Fatalf("%s: RecordSeen: %v", tt.name, err)
			}
			if got := len(changed) == 1; got != (nowPrivate != tt.before.Private) {
				t.Errorf("%s: a check reports %v", tt.name, changed)
			}
		}

		record(t, &IngestOutcome{
			InstallationID: inst, Owner: owner, Name: tt.name, State: IngestInvalidConfig,
			Message: "no access", Config: tt.after, IfPrivatized: tt.ask,
		})
		got := tracked(t, owner)[tt.name]
		if got.Hidden != tt.want {
			t.Errorf("%s: hidden = %v, want %v", tt.name, got.Hidden, tt.want)
		}
		if said := strings.HasPrefix(got.Message, "made private"); said != tt.want {
			t.Errorf("%s: message = %q", tt.name, got.Message)
		}
		if listed(t, id) == tt.want {
			t.Errorf("%s: listed = %v", tt.name, !tt.want)
		}
	}

	// A second refusal keeps it hidden, and an ingest shows it again.
	again := &IngestOutcome{
		InstallationID: inst, Owner: owner, Name: "made-private", State: IngestInvalidConfig,
		Config: private, IfPrivatized: "made private",
	}
	record(t, again)
	if !tracked(t, owner)["made-private"].Hidden {
		t.Error("a second refusal showed the repository again")
	}
	register(t, testStore, inst, owner, "made-private")
	if tracked(t, owner)["made-private"].Hidden {
		t.Error("an ingest left the repository hidden")
	}
}

func TestHideRepo(t *testing.T) {
	const (
		inst  = int64(511)
		owner = "hiding"
	)
	ctx := t.Context()
	seedInstallation(t, inst)
	id := register(t, testStore, inst, owner, "leaves")
	record(t, &IngestOutcome{
		InstallationID: inst, Owner: owner, Name: "never-in", State: IngestNotIngested, Config: &ConfigFacts{SHA: "c1"},
	})

	for name, want := range map[string]bool{"leaves": true, "never-in": false, "unknown": false} {
		hidden, err := testStore.HideRepo(ctx, owner, name, ReasonRemoved, "gone")
		if err != nil || hidden != want {
			t.Errorf("HideRepo(%s) = %v, %v, want %v", name, hidden, err, want)
		}
	}

	rows := tracked(t, owner)
	if len(rows) != 1 {
		t.Errorf("tracked = %v, want the never-ingested one dropped", rows)
	}
	if got := rows["leaves"]; got.State != "not_visible" || got.Reason != "removed" || got.Visible || !got.Hidden || got.DocCount != 1 {
		t.Errorf("leaves = %+v, want not_visible, hidden, content kept", got)
	}
	if listed(t, id) {
		t.Error("a hidden repository is still listed for readers")
	}

	register(t, testStore, inst, owner, "leaves")
	if !listed(t, id) {
		t.Error("ingesting a hidden repository did not show it again")
	}
}

func TestHideInstallation(t *testing.T) {
	const (
		inst  = int64(512)
		owner = "uninstalled"
	)
	ctx := t.Context()
	seedInstallation(t, inst)
	a, b := register(t, testStore, inst, owner, "a"), register(t, testStore, inst, owner, "b")
	record(t, &IngestOutcome{
		InstallationID: inst, Owner: owner, Name: "never-in", State: IngestNotIngested, Config: &ConfigFacts{SHA: "c1"},
	})

	n, err := testStore.HideInstallation(ctx, inst, ReasonRemoved, "gone")
	if err != nil || n != 2 {
		t.Fatalf("HideInstallation = %d, %v, want 2", n, err)
	}
	if listed(t, a) || listed(t, b) || len(tracked(t, owner)) != 2 {
		t.Errorf("tracked = %v, want both hidden and the never-ingested one dropped", tracked(t, owner))
	}
	if _, err := testStore.GetRepo(ctx, owner, "a"); err != nil {
		t.Errorf("GetRepo after an uninstall = %v, want the row kept", err)
	}
}

func TestQueueIngest(t *testing.T) {
	const (
		inst  = int64(513)
		owner = "queueing"
	)
	ctx := t.Context()
	seedInstallation(t, inst)
	register(t, testStore, inst, owner, "no-row")
	record(t, &IngestOutcome{
		InstallationID: inst, Owner: owner, Name: "new", State: IngestNotIngested, Reason: ReasonNeverIngested,
		Message: "never", Config: &ConfigFacts{SHA: "c1"},
	})
	record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: "busy", State: IngestRunning, Config: &ConfigFacts{SHA: "c1"}})

	if _, err := testStore.QueueIngest(ctx, owner, "unknown"); !errors.Is(err, ErrNotFound) {
		t.Errorf("QueueIngest of an unknown repository = %v, want ErrNotFound", err)
	}
	for name, was := range map[string]string{"new": "not_ingested", "no-row": "ingested", "busy": "running"} {
		before := tracked(t, owner)[name]
		q, err := testStore.QueueIngest(ctx, owner, name)
		if err != nil || q.InstallationID != inst {
			t.Fatalf("QueueIngest(%s) = %+v, %v", name, q, err)
		}
		if got := tracked(t, owner)[name]; name != "busy" && (got.State != "queued" || got.Reason != "" || got.Message != "") {
			t.Errorf("%s after QueueIngest = %+v, want queued", name, got)
		} else if name == "busy" && got.State != was {
			t.Errorf("%s = %s, want a running ingest left alone", name, got.State)
		}
		if err := testStore.UnqueueIngest(ctx, q); err != nil {
			t.Fatalf("UnqueueIngest(%s): %v", name, err)
		}
		if got := tracked(t, owner)[name]; got.State != was || got.Reason != before.Reason || got.Message != before.Message {
			t.Errorf("%s after UnqueueIngest = %+v, want what it was: %+v", name, got, before)
		}
	}

	// What the worker wrote since is not undone.
	q, err := testStore.QueueIngest(ctx, owner, "new")
	if err != nil {
		t.Fatal(err)
	}
	record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: "new", State: IngestFailed, Reason: ReasonInternal})
	if err := testStore.UnqueueIngest(ctx, q); err != nil {
		t.Fatal(err)
	}
	if got := tracked(t, owner)["new"].State; got != "failed" {
		t.Errorf("state = %s, want the newer failed kept", got)
	}
}

func TestRemoveRepo(t *testing.T) {
	const (
		inst  = int64(514)
		owner = "removing"
	)
	ctx := t.Context()
	seedInstallation(t, inst)
	gone := register(t, testStore, inst, owner, "gone")
	register(t, testStore, inst, owner, "no-row")
	register(t, testStore, inst, owner, "failing")
	record(t, &IngestOutcome{InstallationID: inst, Owner: owner, Name: "failing", State: IngestFailed})
	if _, err := testStore.HideRepo(ctx, owner, "gone", ReasonRemoved, "gone"); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]error{"no-row": ErrStillVisible, "failing": ErrStillVisible, "unknown": ErrNotFound} {
		if _, err := testStore.RemoveRepo(ctx, owner, name); !errors.Is(err, want) {
			t.Errorf("RemoveRepo(%s) = %v, want %v", name, err, want)
		}
	}
	id, err := testStore.RemoveRepo(ctx, owner, "gone")
	if err != nil || id != gone {
		t.Fatalf("RemoveRepo(gone) = %d, %v, want %d", id, err, gone)
	}
	hashes, err := testStore.q.ListDocumentHashes(ctx, gone)
	if err != nil || len(hashes) != 0 {
		t.Errorf("documents after a remove = %d, %v, want none", len(hashes), err)
	}
	if rows := tracked(t, owner); len(rows) != 2 {
		t.Errorf("tracked = %v, want the other two only", rows)
	}
	if _, err := testStore.RemoveRepo(ctx, owner, "gone"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a second RemoveRepo = %v, want ErrNotFound", err)
	}
}

// listed reports whether readers can find the repository, and fails the test
// when the three ways of asking disagree.
func listed(t *testing.T, id int64) bool {
	t.Helper()
	ctx := t.Context()
	repos, err := testStore.ListRepos(ctx)
	if err != nil {
		t.Fatalf("ListRepos: %v", err)
	}
	scoped, err := testStore.ListRepoIDsForScopes(ctx, []string{"public:read"})
	if err != nil {
		t.Fatalf("ListRepoIDsForScopes: %v", err)
	}
	hidden, err := testStore.ListHiddenRepoIDs(ctx)
	if err != nil {
		t.Fatalf("ListHiddenRepoIDs: %v", err)
	}
	inList := slices.ContainsFunc(repos, func(r Repo) bool { return r.ID == id })
	if inList != slices.Contains(scoped, id) || inList == slices.Contains(hidden, id) {
		t.Fatalf("repo %d: ListRepos %v, for scopes %v, hidden %v", id, inList, scoped, hidden)
	}
	return inList
}

// repoIngestsDownKeepsHiddenHidden takes a database with data down past
// add_repo_ingests and up again. An older docz-api has no hidden_at to read, so
// what was hidden has to be gone, and everything else has to survive.
func repoIngestsDownKeepsHiddenHidden(t *testing.T, dsn string) {
	t.Helper()
	ctx := t.Context()
	pool, err := NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	st := NewStore(pool)
	if err := st.UpsertInstallation(ctx, InstallationInput{ID: 1, AccountLogin: "acme", AccountType: "User"}); err != nil {
		t.Fatalf("seed installation: %v", err)
	}
	register(t, st, 1, "acme", "stays")
	register(t, st, 1, "acme", "hidden")
	if _, err := st.HideRepo(ctx, "acme", "hidden", ReasonRemoved, "gone"); err != nil {
		t.Fatalf("HideRepo: %v", err)
	}

	const before = 20261017000000 // the migration before add_repo_ingests
	if err := withProvider(ctx, dsn, func(ctx context.Context, p *goose.Provider) error {
		_, err := p.DownTo(ctx, before)
		return err
	}); err != nil {
		t.Fatalf("down past add_repo_ingests: %v", err)
	}
	if err := Migrate(ctx, dsn); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if _, err := st.GetRepo(ctx, "acme", "stays"); err != nil {
		t.Errorf("GetRepo(stays) after down and up = %v", err)
	}
	if _, err := st.GetRepo(ctx, "acme", "hidden"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("GetRepo(hidden) after down and up = %v, want pgx.ErrNoRows", err)
	}
}
