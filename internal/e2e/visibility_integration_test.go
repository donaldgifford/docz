//go:build integration

package e2e

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/go-github/v88/github"
	"github.com/hibiken/asynq"

	"github.com/donaldgifford/docz/v3/internal/auth"
	"github.com/donaldgifford/docz/v3/internal/authorize"
	"github.com/donaldgifford/docz/v3/internal/httpapi"
	"github.com/donaldgifford/docz/v3/internal/ingest"
	"github.com/donaldgifford/docz/v3/internal/queue"
	"github.com/donaldgifford/docz/v3/internal/search"
	"github.com/donaldgifford/docz/v3/internal/session"
	"github.com/donaldgifford/docz/v3/internal/store"
	"github.com/donaldgifford/docz/v3/internal/webhook"
)

// changingRepo is a RepoFetcher for a repository whose visibility and config a
// test changes.
type changingRepo struct {
	private atomic.Bool
	config  atomic.Value // string
	runs    atomic.Int64
}

func (c *changingRepo) snapshot() *ingest.RepoSnapshot {
	return &ingest.RepoSnapshot{
		HeadSHA: "head1", DefaultBranch: "main", ConfigYAML: []byte(c.config.Load().(string)),
		Blobs: []ingest.BlobEntry{{
			Path: "docs/rfc/0001-intro.md", GitSHA: "s1", Content: doc("RFC-0001", "Intro", "# Intro\n\nQuokka."),
		}},
	}
}

func (c *changingRepo) FetchHead(_ context.Context, owner, name string) (*ingest.RepoHead, error) {
	head := headOf(c.snapshot(), owner, name)
	head.Private = c.private.Load()
	return head, nil
}

func (c *changingRepo) FetchFiles(context.Context, *ingest.RepoHead) (*ingest.RepoSnapshot, error) {
	return c.snapshot(), nil
}

// indexedIngestor runs the real ingest pipeline with search, and counts the
// runs that ended.
type indexedIngestor struct {
	repo  *changingRepo
	meili *search.Client
}

func (i indexedIngestor) Run(
	ctx context.Context, installationID int64, owner, name string,
) (queue.IngestResult, error) {
	defer i.repo.runs.Add(1)
	return ingest.NewService(testStore, i.repo, i.meili).Run(ctx, installationID, owner, name)
}

// TestE2EMadePrivate is issue #273: a public repository without an access:
// block is made private, and everyone who could read it no longer can.
func TestE2EMadePrivate(t *testing.T) {
	const (
		instID     = int64(9273)
		openConfig = "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n"
	)
	redisURL, meili := startRedis(t), startMeili(t)
	if err := testStore.UpsertInstallation(t.Context(), store.InstallationInput{
		ID: instID, AccountLogin: fixtureOwner, AccountType: "Organization",
	}); err != nil {
		t.Fatalf("UpsertInstallation: %v", err)
	}
	client, err := queue.NewClient(redisURL, 0)
	if err != nil {
		t.Fatalf("queue client: %v", err)
	}
	insp := asynq.NewInspector(asynq.RedisClientOpt{Addr: strings.TrimPrefix(redisURL, "redis://")})
	t.Cleanup(func() {
		if err := errors.Join(client.Close(), insp.Close()); err != nil {
			t.Logf("close queue: %v", err)
		}
	})

	// The production authorizer, with a cache that has always run out.
	router := chi.NewRouter()
	httpapi.NewHandlerWithSearch(testStore, meili).
		Mount(router, authorize.Middleware(authorize.NewScopeAuthorizer(testStore, time.Nanosecond)))
	reader := session.ContextWithSession(t.Context(), &session.Session{
		Identity: auth.Identity{Provider: "github", Subject: "7", Login: "reader"},
		Scopes:   []string{"public:read"},
	})
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequestWithContext(reader, http.MethodGet, path, http.NoBody))
		return rec
	}

	for _, keep := range []bool{false, true} {
		name := "made-private-hide"
		if keep {
			name = "made-private-keep"
		}
		t.Run(name, func(t *testing.T) {
			label := fixtureOwner + "/" + name
			repo := &changingRepo{}
			repo.config.Store(openConfig)
			worker, err := queue.NewWorker(redisURL, 1, indexedIngestor{repo, meili}, nil)
			if err != nil {
				t.Fatalf("worker: %v", err)
			}
			if keep {
				worker.KeepPrivatized()
			}
			if err := worker.WithOutcomes(testStore).Start(); err != nil {
				t.Fatalf("start worker: %v", err)
			}
			t.Cleanup(worker.Shutdown)

			// readable is how many of the document, the directory, and search
			// show the repository to a reader.
			readable := func() int {
				n := 0
				if get("/api/v1/repos/"+label+"/types/rfc/docs/RFC-0001").Code == http.StatusOK {
					n++
				}
				for _, path := range []string{"/api/v1/repos", "/api/v1/search?q=Quokka"} {
					if strings.Contains(get(path).Body.String(), label) {
						n++
					}
				}
				return n
			}
			if err := client.EnqueueIngest(t.Context(), &queue.IngestJob{
				InstallationID: instID, Owner: fixtureOwner, Name: name, Reason: "manual",
			}); err != nil {
				t.Fatalf("EnqueueIngest: %v", err)
			}
			eventually(t, "the public repository to be readable", func() bool { return readable() == 3 })
			// A job queued while another of the repository runs is dropped, so
			// each change waits for the last job to be over.
			settled := func(state string) func() bool {
				return func() bool {
					info, err := insp.GetTaskInfo("ingest", "ingest:"+label)
					over := errors.Is(err, asynq.ErrTaskNotFound) ||
						err == nil && (info.State == asynq.TaskStateArchived || info.State == asynq.TaskStateCompleted)
					return over && stateOf(t, name) == state
				}
			}
			eventually(t, "its visibility to be recorded", settled("ingested"))

			secret := []byte("e2e")
			hook := webhook.New(secret, testStore, client)
			changed := func(action string) {
				t.Helper()
				deliver(t, hook, secret, "repository", name+"-"+action, &github.RepositoryEvent{
					Action: github.Ptr(action),
					Repo: &github.Repository{
						Name: github.Ptr(name), Owner: &github.User{Login: github.Ptr(fixtureOwner)},
					},
				})
			}
			repo.private.Store(true)
			changed("privatized")
			eventually(t, "the refusal to be recorded", settled("invalid_config"))
			want := 0
			if keep {
				want = 3
			}
			if got := readable(); got != want {
				t.Fatalf("made private: %d of 3 ways to read it answer, want %d", got, want)
			}

			repo.private.Store(false)
			changed("publicized")
			eventually(t, "the public repository to be readable again", func() bool { return readable() == 3 })
			eventually(t, "it to be recorded as ingested", settled("ingested"))

			// Private again, but the config says who may read it.
			repo.config.Store(openConfig + "access:\n  scopes: [public:read]\n")
			repo.private.Store(true)
			runs := repo.runs.Load()
			if err := client.EnqueueIngest(t.Context(), &queue.IngestJob{
				InstallationID: instID, Owner: fixtureOwner, Name: name, Reason: "push",
			}); err != nil {
				t.Fatalf("EnqueueIngest: %v", err)
			}
			eventually(t, "the last ingest", func() bool {
				return repo.runs.Load() > runs && settled("ingested")()
			})
			if got := readable(); got != 3 {
				t.Errorf("private with access: %d of 3 ways to read it answer, want 3", got)
			}
		})
	}
}

// stateOf is what is recorded about the last ingest of one of the fixture
// owner's repositories.
func stateOf(t *testing.T, name string) string {
	t.Helper()
	rows, err := testStore.ListTrackedRepos(t.Context())
	if err != nil {
		t.Fatalf("ListTrackedRepos: %v", err)
	}
	for i := range rows {
		if rows[i].Owner == fixtureOwner && rows[i].Name == name {
			return rows[i].State
		}
	}
	return ""
}
