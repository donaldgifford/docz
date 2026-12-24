//go:build integration

package e2e

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-github/v88/github"
	"github.com/hibiken/asynq"

	"github.com/donaldgifford/docz/v2/internal/ingest"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/store"
	"github.com/donaldgifford/docz/v2/internal/webhook"
)

// growingRepo is a RepoFetcher for a repository that starts empty and gains a
// snapshot when a test pushes to it.
type growingRepo struct {
	attempts atomic.Int64
	snap     atomic.Pointer[ingest.RepoSnapshot]
}

func (g *growingRepo) FetchHead(_ context.Context, owner, name string) (*ingest.RepoHead, error) {
	g.attempts.Add(1)
	if snap := g.snap.Load(); snap != nil {
		return headOf(snap, owner, name), nil
	}
	return nil, ingest.ErrEmptyRepository
}

func (g *growingRepo) FetchFiles(context.Context, *ingest.RepoHead) (*ingest.RepoSnapshot, error) {
	return g.snap.Load(), nil
}

// fetcherIngestor runs the real ingest pipeline over a fixed fetcher.
type fetcherIngestor struct{ fetcher ingest.RepoFetcher }

func (f fetcherIngestor) Run(
	ctx context.Context, installationID int64, owner, name string,
) (store.ReconcileResult, error) {
	return ingest.NewService(testStore, f.fetcher, nil).Run(ctx, installationID, owner, name)
}

// levelCounter counts records at or above Warn, so a test can assert that a
// normal sequence raises none.
type levelCounter struct {
	mu   sync.Mutex
	loud []string
}

func (*levelCounter) Enabled(context.Context, slog.Level) bool { return true }

//nolint:gocritic // hugeParam: signature mandated by slog.Handler.
func (c *levelCounter) Handle(_ context.Context, rec slog.Record) error {
	if rec.Level >= slog.LevelWarn {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.loud = append(c.loud, rec.Level.String()+" "+rec.Message)
	}
	return nil
}

func (c *levelCounter) WithAttrs([]slog.Attr) slog.Handler { return c }
func (c *levelCounter) WithGroup(string) slog.Handler      { return c }

func (c *levelCounter) messages() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.loud...)
}

// eventually polls cond until it holds or the deadline passes.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

// deliver sends a signed webhook to h.
func deliver(t *testing.T, h http.Handler, secret []byte, event, id string, payload any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-GitHub-Event", event)
	req.Header.Set("X-GitHub-Delivery", id)
	req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("%s delivery = %d %s, want 202", event, rec.Code, rec.Body)
	}
}

// TestE2EMissedRepository is INV-0041's sequence: the App reports a repository
// while it is empty, the ingest uses up its retries, and the push that finally
// brings a .docz.yaml registers it with no manual step.
func TestE2EMissedRepository(t *testing.T) {
	const (
		instID = int64(9041)
		name   = "late-starter"
		taskID = "ingest:" + fixtureOwner + "/" + name
	)
	redisURL := startRedis(t)
	logs := &levelCounter{}
	prev := slog.Default()
	slog.SetDefault(slog.New(logs))
	t.Cleanup(func() { slog.SetDefault(prev) })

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

	repo := &growingRepo{}
	worker, err := queue.NewWorker(redisURL, 1, fetcherIngestor{fetcher: repo}, nil)
	if err != nil {
		t.Fatalf("worker: %v", err)
	}
	if err := worker.WithRepos(testStore).Start(); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	t.Cleanup(worker.Shutdown)

	secret := []byte("e2e")
	hook := webhook.New(secret, testStore, client, nil)
	inst := &github.Installation{
		ID:      github.Ptr(instID),
		Account: &github.User{Login: github.Ptr(fixtureOwner), Type: github.Ptr("Organization")},
	}
	deliver(t, hook, secret, "installation_repositories", "e2e-missed-added", &github.InstallationRepositoriesEvent{
		Action:            github.Ptr("added"),
		Installation:      inst,
		RepositoriesAdded: []*github.Repository{{FullName: github.Ptr(fixtureOwner + "/" + name)}},
	})

	// Six attempts, without waiting out asynq's backoff between them.
	for attempt := int64(1); attempt <= 6; attempt++ {
		eventually(t, "the next attempt", func() bool { return repo.attempts.Load() >= attempt })
		if attempt == 6 {
			break
		}
		eventually(t, "the retry to be scheduled", func() bool { return insp.RunTask("ingest", taskID) == nil })
	}
	eventually(t, "the task to finish and be gone", func() bool {
		_, err := insp.GetTaskInfo("ingest", taskID)
		return errors.Is(err, asynq.ErrTaskNotFound)
	})
	if got := getJSON(t, "/api/v1/repos/"+fixtureOwner+"/"+name, nil); got != http.StatusNotFound {
		t.Fatalf("empty repository = %d, want 404", got)
	}

	repo.snap.Store(&ingest.RepoSnapshot{
		HeadSHA: "head1", DefaultBranch: "main", ConfigYAML: []byte("docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n"),
		Blobs: []ingest.BlobEntry{{
			Path: "docs/rfc/0001-intro.md", GitSHA: "s1", Content: doc("RFC-0001", "Intro", "# Intro"),
		}},
	})
	deliver(t, hook, secret, "push", "e2e-missed-push", &github.PushEvent{
		Ref: github.Ptr("refs/heads/main"),
		Repo: &github.PushEventRepository{
			Name:          github.Ptr(name),
			Owner:         &github.User{Login: github.Ptr(fixtureOwner), Type: github.Ptr("Organization")},
			DefaultBranch: github.Ptr("main"),
		},
		Installation: inst,
		Commits:      []*github.HeadCommit{{Added: []string{".docz.yaml", "docs/rfc/0001-intro.md"}}},
	})
	eventually(t, "the repository to be served", func() bool {
		return getJSON(t, "/api/v1/repos/"+fixtureOwner+"/"+name, nil) == http.StatusOK
	})

	if loud := logs.messages(); len(loud) != 0 {
		t.Errorf("the sequence logged %q, want nothing at Warn or above", loud)
	}
}
