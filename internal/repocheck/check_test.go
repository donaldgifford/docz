package repocheck

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v3/internal/githubapp"
	"github.com/donaldgifford/docz/v3/internal/githubapp/githubtest"
	"github.com/donaldgifford/docz/v3/internal/queue"
	"github.com/donaldgifford/docz/v3/internal/store"
)

const (
	validConfig  = "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n"
	publicConfig = validConfig + "access:\n  scopes: [public:read]\n"
)

// memStore records what a check writes. The rules its SQL keeps are tested
// against Postgres in the integration tests.
type memStore struct {
	pending  int // unfinished checks to hand out
	rows     []store.ListTrackedReposRow
	since    map[int64]time.Time // missing_since by repository id
	fail     error               // for every write
	updates  int
	checked  map[string]store.CheckedRepo
	dropped  []string
	seen     []int64
	changed  []store.ListVisibilityChangesRow // what RecordSeen answers
	missing  map[int64]string                 // the message by repository id
	hidden   []string
	status   store.CheckStatus
	message  string
	counts   store.CheckCounts
	finished int
}

func newMemStore(rows ...store.ListTrackedReposRow) *memStore {
	return &memStore{
		pending: 1, rows: rows, since: map[int64]time.Time{},
		checked: map[string]store.CheckedRepo{}, missing: map[int64]string{},
	}
}

func (m *memStore) UnfinishedCheck(context.Context) (store.RepoCheck, error) {
	if m.pending == 0 {
		return store.RepoCheck{}, pgx.ErrNoRows
	}
	return store.RepoCheck{ID: 1, RequestedBy: "octocat"}, nil
}

func (m *memStore) UpdateCheck(context.Context, int64, store.CheckCounts) error {
	m.updates++
	return m.fail
}

func (m *memStore) FinishCheck(
	ctx context.Context, _ int64, status store.CheckStatus, message string, c store.CheckCounts,
) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	m.pending--
	m.finished++
	m.status, m.message, m.counts = status, message, c
	return nil
}

func (m *memStore) UpsertInstallation(context.Context, store.InstallationInput) error { return m.fail }

func (m *memStore) ListTrackedRepos(context.Context) ([]store.ListTrackedReposRow, error) {
	return m.rows, m.fail
}

func (m *memStore) RecordChecked(_ context.Context, _ time.Time, r *store.CheckedRepo) error {
	m.checked[r.Owner+"/"+r.Name] = *r
	return m.fail
}

func (m *memStore) DropChecked(_ context.Context, _ time.Time, owner, name string) error {
	m.dropped = append(m.dropped, owner+"/"+name)
	return m.fail
}

func (m *memStore) RecordSeen(
	_ context.Context, _ time.Time, repos []store.SeenRepo, _ string,
) ([]store.ListVisibilityChangesRow, error) {
	for _, r := range repos {
		m.seen = append(m.seen, r.ID)
		delete(m.since, r.ID)
	}
	return m.changed, m.fail
}

func (m *memStore) RecordMissing(
	_ context.Context, _ time.Time, id int64, message string, evidence bool, now time.Time,
) (time.Time, error) {
	m.missing[id] = message
	if _, ok := m.since[id]; !ok && evidence {
		m.since[id] = now
	}
	return m.since[id], m.fail
}

func (m *memStore) HideRepo(_ context.Context, owner, name string, _ store.IngestReason, _ string) (bool, error) {
	m.hidden = append(m.hidden, owner+"/"+name)
	return true, m.fail
}

// registeredRow is a repository docz-api serves, of installation 1.
func registeredRow(id int64, name string) store.ListTrackedReposRow {
	return store.ListTrackedReposRow{
		RepoID: id, Owner: "acme", Name: name, InstallationID: 1, Registered: true, State: string(store.IngestIngested),
	}
}

// trackedRow is one an earlier check found.
func trackedRow(name string) store.ListTrackedReposRow {
	return store.ListTrackedReposRow{Owner: "acme", Name: name, InstallationID: 1, State: string(store.IngestNotIngested)}
}

func newService(t *testing.T, gh *githubtest.Server, st Store) *Service {
	t.Helper()
	app, err := githubapp.NewApp(githubtest.AppID, gh.Key, gh.URL)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	return NewService(st, app, func(id int64) (Installation, error) {
		return githubapp.NewClient(githubtest.AppID, gh.Key, gh.URL, id)
	})
}

func run(t *testing.T, gh *githubtest.Server, st *memStore) {
	t.Helper()
	if err := newService(t, gh, st).Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.finished != 1 {
		t.Fatalf("finished %d checks, want 1", st.finished)
	}
}

// states is what a check recorded, by repository.
func (m *memStore) states() map[string]string {
	got := map[string]string{}
	for label, r := range m.checked {
		got[label] = string(r.State) + "/" + string(r.Reason)
	}
	return got
}

func TestCheckRecordsUntrackedRepositories(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	repos := gh.Install(1, "acme").Repos
	repos["Served"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": validConfig}, Archived: true}
	repos["ready"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": publicConfig}, Archived: true}
	repos["private"] = &githubtest.Repo{Private: true, Files: map[string]string{".docz.yaml": validConfig}}
	repos["broken"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": "docs_dir: [docs\n"}}
	repos["old"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": "docs_dir: docs\n"}}
	repos["plain"] = &githubtest.Repo{Files: map[string]string{"README.md": "hello"}}
	repos["empty"] = &githubtest.Repo{}
	st := newMemStore(registeredRow(7, "served"), trackedRow("plain"))

	run(t, gh, st)

	want := map[string]string{
		"acme/ready":   "not_ingested/never_ingested",
		"acme/private": "invalid_config/access_missing",
		"acme/broken":  "invalid_config/config_unparseable",
		"acme/old":     "invalid_config/config_incomplete",
	}
	if got := st.states(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("recorded %v, want %v", got, want)
	}
	if r := st.checked["acme/ready"]; !r.Archived || !r.Config.PublicRead || r.Config.SHA == "" || r.InstallationID != 1 {
		t.Errorf("ready = %+v, want its facts recorded", r)
	}
	if !st.checked["acme/private"].Config.Private {
		t.Error("private is not recorded as private")
	}
	slices.Sort(st.dropped)
	if !slices.Equal(st.dropped, []string{"acme/empty", "acme/plain"}) {
		t.Errorf("dropped %v, want the two without a config", st.dropped)
	}
	if !slices.Equal(st.seen, []int64{7}) || len(st.missing) != 0 {
		t.Errorf("seen %v, missing %v, want 7 seen whatever its case", st.seen, st.missing)
	}
	if st.status != store.CheckSucceeded || st.message != "" {
		t.Errorf("ended %s %q, want succeeded", st.status, st.message)
	}
	wantCounts := store.CheckCounts{Visible: 7, Registered: 1, Probed: 6, WithConfig: 4}
	if st.counts != wantCounts {
		t.Errorf("counts = %+v, want %+v", st.counts, wantCounts)
	}
	for _, r := range gh.Requests() {
		if strings.Contains(r, "served") || strings.Contains(r, "Served") {
			t.Errorf("read a registered repository: %s", r)
		}
	}
}

// recordingQueue is the queue a check re-ingests through.
type recordingQueue struct {
	jobs []queue.IngestJob
	err  error
}

func (q *recordingQueue) EnqueueIngest(_ context.Context, job *queue.IngestJob) error {
	q.jobs = append(q.jobs, *job)
	return q.err
}

func TestCheckReingestsChangedVisibility(t *testing.T) {
	t.Parallel()

	for _, fail := range []error{nil, errors.New("redis down")} {
		gh := githubtest.New(t)
		gh.Install(1, "acme").Repos["served"] = &githubtest.Repo{Private: true}
		st := newMemStore(registeredRow(7, "served"))
		st.changed = []store.ListVisibilityChangesRow{{Owner: "acme", Name: "served", InstallationID: 1}}
		q := &recordingQueue{err: fail}

		if err := newService(t, gh, st).WithIngests(q).Run(t.Context()); err != nil {
			t.Fatalf("Run: %v", err)
		}
		want := []queue.IngestJob{{InstallationID: 1, Owner: "acme", Name: "served", Reason: "visibility"}}
		if !slices.Equal(q.jobs, want) || st.status != store.CheckSucceeded {
			t.Errorf("queue error %v: jobs = %+v, check %s, want %+v and succeeded", fail, q.jobs, st.status, want)
		}
	}
}

// The success criterion of IMPL-0035 Phase 5: 400 repositories, 80 with a
// config, in at most 20 requests.
func TestCheckRequestCount(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	inst := gh.Install(1, "acme")
	want := 0
	var rows []store.ListTrackedReposRow
	for i := range 400 {
		name := fmt.Sprintf("repo-%03d", i)
		repo := &githubtest.Repo{Files: map[string]string{"README.md": name}}
		if i%5 == 0 {
			repo.Files[".docz.yaml"] = validConfig + "# " + name + "\n"
			if i%50 == 0 {
				rows = append(rows, registeredRow(int64(i+1), name))
			} else {
				want++
			}
		}
		inst.Repos[name] = repo
	}
	st := newMemStore(rows...)

	run(t, gh, st)

	if len(st.checked) != want || len(st.seen) != len(rows) {
		t.Errorf("recorded %d and saw %d, want %d and %d", len(st.checked), len(st.seen), want, len(rows))
	}
	requests := gh.Requests()
	if len(requests) > 20 {
		t.Errorf("made %d requests, want at most 20: %v", len(requests), requests)
	}
	if st.updates > 3 {
		t.Errorf("wrote progress %d times in one short check", st.updates)
	}
}

// Every row of DESIGN-0031 section 2's failure table. In each, "tracked" was
// found by an earlier check and "served" is registered, and GitHub shows
// neither; nothing may be dropped or hidden because part of an answer failed.
func TestCheckFailures(t *testing.T) {
	t.Parallel()

	isPath := func(path string, status int) func(*http.Request) int {
		return func(r *http.Request) int {
			if r.URL.Path == path {
				return status
			}
			return 0
		}
	}
	tests := []struct {
		name    string
		setup   func(gh *githubtest.Server, inst *githubtest.Installation)
		status  store.CheckStatus
		message string
		errors  int
		dropped bool // whether the check knows enough to drop "tracked"
	}{
		{"listing installations", func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Fail(isPath("/app/installations", 502))
		}, store.CheckFailed, "GitHub answered with an error (502)", 0, false},
		{"one installation", func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Fail(isPath("/installation/repositories", 502))
		}, store.CheckPartial, "Could not list the repositories of acme: GitHub answered with an error (502)", 0, false},
		{"a short listing", func(_ *githubtest.Server, inst *githubtest.Installation) {
			inst.ShortBy = 1
		}, store.CheckPartial, "GitHub's list was incomplete", 0, false},
		{"a suspended app", func(_ *githubtest.Server, inst *githubtest.Installation) {
			inst.Suspended = true
		}, store.CheckSucceeded, "acme has suspended the GitHub App", 0, false},
		{"one batch of configs", func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Fail(isPath("/api/graphql", 502))
		}, store.CheckSucceeded, "", 1, true},
		{"the rate limit on configs", func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Fail(isPath("/api/graphql", 429))
		}, store.CheckPartial, "resets at 00:00:00 UTC", 0, false},
		{"the rate limit on a listing", func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Fail(isPath("/installation/repositories", 429))
		}, store.CheckPartial, "rate limit was reached", 0, false},
		{"asking for one repository", func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Fail(isPath("/repos/acme/served", 502))
		}, store.CheckSucceeded, "", 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gh := githubtest.New(t)
			inst := gh.Install(1, "acme")
			inst.Repos["other"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": validConfig}}
			tt.setup(gh, inst)
			st := newMemStore(registeredRow(7, "served"), trackedRow("tracked"))
			st.since[7] = time.Now().Add(-time.Hour) // one look from being hidden
			if strings.HasPrefix(tt.name, "one batch") {
				gh.Update(func() { inst.Repos["served"] = &githubtest.Repo{} })
			}

			run(t, gh, st)

			if st.status != tt.status || !strings.Contains(st.message, tt.message) {
				t.Errorf("ended %s %q, want %s %q", st.status, st.message, tt.status, tt.message)
			}
			if st.counts.Errors != tt.errors {
				t.Errorf("errors = %d, want %d", st.counts.Errors, tt.errors)
			}
			if got := slices.Contains(st.dropped, "acme/tracked"); got != tt.dropped {
				t.Errorf("dropped = %v, want %v", st.dropped, tt.dropped)
			}
			if len(st.hidden) != 0 || len(st.missing) != 0 {
				t.Errorf("hidden %v, missing %v, want neither", st.hidden, st.missing)
			}
		})
	}
}

// A repository GitHub will not answer for costs that one repository.
func TestCheckOneUnreadableRepository(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	repos := gh.Install(1, "acme").Repos
	repos["good"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": validConfig}}
	repos["bad"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": validConfig}}
	st := newMemStore(trackedRow("bad"))
	svc := newService(t, gh, st)
	open := svc.open
	svc.open = func(id int64) (Installation, error) {
		inst, err := open(id)
		return flakyInstallation{Installation: inst, bad: "bad"}, err
	}

	if err := svc.Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := st.states(); len(got) != 1 || got["acme/good"] == "" {
		t.Errorf("recorded %v, want only acme/good", got)
	}
	if st.counts.Errors != 1 || len(st.dropped) != 0 || st.status != store.CheckSucceeded {
		t.Errorf("ended %s, counts %+v, dropped %v, want one error and the old row kept", st.status, st.counts, st.dropped)
	}
}

type flakyInstallation struct {
	Installation

	bad string
}

func (f flakyInstallation) ReadConfigs(
	ctx context.Context, repos []githubapp.Repository,
) ([]githubapp.ConfigFile, error) {
	files, err := f.Installation.ReadConfigs(ctx, repos)
	for i := range files {
		if repos[i].Name == f.bad {
			files[i] = githubapp.ConfigFile{Err: errors.New("no answer")}
		}
	}
	return files, err
}

func TestCheckStoreFailure(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	gh.Install(1, "acme").Repos["ready"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": validConfig}}
	st := newMemStore()
	st.fail = errors.New("postgres://docz@db: down")

	run(t, gh, st)

	if st.status != store.CheckFailed || strings.Contains(st.message, "postgres") || !strings.Contains(st.message, "logs") {
		t.Errorf("ended %s %q, want failed and a pointer to the logs", st.status, st.message)
	}
}

func TestCheckInterrupted(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		ctx  func(context.Context) (context.Context, context.CancelFunc)
		want string
	}{
		"shutdown": {func(ctx context.Context) (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(ctx)
			cancel()
			return ctx, cancel
		}, "interrupted"},
		"timeout": {func(ctx context.Context) (context.Context, context.CancelFunc) {
			return context.WithDeadline(ctx, time.Now().Add(-time.Second))
		}, "ran out of time"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gh := githubtest.New(t)
			gh.Install(1, "acme")
			st := newMemStore()
			ctx, cancel := tt.ctx(t.Context())
			defer cancel()

			if err := newService(t, gh, st).Run(ctx); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if st.status != store.CheckFailed || !strings.Contains(st.message, tt.want) {
				t.Errorf("ended %s %q, want failed %q", st.status, st.message, tt.want)
			}
		})
	}
}

func TestRunWithNothingAskedFor(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	st := newMemStore()
	st.pending = 0
	if err := newService(t, gh, st).Run(t.Context()); err != nil || st.finished != 0 || len(gh.Requests()) != 0 {
		t.Errorf("Run = %v, finished %d, want it to do nothing", err, st.finished)
	}
}
