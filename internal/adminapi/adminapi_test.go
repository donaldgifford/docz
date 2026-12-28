package adminapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/auth"
	"github.com/donaldgifford/docz/v2/internal/authorize"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/session"
	"github.com/donaldgifford/docz/v2/internal/store"
)

const testIssuer = "https://docz.example"

// fake is the store, the queue, and the index, in memory. calls is what was
// asked of it, in order.
type fake struct {
	states   map[string]string // by "owner/name"
	noCheck  bool
	running  bool
	queueErr error
	indexErr error
	calls    []string
}

func (f *fake) call(parts ...string) { f.calls = append(f.calls, strings.Join(parts, " ")) }

func (f *fake) ListTrackedRepos(context.Context) ([]store.ListTrackedReposRow, error) {
	rows := make([]store.ListTrackedReposRow, 0, len(f.states))
	for repo, state := range f.states {
		owner, name, _ := strings.Cut(repo, "/")
		rows = append(rows, store.ListTrackedReposRow{Owner: owner, Name: name, State: state, Warnings: []byte("[]")})
	}
	slices.SortFunc(rows, func(a, b store.ListTrackedReposRow) int { return strings.Compare(a.Name, b.Name) })
	return rows, nil
}

func (f *fake) GetTrackedRepo(_ context.Context, owner, name string) (store.ListTrackedReposRow, error) {
	state, ok := f.states[owner+"/"+name]
	if !ok {
		return store.ListTrackedReposRow{}, store.ErrNotFound
	}
	return store.ListTrackedReposRow{Owner: owner, Name: name, State: state, Warnings: []byte("[]")}, nil
}

func (f *fake) QueueIngest(_ context.Context, owner, name string) (*store.QueuedIngest, error) {
	repo := owner + "/" + name
	if _, ok := f.states[repo]; !ok {
		return nil, store.ErrNotFound
	}
	f.call("mark", repo)
	f.states[repo] = "queued"
	return &store.QueuedIngest{InstallationID: 7, Owner: owner, Name: name}, nil
}

func (f *fake) UnqueueIngest(ctx context.Context, q *store.QueuedIngest) error {
	f.call("unmark", q.Owner+"/"+q.Name)
	return ctx.Err()
}

func (f *fake) RemoveRepo(_ context.Context, owner, name string) (int64, error) {
	switch f.states[owner+"/"+name] {
	case "":
		return 0, store.ErrNotFound
	case "not_visible":
		f.call("remove", owner+"/"+name)
		return 42, nil
	default:
		return 0, store.ErrStillVisible
	}
}

func (f *fake) LatestCheck(context.Context) (store.RepoCheck, error) {
	if f.noCheck {
		return store.RepoCheck{}, pgx.ErrNoRows
	}
	return store.RepoCheck{ID: 1, Status: "succeeded"}, nil
}

func (f *fake) StartCheck(_ context.Context, by string) (store.RepoCheck, bool, error) {
	f.call("check by", by)
	return store.RepoCheck{ID: 2, Status: "running", RequestedBy: by}, !f.running, nil
}

func (f *fake) FinishCheck(_ context.Context, _ int64, status store.CheckStatus, _ string, _ store.CheckCounts) error {
	f.call("finish", string(status))
	return nil
}

func (f *fake) EnqueueIngest(_ context.Context, job *queue.IngestJob) error {
	f.call("enqueue", job.Owner+"/"+job.Name, job.Reason)
	return f.queueErr
}

func (f *fake) EnqueueCheck(context.Context) error {
	f.call("enqueue check")
	return f.queueErr
}

func (f *fake) DeleteRepoDocuments(_ context.Context, id int64) error {
	if id == 42 {
		f.call("purge")
	}
	return f.indexErr
}

func adminSession() *session.Session {
	return &session.Session{
		Identity: auth.Identity{Provider: "github", Subject: "42", Login: "octocat"},
		Scopes:   []string{"public:read", authorize.ScopeAdmin},
	}
}

// serve sends one request as sess, or as nobody.
func serve(t *testing.T, f *fake, sess *session.Session, method, path string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := chi.NewRouter()
	r.Route("/api/v1", New(f, f, f, testIssuer+"/").Mount)
	ctx := t.Context()
	if sess != nil {
		ctx = session.ContextWithSession(ctx, sess)
	}
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/admin/repos"+path, http.NoBody)
	for i := 0; i < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRequireAdmin(t *testing.T) {
	t.Parallel()
	token := func(issuer string, scopes ...string) *session.Session {
		return &session.Session{Via: session.ViaToken, Issuer: issuer, Identity: auth.Identity{Provider: issuer, Subject: "s"}, Scopes: scopes}
	}
	reader := adminSession()
	reader.Scopes = []string{"public:read", "docz:read", "team:read"}

	for _, tc := range []struct {
		name string
		sess *session.Session
		want int
	}{
		{"nobody", nil, http.StatusUnauthorized},
		{"a reader", reader, http.StatusForbidden},
		{"an admin", adminSession(), http.StatusOK},
		{"docz-api's own token claiming it", token(testIssuer, authorize.ScopeAdmin), http.StatusForbidden},
		{"the same with a slash", token(testIssuer+"/", authorize.ScopeAdmin), http.StatusForbidden},
		{"another issuer's token", token("https://keycloak.example/realms/docz", authorize.ScopeAdmin), http.StatusOK},
		{"another issuer's token without it", token("https://keycloak.example/realms/docz", "public:read"), http.StatusForbidden},
	} {
		if got := serve(t, &fake{}, tc.sess, http.MethodGet, "").Code; got != tc.want {
			t.Errorf("%s = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// A browser on another site may read nothing it could not before, and change
// nothing. A caller that is no browser sends neither header.
func TestCrossOrigin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		header []string
		want   int
	}{
		{"same origin", []string{"Sec-Fetch-Site", "same-origin"}, http.StatusAccepted},
		{"no browser", nil, http.StatusAccepted},
		{"another site", []string{"Sec-Fetch-Site", "cross-site"}, http.StatusForbidden},
		{"another site, old browser", []string{"Origin", "https://evil.example"}, http.StatusForbidden},
		{"a subdomain", []string{"Sec-Fetch-Site", "same-site"}, http.StatusForbidden},
	} {
		f := &fake{}
		rec := serve(t, f, adminSession(), http.MethodPost, "/check", tc.header...)
		if rec.Code != tc.want || (tc.want == http.StatusForbidden) != (len(f.calls) == 0) {
			t.Errorf("%s = %d after %q, want %d", tc.name, rec.Code, f.calls, tc.want)
		}
		if tc.want == http.StatusForbidden && !strings.HasPrefix(rec.Body.String(), `{"error":`) {
			t.Errorf("%s = %q, want the error envelope", tc.name, rec.Body)
		}
	}
}

func TestActions(t *testing.T) {
	t.Parallel()
	down := errors.New("redis at 10.0.0.1 is down")
	states := func() map[string]string {
		return map[string]string{
			"a/broken": "invalid_config", "a/fine": "ingested", "a/gone": "not_visible", "a/new1": "not_ingested", "a/new2": "not_ingested",
		}
	}
	for _, tc := range []struct {
		name         string
		fake         fake
		method, path string
		want         int
		body         string // part of it
		calls        []string
	}{
		{
			name: "a check", method: http.MethodPost, path: "/check", want: 202, body: `"requested_by":"octocat"`,
			calls: []string{"check by octocat", "enqueue check"},
		},
		{
			name: "a check while one runs", fake: fake{running: true}, method: http.MethodPost, path: "/check", want: 202,
			calls: []string{"check by octocat"},
		},
		{
			name: "a check that cannot be enqueued", fake: fake{queueErr: down}, method: http.MethodPost, path: "/check",
			want: 500, body: `{"error":"internal error"}`, calls: []string{"check by octocat", "enqueue check", "finish failed"},
		},
		{
			name: "ingest one", method: http.MethodPost, path: "/a/broken/ingest", want: 202, body: `"state":"queued"`,
			calls: []string{"mark a/broken", "enqueue a/broken manual"},
		},
		{name: "ingest an unknown one", method: http.MethodPost, path: "/a/nope/ingest", want: 404},
		{
			name: "ingest one that cannot be enqueued", fake: fake{queueErr: down}, method: http.MethodPost, path: "/a/new1/ingest",
			want: 500, body: `{"error":"internal error"}`, calls: []string{"mark a/new1", "enqueue a/new1 manual", "unmark a/new1"},
		},
		{
			name: "ingest all", method: http.MethodPost, path: "/ingest", want: 202, body: `{"queued":2}`,
			calls: []string{"mark a/new1", "enqueue a/new1 manual", "mark a/new2", "enqueue a/new2 manual"},
		},
		{
			name: "ingest all stops at the first that cannot be enqueued", fake: fake{queueErr: down},
			method: http.MethodPost, path: "/ingest", want: 500,
			calls: []string{"mark a/new1", "enqueue a/new1 manual", "unmark a/new1"},
		},
		{name: "remove", method: http.MethodDelete, path: "/a/gone", want: 204, calls: []string{"remove a/gone", "purge"}},
		{
			name: "remove, with the index down", fake: fake{indexErr: down}, method: http.MethodDelete, path: "/a/gone", want: 204,
			calls: []string{"remove a/gone", "purge"},
		},
		{name: "remove one that is visible", method: http.MethodDelete, path: "/a/fine", want: 409},
		{name: "remove an unknown one", method: http.MethodDelete, path: "/a/nope", want: 404},
		{name: "list before any check", fake: fake{noCheck: true}, method: http.MethodGet, want: 200, body: `{"check":null,"repos":[{`},
	} {
		tc.fake.states = states()
		rec := serve(t, &tc.fake, adminSession(), tc.method, tc.path)
		if rec.Code != tc.want || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("%s = %d %s, want %d with %s", tc.name, rec.Code, rec.Body, tc.want, tc.body)
		}
		if !slices.Equal(tc.fake.calls, tc.calls) {
			t.Errorf("%s did %q, want %q", tc.name, tc.fake.calls, tc.calls)
		}
	}
}

// Every accepted change leaves a line naming who, what, and which repository.
func TestAudit(t *testing.T) { //nolint:paralleltest // replaces the default logger
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	for _, tc := range []struct{ method, path, want string }{
		{http.MethodPost, "/check", "action=check principal=user:github:42 via=cookie"},
		{http.MethodPost, "/ingest", "action=ingest principal=user:github:42 via=cookie repo=a/new"},
		{http.MethodPost, "/a/new/ingest", "action=ingest principal=user:github:42 via=cookie repo=a/new"},
		{http.MethodDelete, "/a/gone", "action=remove principal=user:github:42 via=cookie repo=a/gone"},
	} {
		logs.Reset()
		serve(t, &fake{states: map[string]string{"a/new": "not_ingested", "a/gone": "not_visible"}}, adminSession(), tc.method, tc.path)
		if !strings.Contains(logs.String(), "level=INFO msg=\"admin action\" "+tc.want) {
			t.Errorf("%s %s logged %q, want %q", tc.method, tc.path, logs.String(), tc.want)
		}
	}
}

func TestCallerName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		who  auth.Identity
		want string
	}{
		{"a GitHub login", auth.Identity{Subject: "42", Login: "octocat", Email: "a@example.com"}, "octocat"},
		{"an OIDC username", auth.Identity{Subject: "0b9f", Name: "octocat", Email: "a@example.com"}, "octocat"},
		{"an email", auth.Identity{Subject: "0b9f", Email: "a@example.com"}, "a@example.com"},
		{"nothing but a subject", auth.Identity{Subject: "0b9f"}, "0b9f"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := session.ContextWithSession(t.Context(), &session.Session{Identity: tt.who})
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", http.NoBody)
			if got := callerName(r); got != tt.want {
				t.Errorf("callerName() = %q, want %q", got, tt.want)
			}
		})
	}
}
