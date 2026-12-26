//go:build integration

package repocheck

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/donaldgifford/docz/v2/internal/githubapp"
	"github.com/donaldgifford/docz/v2/internal/githubapp/githubtest"
	"github.com/donaldgifford/docz/v2/internal/store"
)

// The package has its own database: a check judges every repository in
// it, so it cannot be shared with another suite.
var (
	testStore *store.Store
	testDSN   string
)

func TestMain(m *testing.M) { os.Exit(runMain(m)) }

func runMain(m *testing.M) int {
	ctx := context.Background()
	ctr, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("docz_api"), postgres.WithUsername("docz"), postgres.WithPassword("secret"),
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
	testStore, testDSN = store.NewStore(pool), dsn
	return m.Run()
}

// stored returns acme's rows by name.
func stored(t *testing.T) map[string]store.ListTrackedReposRow {
	t.Helper()
	rows, err := testStore.ListTrackedRepos(t.Context())
	if err != nil {
		t.Fatalf("ListTrackedRepos: %v", err)
	}
	byName := map[string]store.ListTrackedReposRow{}
	for i := range rows {
		byName[rows[i].Name] = rows[i]
	}
	return byName
}

func register(t *testing.T, name string) {
	t.Helper()
	if err := testStore.UpsertInstallation(t.Context(), store.InstallationInput{
		ID: 1, AccountLogin: "acme", AccountType: "Organization",
	}); err != nil {
		t.Fatalf("installation: %v", err)
	}
	if _, err := testStore.ReconcileRepo(t.Context(), &store.ReconcileInput{Repo: store.RepoInput{
		InstallationID: 1, Owner: "acme", Name: name, DefaultBranch: "main", DocsDir: "docs",
		ConfigSnapshot: json.RawMessage(`{}`),
	}}); err != nil {
		t.Fatalf("register %s: %v", name, err)
	}
}

// runCheck starts a check and runs it.
func runCheck(t *testing.T, svc *Service) store.RepoCheck {
	t.Helper()
	if _, started, err := testStore.StartCheck(t.Context(), "octocat"); err != nil || !started {
		t.Fatalf("StartCheck = %v, %v, want a new check", started, err)
	}
	if err := svc.Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	latest, err := testStore.LatestCheck(t.Context())
	if err != nil || !latest.FinishedAt.Valid {
		t.Fatalf("LatestCheck = %+v, %v, want a finished one", latest, err)
	}
	return latest
}

func want(t *testing.T, name, state, reason string) store.ListTrackedReposRow {
	t.Helper()
	row, ok := stored(t)[name]
	if !ok || row.State != state || row.Reason != reason {
		t.Errorf("%s = %s/%s (row %v), want %s/%s", name, row.State, row.Reason, ok, state, reason)
	}
	return row
}

// Two admins press the button at the same time, on whichever replica.
func TestTwoChecksAtOnceAreOne(t *testing.T) {
	var (
		wg      sync.WaitGroup
		started atomic.Int64
		ids     sync.Map
	)
	for range 8 {
		wg.Go(func() {
			c, fresh, err := testStore.StartCheck(t.Context(), "octocat")
			if err != nil {
				t.Errorf("StartCheck: %v", err)
			}
			if fresh {
				started.Add(1)
			}
			ids.Store(c.ID, true)
		})
	}
	wg.Wait()

	distinct := 0
	ids.Range(func(any, any) bool { distinct++; return true })
	if started.Load() != 1 || distinct != 1 {
		t.Errorf("started %d checks with %d ids, want one", started.Load(), distinct)
	}

	gh := githubtest.New(t)
	if err := newService(t, gh, testStore).Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, err := testStore.UnfinishedCheck(t.Context()); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("UnfinishedCheck after the run = %v, want pgx.ErrNoRows", err)
	}
}

func TestCheckHistoryIsPruned(t *testing.T) {
	svc := newService(t, githubtest.New(t), testStore)
	first := runCheck(t, svc)
	for range 21 {
		runCheck(t, svc)
	}

	pool, err := store.NewPool(t.Context(), testDSN)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	var kept, oldest int64
	if err := pool.QueryRow(t.Context(), "SELECT count(*), min(id) FROM repo_checks").Scan(&kept, &oldest); err != nil {
		t.Fatalf("count checks: %v", err)
	}
	if kept != 20 || oldest <= first.ID {
		t.Errorf("kept %d checks from %d on, want the newest 20", kept, oldest)
	}

	// The process that ran a check died, and an admin asks again.
	if _, _, err := testStore.StartCheck(t.Context(), "octocat"); err != nil {
		t.Fatalf("StartCheck: %v", err)
	}
	for _, tt := range []struct {
		age   string
		fresh bool
	}{{"14 minutes", false}, {"16 minutes", true}} {
		if _, err := pool.Exec(t.Context(),
			"UPDATE repo_checks SET started_at = now() - $1::interval WHERE finished_at IS NULL", tt.age); err != nil {
			t.Fatalf("age the check: %v", err)
		}
		if _, fresh, err := testStore.StartCheck(t.Context(), "octocat"); err != nil || fresh != tt.fresh {
			t.Errorf("StartCheck over one of %s = %v, %v, want new %v", tt.age, fresh, err, tt.fresh)
		}
	}
	var message string
	if err := pool.QueryRow(t.Context(),
		"SELECT message FROM repo_checks WHERE status = 'failed' ORDER BY id DESC LIMIT 1").Scan(&message); err != nil || message != "interrupted" {
		t.Errorf("the dead check's message = %q, %v, want interrupted", message, err)
	}
	if err := svc.Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

// A check and what it must not write over: DESIGN-0031 section 2.
func TestCheckKeepsNewerRows(t *testing.T) {
	ctx := t.Context()
	gh := githubtest.New(t)
	repos := gh.Install(1, "acme").Repos
	file := func(content string) *githubtest.Repo {
		return &githubtest.Repo{Files: map[string]string{".docz.yaml": content}}
	}
	for _, name := range []string{"fresh", "failed", "running", "finishes", "registers"} {
		repos[name] = file(validConfig)
	}
	register(t, "warm-up") // for the installation's row
	record := func(name string, state store.IngestState, reason store.IngestReason) {
		t.Helper()
		if err := testStore.RecordIngest(ctx, &store.IngestOutcome{
			InstallationID: 1, Owner: "acme", Name: name, State: state, Reason: reason,
			Config: &store.ConfigFacts{SHA: githubtest.BlobSHA(validConfig)},
		}); err != nil {
			t.Fatalf("RecordIngest(%s): %v", name, err)
		}
	}
	record("failed", store.IngestFailed, store.ReasonRepoTooLarge)
	record("running", store.IngestRunning, "")

	svc := newService(t, gh, testStore)
	open := svc.open
	svc.open = func(id int64) (Installation, error) {
		inst, err := open(id)
		// While the configs are being read, one ingest fails and another succeeds.
		return hookedInstallation{Installation: inst, before: func() {
			record("finishes", store.IngestFailed, store.ReasonGitHubUnavailable)
			register(t, "registers")
		}}, err
	}
	runCheck(t, svc)

	want(t, "fresh", "not_ingested", "never_ingested")
	want(t, "failed", "failed", "repo_too_large")
	want(t, "running", "running", "")
	want(t, "finishes", "failed", "github_unavailable")
	if row := want(t, "registers", "ingested", ""); !row.Registered {
		t.Errorf("registers = %+v, want it registered", row)
	}

	// The next check sees a failed repository with a new config as ready.
	gh.Update(func() { repos["failed"] = file(publicConfig) })
	svc.open = open
	runCheck(t, svc)
	want(t, "failed", "not_ingested", "never_ingested")

	// And one that lost its config is not a docz repository any more.
	gh.Update(func() { delete(repos["fresh"].Files, ".docz.yaml") })
	runCheck(t, svc)
	if row, ok := stored(t)["fresh"]; ok {
		t.Errorf("fresh = %+v, want its row dropped", row)
	}
}

type hookedInstallation struct {
	Installation

	before func()
}

func (h hookedInstallation) ReadConfigs(
	ctx context.Context, repos []githubapp.Repository,
) ([]githubapp.ConfigFile, error) {
	h.before()
	return h.Installation.ReadConfigs(ctx, repos)
}

// The two looks, with the store's own rules: gone, still served, hidden, and
// back again.
func TestGoneAgainstPostgres(t *testing.T) {
	gh := githubtest.New(t)
	repos := gh.Install(1, "acme").Repos
	register(t, "leaver")
	svc := newService(t, gh, testStore)
	now := time.Now()
	svc.now = func() time.Time { return now }

	runCheck(t, svc)
	if row := want(t, "leaver", "not_visible", "unreachable"); row.Hidden || !row.MissingSince.Valid {
		t.Errorf("after one look = %+v, want it still served", row)
	}
	now = now.Add(secondLook)
	runCheck(t, svc)
	if row := want(t, "leaver", "not_visible", "unreachable"); !row.Hidden {
		t.Errorf("after two looks = %+v, want it hidden", row)
	}

	gh.Update(func() { repos["leaver"] = &githubtest.Repo{Private: true} })
	runCheck(t, svc)
	if row := want(t, "leaver", "not_ingested", "visible_again"); !row.Hidden || !row.Private || row.MissingSince.Valid {
		t.Errorf("seen again = %+v, want hidden until an ingest, and no longer missing", row)
	}
	register(t, "leaver")
	if row := stored(t)["leaver"]; row.Hidden {
		t.Errorf("after an ingest = %+v, want it shown", row)
	}
}
