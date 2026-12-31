package webhook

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
	"slices"
	"testing"

	"github.com/google/go-github/v88/github"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/donaldgifford/docz/v3/internal/queue"
	"github.com/donaldgifford/docz/v3/internal/store"
)

// testSecret is the shared HMAC secret used across the handler tests.
var testSecret = []byte("webhook-shared-secret")

// --- fakes ---------------------------------------------------------------

// fakeStore records calls so a test can assert what the handler persisted. Its
// repos map backs both GetRepo and HideRepo; a missing key surfaces as
// pgx.ErrNoRows or as nothing hidden, mirroring the real store.
type fakeStore struct {
	deliveries  map[string]bool
	recordErr   error
	upserts     []store.InstallationInput
	ensured     []store.InstallationInput
	hiddenInsts []int64
	repos       map[string]store.Repo
	hiddenRepos []string
	hideReason  store.IngestReason
	hideErr     error
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		deliveries: map[string]bool{},
		repos:      map[string]store.Repo{},
	}
}

func (f *fakeStore) RecordDelivery(_ context.Context, deliveryID, _ string) (bool, error) {
	if f.recordErr != nil {
		return false, f.recordErr
	}
	if f.deliveries[deliveryID] {
		return false, nil
	}
	f.deliveries[deliveryID] = true
	return true, nil
}

func (f *fakeStore) UpsertInstallation(_ context.Context, in store.InstallationInput) error {
	f.upserts = append(f.upserts, in)
	return nil
}

func (f *fakeStore) EnsureInstallation(_ context.Context, in store.InstallationInput) error {
	f.ensured = append(f.ensured, in)
	return nil
}

func (f *fakeStore) HideInstallation(
	_ context.Context, id int64, reason store.IngestReason, _ string,
) (int, error) {
	f.hiddenInsts, f.hideReason = append(f.hiddenInsts, id), reason
	return len(f.repos), f.hideErr
}

func (f *fakeStore) GetRepo(_ context.Context, owner, name string) (store.Repo, error) {
	if repo, ok := f.repos[owner+"/"+name]; ok {
		return repo, nil
	}
	return store.Repo{}, pgx.ErrNoRows
}

func (f *fakeStore) HideRepo(
	_ context.Context, owner, name string, reason store.IngestReason, _ string,
) (bool, error) {
	key := owner + "/" + name
	f.hiddenRepos, f.hideReason = append(f.hiddenRepos, key), reason
	_, ok := f.repos[key]
	return ok, f.hideErr
}

// fakeEnqueuer collects enqueued jobs.
type fakeEnqueuer struct {
	jobs []*queue.IngestJob
	err  error
}

func (f *fakeEnqueuer) EnqueueIngest(_ context.Context, job *queue.IngestJob) error {
	if f.err != nil {
		return f.err
	}
	f.jobs = append(f.jobs, job)
	return nil
}

// --- helpers -------------------------------------------------------------

// signBody returns the "sha256=<hex>" header value GitHub would send for body.
func signBody(t *testing.T, secret, body []byte) string {
	t.Helper()
	mac := hmac.New(sha256.New, secret)
	if _, err := mac.Write(body); err != nil {
		t.Fatalf("hmac write: %v", err)
	}
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// mustJSON marshals v or fails the test.
func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

// newRequest builds a webhook POST with the given headers set (a header is
// omitted when its value is empty).
func newRequest(event, delivery string, body []byte, sig string) *http.Request {
	req := httptest.NewRequestWithContext(
		context.Background(), http.MethodPost, "/webhooks/github", bytes.NewReader(body),
	)
	req.Header.Set("X-GitHub-Event", event)
	if delivery != "" {
		req.Header.Set("X-GitHub-Delivery", delivery)
	}
	if sig != "" {
		req.Header.Set("X-Hub-Signature-256", sig)
	}
	return req
}

// serve signs body, builds the request, and runs it through a fresh handler,
// returning the recorder and the wired fakes for assertions.
func serve(
	t *testing.T, st *fakeStore, event, delivery string, body []byte,
) (*httptest.ResponseRecorder, *fakeEnqueuer) {
	t.Helper()
	enq := &fakeEnqueuer{}
	h := New(testSecret, st, enq)
	req := newRequest(event, delivery, body, signBody(t, testSecret, body))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr, enq
}

func pushBody(t *testing.T, instID int64, name, defaultBranch, ref string, changed ...string) []byte {
	t.Helper()
	const owner = "acme"
	return mustJSON(t, &github.PushEvent{
		Ref: github.Ptr(ref),
		Repo: &github.PushEventRepository{
			Name:          github.Ptr(name),
			FullName:      github.Ptr(owner + "/" + name),
			Owner:         &github.User{Login: github.Ptr(owner)},
			DefaultBranch: github.Ptr(defaultBranch),
		},
		Installation: &github.Installation{ID: github.Ptr(instID)},
		Commits:      []*github.HeadCommit{{Modified: changed}},
	})
}

func installationBody(t *testing.T, action string, instID int64, account string, repoFullNames ...string) []byte {
	t.Helper()
	repos := make([]*github.Repository, 0, len(repoFullNames))
	for _, fn := range repoFullNames {
		repos = append(repos, &github.Repository{FullName: github.Ptr(fn)})
	}
	return mustJSON(t, &github.InstallationEvent{
		Action: github.Ptr(action),
		Installation: &github.Installation{
			ID:      github.Ptr(instID),
			Account: &github.User{Login: github.Ptr(account), Type: github.Ptr("Organization")},
		},
		Repositories: repos,
	})
}

// --- HMAC verification ---------------------------------------------------

func TestVerifyHMAC(t *testing.T) {
	t.Parallel()
	secret := []byte("s3cr3t")
	body := []byte(`{"zen":"keep it simple"}`)
	valid := signBody(t, secret, body)

	// nearMiss flips the final hex nibble of a valid signature: same length,
	// same prefix, wrong tail — hmac.Equal must still reject it.
	nearMiss := valid[:len(valid)-1] + "0"
	if nearMiss == valid {
		nearMiss = valid[:len(valid)-1] + "1"
	}

	tests := []struct {
		name   string
		sig    string
		secret []byte
		body   []byte
		want   bool
	}{
		{"valid", valid, secret, body, true},
		{"wrong secret", signBody(t, []byte("other"), body), secret, body, false},
		{"tampered body", valid, secret, []byte(`{"zen":"tampered"}`), false},
		{"missing header", "", secret, body, false},
		{"missing prefix", hex.EncodeToString([]byte("nope")), secret, body, false},
		{"non-hex digest", signaturePrefix + "zzzz", secret, body, false},
		{"near miss", nearMiss, secret, body, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := verifyHMAC(tc.secret, tc.body, tc.sig); got != tc.want {
				t.Errorf("verifyHMAC() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestServeHTTPRejectsBadSignature(t *testing.T) {
	body := pushBody(t, 1, "widgets", "main", "refs/heads/main", "docs/rfc/RFC-0001.md")

	tests := []struct {
		name string
		sig  string
	}{
		{"wrong secret", signBody(t, []byte("attacker"), body)},
		{"tampered body", signBody(t, testSecret, []byte(`{"ref":"tampered"}`))},
		{"missing header", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := newFakeStore()
			enq := &fakeEnqueuer{}
			h := New(testSecret, st, enq)
			req := newRequest("push", "d-1", body, tc.sig)
			rr := httptest.NewRecorder()

			h.ServeHTTP(rr, req)

			if rr.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", rr.Code)
			}
			if len(st.deliveries) != 0 {
				t.Errorf("recorded %d deliveries, want 0 (no work on bad signature)", len(st.deliveries))
			}
			if len(enq.jobs) != 0 {
				t.Errorf("enqueued %d jobs, want 0 (no work on bad signature)", len(enq.jobs))
			}
		})
	}
}

// --- idempotency ---------------------------------------------------------

func TestServeHTTPReplayedDeliveryIsNoOp(t *testing.T) {
	st := newFakeStore()
	st.repos["acme/widgets"] = store.Repo{ID: 1, DocsDir: "docs"}
	body := pushBody(t, 1, "widgets", "main", "refs/heads/main", "docs/rfc/RFC-0001.md")

	enq := &fakeEnqueuer{}
	h := New(testSecret, st, enq)
	sig := signBody(t, testSecret, body)

	first := httptest.NewRecorder()
	h.ServeHTTP(first, newRequest("push", "delivery-42", body, sig))
	if first.Code != http.StatusAccepted {
		t.Fatalf("first delivery status = %d, want 202", first.Code)
	}

	second := httptest.NewRecorder()
	h.ServeHTTP(second, newRequest("push", "delivery-42", body, sig))
	if second.Code != http.StatusOK {
		t.Errorf("replayed delivery status = %d, want 200", second.Code)
	}
	if len(enq.jobs) != 1 {
		t.Errorf("enqueued %d jobs across a delivery + its replay, want 1", len(enq.jobs))
	}
}

// --- push routing --------------------------------------------------------

func TestServeHTTPPushEnqueuesOnRelevantChange(t *testing.T) {
	st := newFakeStore()
	st.repos["acme/widgets"] = store.Repo{ID: 7, DocsDir: "docs"}
	body := pushBody(t, 99, "widgets", "main", "refs/heads/main", "docs/rfc/RFC-0002.md")

	rr, enq := serve(t, st, "push", "d-push", body)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rr.Code)
	}
	if len(enq.jobs) != 1 {
		t.Fatalf("enqueued %d jobs, want 1", len(enq.jobs))
	}
	job := enq.jobs[0]
	if job.Owner != "acme" || job.Name != "widgets" || job.InstallationID != 99 || job.Reason != "push" {
		t.Errorf("job = %+v, want acme/widgets inst 99 reason push", job)
	}
}

// TestServeHTTPPushAdditionalDocEnqueues proves the repo-row plumbing end to
// end: a push touching only a root file listed in api_additional_docs (a JSONB
// column the handler must decode) re-ingests.
func TestServeHTTPPushAdditionalDocEnqueues(t *testing.T) {
	st := newFakeStore()
	st.repos["acme/widgets"] = store.Repo{
		ID:                7,
		DocsDir:           "docs",
		ApiAdditionalDocs: json.RawMessage(`["CONTRIBUTING.md"]`),
	}
	body := pushBody(t, 99, "widgets", "main", "refs/heads/main", "CONTRIBUTING.md")

	rr, enq := serve(t, st, "push", "d-push-extra", body)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rr.Code)
	}
	if len(enq.jobs) != 1 {
		t.Fatalf("enqueued %d jobs, want 1 (additional doc push must re-ingest)", len(enq.jobs))
	}
}

func TestServeHTTPPushSkips(t *testing.T) {
	tests := []struct {
		name           string
		repoConfigured bool
		ref            string
		changed        string
	}{
		{"non-default branch", true, "refs/heads/feature", "docs/rfc/RFC-1.md"},
		{"irrelevant path", true, "refs/heads/main", "README.md"},
		{"unknown repo without a manifest change", false, "refs/heads/main", "docs/rfc/RFC-1.md"},
		{"unknown repo on another branch", false, "refs/heads/feature", ".docz.yaml"},
		{"unknown repo tag", false, "refs/tags/v1.0.0", ".docz.yaml"},
		{"unknown repo manifest in a subdirectory", false, "refs/heads/main", "examples/.docz.yaml"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := newFakeStore()
			if tc.repoConfigured {
				st.repos["acme/widgets"] = store.Repo{ID: 1, DocsDir: "docs"}
			}
			body := pushBody(t, 1, "widgets", "main", tc.ref, tc.changed)

			rr, enq := serve(t, st, "push", "d-"+tc.name, body)

			if rr.Code != http.StatusAccepted {
				t.Errorf("status = %d, want 202", rr.Code)
			}
			if len(enq.jobs) != 0 {
				t.Errorf("enqueued %d jobs, want 0", len(enq.jobs))
			}
		})
	}
}

// TestServeHTTPPushUnknownRepo covers the repository docz-api first saw without
// a manifest: the push that brings one ingests it (INV-0041).
func TestServeHTTPPushUnknownRepo(t *testing.T) {
	tests := []struct {
		name    string
		commits []*github.HeadCommit
		want    bool
	}{
		{"manifest added", []*github.HeadCommit{{Added: []string{".docz.yaml"}}}, true},
		{"manifest modified", []*github.HeadCommit{{Modified: []string{".docz.yaml"}}}, true},
		{"manifest in an earlier commit", []*github.HeadCommit{
			{Added: []string{".docz.yaml"}}, {Modified: []string{"README.md"}},
		}, true},
		{"manifest removed", []*github.HeadCommit{{Removed: []string{".docz.yaml"}}}, false},
		{"no commits", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := newFakeStore()
			body := mustJSON(t, &github.PushEvent{
				Ref: github.Ptr("refs/heads/main"),
				Repo: &github.PushEventRepository{
					Name:          github.Ptr("widgets"),
					Owner:         &github.User{Login: github.Ptr("acme"), Type: github.Ptr("User")},
					DefaultBranch: github.Ptr("main"),
				},
				Installation: &github.Installation{ID: github.Ptr(int64(99))},
				Commits:      tc.commits,
			})

			rr, enq := serve(t, st, "push", "d-"+tc.name, body)

			if rr.Code != http.StatusAccepted {
				t.Fatalf("status = %d, want 202", rr.Code)
			}
			if !tc.want {
				if len(enq.jobs) != 0 || len(st.ensured) != 0 {
					t.Errorf("jobs = %d, installations ensured = %d, want none", len(enq.jobs), len(st.ensured))
				}
				return
			}
			want := queue.IngestJob{InstallationID: 99, Owner: "acme", Name: "widgets", Reason: "push_unknown"}
			if len(enq.jobs) != 1 || *enq.jobs[0] != want {
				t.Fatalf("jobs = %+v, want one %+v", enq.jobs, want)
			}
			wantInst := store.InstallationInput{ID: 99, AccountLogin: "acme", AccountType: "User"}
			if len(st.ensured) != 1 || st.ensured[0] != wantInst {
				t.Errorf("ensured = %+v, want one %+v", st.ensured, wantInst)
			}
			if len(st.upserts) != 0 {
				t.Errorf("upserts = %+v, want none: a push must not overwrite the account", st.upserts)
			}
		})
	}
}

func TestServeHTTPRepositoryVisibility(t *testing.T) {
	tests := []struct {
		name, action string
		registered   bool
		want         bool
	}{
		{"privatized", "privatized", true, true},
		{"publicized", "publicized", true, true},
		{"another action", "edited", true, false},
		{"not registered", "privatized", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := newFakeStore()
			if tc.registered {
				st.repos["acme/widgets"] = store.Repo{InstallationID: 99}
			}
			body := mustJSON(t, &github.RepositoryEvent{
				Action: github.Ptr(tc.action),
				Repo: &github.Repository{
					Name: github.Ptr("widgets"), Owner: &github.User{Login: github.Ptr("acme")},
				},
			})

			rr, enq := serve(t, st, "repository", "d-"+tc.name, body)

			if rr.Code != http.StatusAccepted {
				t.Fatalf("status = %d, want 202", rr.Code)
			}
			if len(st.hiddenRepos) != 0 {
				t.Errorf("hid %v, want the ingest to decide", st.hiddenRepos)
			}
			if !tc.want {
				if len(enq.jobs) != 0 {
					t.Errorf("jobs = %+v, want none", enq.jobs)
				}
				return
			}
			want := queue.IngestJob{InstallationID: 99, Owner: "acme", Name: "widgets", Reason: "visibility"}
			if len(enq.jobs) != 1 || *enq.jobs[0] != want {
				t.Errorf("jobs = %+v, want one %+v", enq.jobs, want)
			}
		})
	}
}

// --- onboarding / offboarding -------------------------------------------

func TestServeHTTPInstallationCreatedOnboards(t *testing.T) {
	st := newFakeStore()
	body := installationBody(t, "created", 55, "acme", "acme/widgets", "acme/gadgets")

	rr, enq := serve(t, st, "installation", "d-install", body)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rr.Code)
	}
	if len(st.upserts) != 1 || st.upserts[0].ID != 55 || st.upserts[0].AccountLogin != "acme" {
		t.Errorf("upserts = %+v, want one for installation 55/acme", st.upserts)
	}
	if len(enq.jobs) != 2 {
		t.Fatalf("enqueued %d jobs, want 2 (one per granted repo)", len(enq.jobs))
	}
	for _, job := range enq.jobs {
		if job.Reason != "onboard" || job.InstallationID != 55 {
			t.Errorf("job = %+v, want reason onboard inst 55", job)
		}
	}
}

func TestServeHTTPInstallationDeletedOffboards(t *testing.T) {
	st := newFakeStore()
	body := installationBody(t, "deleted", 55, "acme")

	rr, _ := serve(t, st, "installation", "d-uninstall", body)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rr.Code)
	}
	if !slices.Equal(st.hiddenInsts, []int64{55}) || st.hideReason != store.ReasonRemoved {
		t.Errorf("hidden installations = %v (%s), want [55] (removed)", st.hiddenInsts, st.hideReason)
	}
}

func TestServeHTTPInstallationReposAdded(t *testing.T) {
	st := newFakeStore()
	body := mustJSON(t, &github.InstallationRepositoriesEvent{
		Action: github.Ptr("added"),
		Installation: &github.Installation{
			ID:      github.Ptr(int64(12)),
			Account: &github.User{Login: github.Ptr("acme"), Type: github.Ptr("Organization")},
		},
		RepositoriesAdded: []*github.Repository{{FullName: github.Ptr("acme/newrepo")}},
	})

	rr, enq := serve(t, st, "installation_repositories", "d-added", body)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rr.Code)
	}
	if len(st.upserts) != 1 {
		t.Errorf("upserts = %d, want 1", len(st.upserts))
	}
	if len(enq.jobs) != 1 || enq.jobs[0].Name != "newrepo" || enq.jobs[0].Reason != "repo_added" {
		t.Errorf("jobs = %+v, want one repo_added for newrepo", enq.jobs)
	}
}

func TestServeHTTPInstallationReposRemoved(t *testing.T) {
	st := newFakeStore()
	st.repos["acme/oldrepo"] = store.Repo{ID: 9, DocsDir: "docs"}
	body := mustJSON(t, &github.InstallationRepositoriesEvent{
		Action:              github.Ptr("removed"),
		Installation:        &github.Installation{ID: github.Ptr(int64(12))},
		RepositoriesRemoved: []*github.Repository{{FullName: github.Ptr("acme/oldrepo")}},
	})

	rr, _ := serve(t, st, "installation_repositories", "d-removed", body)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rr.Code)
	}
	if !slices.Equal(st.hiddenRepos, []string{"acme/oldrepo"}) || st.hideReason != store.ReasonRemoved {
		t.Errorf("hidden repos = %v (%s), want [acme/oldrepo] (removed)", st.hiddenRepos, st.hideReason)
	}
}

func TestServeHTTPUnhandledEventAccepted(t *testing.T) {
	st := newFakeStore()
	body := mustJSON(t, &github.PingEvent{Zen: github.Ptr("Non-blocking is better than blocking.")})

	rr, enq := serve(t, st, "ping", "d-ping", body)

	if rr.Code != http.StatusAccepted {
		t.Errorf("status = %d, want 202", rr.Code)
	}
	if len(enq.jobs) != 0 {
		t.Errorf("enqueued %d jobs for ping, want 0", len(enq.jobs))
	}
}

// --- pure helpers --------------------------------------------------------

func TestShouldIngest(t *testing.T) {
	t.Parallel()
	push := func(ref, defaultBranch string, changed ...string) *github.PushEvent {
		return &github.PushEvent{
			Ref:     github.Ptr(ref),
			Repo:    &github.PushEventRepository{DefaultBranch: github.Ptr(defaultBranch)},
			Commits: []*github.HeadCommit{{Modified: changed}},
		}
	}

	tests := []struct {
		name    string
		event   *github.PushEvent
		docsDir string
		watched []string
		want    bool
	}{
		{"docs change on default branch", push("refs/heads/main", "main", "docs/rfc/RFC-1.md"), "docs", nil, true},
		{"config change on default branch", push("refs/heads/main", "main", ".docz.yaml"), "docs", nil, true},
		{"non-default branch", push("refs/heads/topic", "main", "docs/rfc/RFC-1.md"), "docs", nil, false},
		{"irrelevant path", push("refs/heads/main", "main", "src/main.go"), "docs", nil, false},
		{"docs_dir prefix is exact", push("refs/heads/main", "main", "documentation/x.md"), "docs", nil, false},
		{"no commits", push("refs/heads/main", "main"), "docs", nil, false},
		// Watched files (changelog, api landing page, additional docs) live
		// outside docs_dir, so they only match when the repo has opted in and
		// the path matches exactly.
		{
			"configured changelog change",
			push("refs/heads/main", "main", "CHANGELOG.md"), "docs",
			[]string{"CHANGELOG.md"},
			true,
		},
		{
			"configured chart changelog change",
			push("refs/heads/main", "main", "charts/acme/CHANGELOG.md"), "docs",
			[]string{"charts/acme/CHANGELOG.md"},
			true,
		},
		{
			"changelog change without an opted-in repo",
			push("refs/heads/main", "main", "CHANGELOG.md"), "docs", nil, false,
		},
		{
			"a different changelog than the configured one",
			push("refs/heads/main", "main", "CHANGELOG.md"), "docs",
			[]string{"charts/acme/CHANGELOG.md"},
			false,
		},
		{
			"changelog change on a non-default branch",
			push("refs/heads/topic", "main", "CHANGELOG.md"), "docs",
			[]string{"CHANGELOG.md"},
			false,
		},
		{
			"api landing page outside docs_dir",
			push("refs/heads/main", "main", "wiki/home.md"), "docs",
			[]string{"wiki/home.md"},
			true,
		},
		{
			"api additional doc at the repo root",
			push("refs/heads/main", "main", "CONTRIBUTING.md"), "docs",
			[]string{"CHANGELOG.md", "CONTRIBUTING.md"},
			true,
		},
		{
			"unrelated root file with watched files configured",
			push("refs/heads/main", "main", "LICENSE"), "docs",
			[]string{"CHANGELOG.md", "CONTRIBUTING.md"},
			false,
		},
		{
			"additional doc on a non-default branch",
			push("refs/heads/topic", "main", "CONTRIBUTING.md"), "docs",
			[]string{"CONTRIBUTING.md"},
			false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := shouldIngest(tc.event, tc.docsDir, tc.watched); got != tc.want {
				t.Errorf("shouldIngest() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestWatchedFiles pins the repo-row plumbing behind shouldIngest's watched
// set: NULL columns contribute nothing, populated columns contribute their
// exact paths, and a malformed JSONB array degrades to matching nothing
// instead of failing the webhook.
func TestWatchedFiles(t *testing.T) {
	t.Parallel()
	text := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

	tests := []struct {
		name string
		repo store.Repo
		want []string
	}{
		{"all columns NULL", store.Repo{}, nil},
		{
			"changelog only",
			store.Repo{ChangelogFile: text("CHANGELOG.md")},
			[]string{"CHANGELOG.md"},
		},
		{
			"api columns only",
			store.Repo{
				ApiLandingPage:    text("wiki/home.md"),
				ApiAdditionalDocs: json.RawMessage(`["CONTRIBUTING.md","SECURITY.md"]`),
			},
			[]string{"wiki/home.md", "CONTRIBUTING.md", "SECURITY.md"},
		},
		{
			"all three sources",
			store.Repo{
				ChangelogFile:     text("CHANGELOG.md"),
				ApiLandingPage:    text("docs/index.md"),
				ApiAdditionalDocs: json.RawMessage(`["CONTRIBUTING.md"]`),
			},
			[]string{"CHANGELOG.md", "docs/index.md", "CONTRIBUTING.md"},
		},
		{
			"malformed additional_docs JSON matches nothing",
			store.Repo{ApiAdditionalDocs: json.RawMessage(`{"not":"an array"}`)},
			nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := watchedFiles(&tc.repo); !slices.Equal(got, tc.want) {
				t.Errorf("watchedFiles() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOwnerName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		full      string
		wantOwner string
		wantName  string
		wantOK    bool
	}{
		{"acme/widgets", "acme", "widgets", true},
		{"acme/sub-widget.v2", "acme", "sub-widget.v2", true},
		{"noslash", "noslash", "", false}, // Cut returns (s,"",false) with no separator
		{"/widgets", "", "widgets", false},
		{"acme/", "acme", "", false},
		{"", "", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.full, func(t *testing.T) {
			t.Parallel()
			owner, name, ok := ownerName(&github.Repository{FullName: github.Ptr(tc.full)})
			if owner != tc.wantOwner || name != tc.wantName || ok != tc.wantOK {
				t.Errorf("ownerName(%q) = (%q,%q,%v), want (%q,%q,%v)",
					tc.full, owner, name, ok, tc.wantOwner, tc.wantName, tc.wantOK)
			}
		})
	}
}

// webhookLogCounter counts records by level.
type webhookLogCounter struct{ byLevel map[slog.Level]int }

func newWebhookLogCounter() *webhookLogCounter {
	return &webhookLogCounter{byLevel: map[slog.Level]int{}}
}

func (*webhookLogCounter) Enabled(context.Context, slog.Level) bool { return true }

//nolint:gocritic // hugeParam: signature mandated by slog.Handler.
func (c *webhookLogCounter) Handle(_ context.Context, rec slog.Record) error {
	c.byLevel[rec.Level]++
	return nil
}

func (c *webhookLogCounter) WithAttrs([]slog.Attr) slog.Handler { return c }
func (c *webhookLogCounter) WithGroup(string) slog.Handler      { return c }

// A payload that fails to parse has ALREADY passed HMAC verification, so it
// provably came from GitHub: the cause is schema drift or an event we cannot
// decode, and it must not be discarded silently (INV-0007 F7.3).
func TestServeHTTPLogsUnparseableVerifiedPayload(t *testing.T) {
	counter := newWebhookLogCounter()
	prev := slog.Default()
	slog.SetDefault(slog.New(counter))
	t.Cleanup(func() { slog.SetDefault(prev) })

	body := []byte(`{"ref": not-valid-json`)
	h := New(testSecret, newFakeStore(), &fakeEnqueuer{})
	req := newRequest("push", "d-parse", body, signBody(t, testSecret, body))
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
	if got := counter.byLevel[slog.LevelError]; got != 1 {
		t.Errorf("error records = %d, want 1", got)
	}
}

// failingBody reports a transport-level read failure, the shape a client that
// hangs up mid-upload takes on the server side.
type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errors.New("connection reset") }
func (failingBody) Close() error             { return nil }

// A body that will not read is the one failure that precedes HMAC verification,
// so it cannot log the payload — but it must still say why the delivery was
// dropped, since GitHub only records the 400 (INV-0007 F7.3).
func TestServeHTTPLogsBodyReadFailure(t *testing.T) {
	counter := newWebhookLogCounter()
	prev := slog.Default()
	slog.SetDefault(slog.New(counter))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := New(testSecret, newFakeStore(), &fakeEnqueuer{})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/github", failingBody{})
	req.Header.Set("X-GitHub-Event", "push")
	req.Header.Set("X-GitHub-Delivery", "d-readfail")
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
	if got := counter.byLevel[slog.LevelWarn]; got != 1 {
		t.Errorf("warn records = %d, want 1", got)
	}
}
