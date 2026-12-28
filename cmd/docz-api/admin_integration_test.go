//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/hibiken/asynq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/donaldgifford/docz/v2/api"
	"github.com/donaldgifford/docz/v2/internal/auth"
	"github.com/donaldgifford/docz/v2/internal/authorize"
	"github.com/donaldgifford/docz/v2/internal/config"
	"github.com/donaldgifford/docz/v2/internal/githubapp/githubtest"
	"github.com/donaldgifford/docz/v2/internal/oauth"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/search"
	"github.com/donaldgifford/docz/v2/internal/session"
	"github.com/donaldgifford/docz/v2/internal/store"
)

const meiliKey = "admin-test-key"

// backends is what every server under test shares.
type backends struct {
	store     *store.Store
	redisURL  string
	meiliHost string
}

func startContainer(t *testing.T, req *testcontainers.ContainerRequest, port string) string {
	ctr, err := testcontainers.GenericContainer(context.Background(), testcontainers.GenericContainerRequest{
		ContainerRequest: *req, Started: true,
	})
	if err != nil {
		t.Errorf("start %s: %v", req.Image, err)
		return ""
	}
	t.Cleanup(func() {
		if err := ctr.Terminate(context.Background()); err != nil {
			t.Logf("terminate %s: %v", req.Image, err)
		}
	})
	host, err := ctr.PortEndpoint(context.Background(), port, "")
	if err != nil {
		t.Errorf("%s endpoint: %v", req.Image, err)
	}
	return host
}

func startBackends(t *testing.T) *backends {
	t.Helper()
	b := &backends{}
	var wg sync.WaitGroup
	wg.Go(func() {
		b.redisURL = "redis://" + startContainer(t, &testcontainers.ContainerRequest{
			Image: "redis:7-alpine", ExposedPorts: []string{"6379/tcp"},
			WaitingFor: wait.ForLog("Ready to accept connections"),
		}, "6379/tcp")
	})
	wg.Go(func() {
		b.meiliHost = "http://" + startContainer(t, &testcontainers.ContainerRequest{
			Image: "getmeili/meilisearch:v1.12", ExposedPorts: []string{"7700/tcp"},
			Env:        map[string]string{"MEILI_MASTER_KEY": meiliKey, "MEILI_NO_ANALYTICS": "true"},
			WaitingFor: wait.ForHTTP("/health").WithPort("7700/tcp"),
		}, "7700/tcp")
	})
	var dsn string
	wg.Go(func() {
		ctx := context.Background()
		ctr, err := postgres.Run(ctx, "postgres:17-alpine",
			postgres.WithDatabase("docz_api"), postgres.WithUsername("docz"), postgres.WithPassword("secret"),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			t.Errorf("start postgres: %v", err)
			return
		}
		t.Cleanup(func() {
			if err := ctr.Terminate(ctx); err != nil {
				t.Logf("terminate postgres: %v", err)
			}
		})
		if dsn, err = ctr.ConnectionString(ctx, "sslmode=disable"); err != nil {
			t.Errorf("postgres dsn: %v", err)
		}
	})
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}
	if err := store.Migrate(t.Context(), dsn); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := store.NewPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	b.store = store.NewStore(pool)
	return b
}

// issuer is a trusted external issuer, such as a Keycloak realm.
type issuer struct {
	url string
	key *ecdsa.PrivateKey
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func newIssuer(t *testing.T) *issuer {
	t.Helper()
	iss := &issuer{key: newKey(t)}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var doc any = map[string]string{"issuer": iss.url, "jwks_uri": iss.url + "/keys"}
		if r.URL.Path == "/keys" {
			doc = jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &iss.key.PublicKey, KeyID: "k", Algorithm: "ES256", Use: "sig"}}}
		}
		if err := json.NewEncoder(w).Encode(doc); err != nil {
			t.Errorf("issuer: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	iss.url = srv.URL
	return iss
}

func (i *issuer) token(t *testing.T, audience, scope string) string {
	t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: i.key}, (&jose.SignerOptions{}).WithHeader("kid", "k"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := jwt.Signed(signer).Claims(&jwt.Claims{
		Issuer: i.url, Subject: "ci", Audience: jwt.Audience{audience}, Expiry: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).Claims(map[string]any{"scope": scope}).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// server is docz-api as runServer builds it, except for the listener.
type server struct {
	http.Handler

	cfg      *config.Config
	sessions *session.Store
	queue    *queue.Client
	search   *search.Client
}

func newServer(t *testing.T, b *backends, change func(*config.Config)) *server {
	t.Helper()
	cfg := &config.Config{
		Store:   config.StoreConfig{RedisURL: b.redisURL},
		Session: config.SessionConfig{Secret: "state", TTL: time.Hour},
		Auth:    config.AuthConfig{Providers: []string{"github"}, RedirectBase: "https://docz.example"},
		OAuth:   config.OAuthConfig{Issuer: "https://docz.example", SiteURL: "https://docz.example", AccessTTL: time.Hour, RefreshTTL: time.Hour},
		MCP:     config.MCPConfig{RateLimit: 1000},
		Authz:   config.AuthzConfig{ScopeMap: map[string][]string{"github:login:octocat": {authorize.ScopeAdmin}}},
	}
	change(cfg)

	s := &server{cfg: cfg, search: search.New(b.meiliHost, meiliKey)}
	providers, err := buildAuthProviders(t.Context(), cfg)
	if err != nil {
		t.Fatalf("providers: %v", err)
	}
	if s.sessions, err = session.New(b.redisURL, time.Hour, false); err != nil {
		t.Fatalf("sessions: %v", err)
	}
	t.Cleanup(func() { closeSession(s.sessions) })
	if s.queue, err = queue.NewClient(b.redisURL, 0); err != nil {
		t.Fatalf("queue: %v", err)
	}
	t.Cleanup(func() { closeQueueClient(s.queue) })
	tokens, authServer, err := buildAuthStack(t.Context(), cfg, b.store)
	if err != nil {
		t.Fatalf("auth stack: %v", err)
	}
	t.Cleanup(tokens.close)
	s.Handler = newSurface(cfg, &surfaceDeps{
		store: b.store, search: s.search, queue: s.queue, sessions: s.sessions,
		tokens: tokens, authServer: authServer, providers: providers,
	})
	return s
}

// caller adds who is asking to a request.
type caller func(*http.Request)

func bearer(token string) caller {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }
}

func (s *server) signedIn(t *testing.T, login string) caller {
	t.Helper()
	id, err := s.sessions.Issue(t.Context(), &auth.Identity{Provider: "github", Subject: login, Login: login})
	if err != nil {
		t.Fatalf("issue session: %v", err)
	}
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "docz_session", Value: id}) }
}

func nobody(*http.Request) {}

func (s *server) do(t *testing.T, as caller, method, path string, body any) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, http.NoBody)
	as(req)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if body != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), body); err != nil {
			t.Fatalf("%s %s = %d %s: %v", method, path, rec.Code, rec.Body, err)
		}
	}
	return rec.Code
}

// addedWebhook makes a request GitHub's word that the App was given a repository.
func addedWebhook(t *testing.T, installationID int64, fullName string) caller {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"action":             "added",
		"installation":       map[string]any{"id": installationID, "account": map[string]any{"login": "acme", "type": "Organization"}},
		"repositories_added": []any{map[string]any{"full_name": fullName}},
	})
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte("hook"))
	mac.Write(body)
	return func(r *http.Request) {
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.Header.Set("X-GitHub-Event", "installation_repositories")
		r.Header.Set("X-GitHub-Delivery", "added-"+fullName)
		r.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
}

// adminOperations returns "METHOD path" for each operation the spec tags admin,
// filled in for a repository nobody has.
func adminOperations(t *testing.T) []string {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(api.Spec)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	var ops []string
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			if slices.Contains(op.Tags, "admin") {
				ops = append(ops, method+" "+strings.NewReplacer("{owner}", "nobody", "{name}", "nothing").Replace(path))
			}
		}
	}
	if len(ops) != 5 {
		t.Fatalf("the spec has %d admin operations, want 5: %q", len(ops), ops)
	}
	return ops
}

const adminRepos = "/api/v1/admin/repos"

// TestAdminCallers is DESIGN-0031 section 7's table, row by row, with MCP on and
// off, over the routes and the gate the server really builds.
func TestAdminCallers(t *testing.T) {
	b := startBackends(t)
	keycloak := newIssuer(t)
	ownKey := newKey(t)
	der, err := x509.MarshalECPrivateKey(ownKey)
	if err != nil {
		t.Fatal(err)
	}
	ownPEM := config.Secret(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
	const audience = "https://docz.example/mcp"
	signer, err := oauth.NewSigner("https://docz.example", audience, ownKey, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	ownToken, err := signer.Issue(&oauth.Claims{Subject: "user:github:octocat", Login: "octocat", Scopes: []string{authorize.ScopeAdmin}})
	if err != nil {
		t.Fatal(err)
	}
	trusting := func(c *config.Config) { c.OAuth.TrustedIssuers = []string{keycloak.url} }
	withMCP := func(c *config.Config) { c.MCP.Enabled, c.OAuth.SigningKeyPEM = true, ownPEM }
	mcpAndTrust := func(c *config.Config) { withMCP(c); trusting(c) }
	none := func(c *config.Config) { c.Auth.Providers = []string{config.ProviderNone} }

	// The token rows differ in one way: a server that verifies no such token
	// ignores it, or does not know its issuer, and that is a 401.
	for _, tc := range []struct {
		name                  string
		change                func(*config.Config)
		nobody, own, external int
	}{
		{"plain", func(*config.Config) {}, 401, 401, 401},
		{"trusted issuer without MCP", trusting, 401, 401, 200},
		{"MCP", withMCP, 401, 403, 401},
		{"MCP and a trusted issuer", mcpAndTrust, 401, 403, 200},
		{"no login", none, 200, 200, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServer(t, b, tc.change)
			// Under none a cookie is ignored too: everyone is the anonymous admin.
			reader, elsewhere := 403, 401
			if s.cfg.AuthDisabled() {
				reader, elsewhere = 200, 200
			}
			for name, row := range map[string]struct {
				as   caller
				want int
			}{
				"not signed in":                      {nobody, tc.nobody},
				"signed in, no scope":                {s.signedIn(t, "reader"), reader},
				"signed in with the scope":           {s.signedIn(t, "octocat"), 200},
				"a token docz-api issued":            {bearer(ownToken), tc.own},
				"an external token with the scope":   {bearer(keycloak.token(t, audience, "public:read docz:admin")), tc.external},
				"an external token for another host": {bearer(keycloak.token(t, "https://other.example/mcp", "docz:admin")), elsewhere},
			} {
				if got := s.do(t, row.as, http.MethodGet, adminRepos, nil); got != row.want {
					t.Errorf("%s = %d, want %d", name, got, row.want)
				}
			}
			if !s.cfg.AuthDisabled() {
				as := s.signedIn(t, "reader")
				for _, op := range adminOperations(t) {
					method, path, _ := strings.Cut(op, " ")
					if got := s.do(t, as, method, path, nil); got != http.StatusForbidden {
						t.Errorf("%s as a reader = %d, want 403", op, got)
					}
				}
			}
			if !s.cfg.MCP.Enabled {
				for _, path := range []string{"/mcp", oauth.ProtectedResourcePath, oauth.AuthorizationServerPath, oauth.JWKSPath} {
					if got := s.do(t, nobody, http.MethodGet, path, nil); got != http.StatusNotFound {
						t.Errorf("GET %s with MCP off = %d, want 404", path, got)
					}
				}
			}
		})
	}

	t.Run("nobody is an admin by default", func(t *testing.T) {
		s := newServer(t, b, func(c *config.Config) { c.Authz.ScopeMap = nil })
		if got := s.do(t, s.signedIn(t, "octocat"), http.MethodGet, adminRepos, nil); got != http.StatusForbidden {
			t.Errorf("without a grant = %d, want 403", got)
		}
	})

	// What `curl` with a CI token does, on a server that has no MCP.
	t.Run("a token starts a check", func(t *testing.T) {
		s := newServer(t, b, trusting)
		var check struct{ Status string }
		as := bearer(keycloak.token(t, audience, authorize.ScopeAdmin))
		if got := s.do(t, as, http.MethodPost, adminRepos+"/check", &check); got != http.StatusAccepted || check.Status != "running" {
			t.Errorf("check = %d %+v, want a running one", got, check)
		}
	})
}

// TestAdminMissedRepository is the whole feature with a fake GitHub: a
// repository added to the App while it was empty, found by a check, ingested
// through the API, and then there for a reader.
func TestAdminMissedRepository(t *testing.T) {
	b := startBackends(t)
	gh := githubtest.New(t)
	inst := gh.Install(9, "acme")
	inst.Repos["late"] = &githubtest.Repo{}

	s := newServer(t, b, func(c *config.Config) {
		c.GitHub = config.GitHubConfig{AppID: githubtest.AppID, PrivateKey: config.Secret(gh.Key), WebhookSecret: "hook", APIBase: gh.URL}
	})
	if err := s.search.EnsureIndex(t.Context()); err != nil {
		t.Fatalf("search index: %v", err)
	}
	worker, err := newWorker(s.cfg, b.store, s.search, s.queue, nil)
	if err != nil {
		t.Fatalf("worker: %v", err)
	}
	if err := worker.Start(); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	t.Cleanup(worker.Shutdown)

	admin, reader := s.signedIn(t, "octocat"), s.signedIn(t, "reader")
	type repo struct{ Owner, Name, State, Reason string }
	type list struct {
		Check *struct{ Status string }
		Repos []repo
	}
	tracked := func() list {
		t.Helper()
		var l list
		if got := s.do(t, admin, http.MethodGet, adminRepos, &l); got != http.StatusOK {
			t.Fatalf("list = %d", got)
		}
		return l
	}
	until := func(what string, cond func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); !cond(); time.Sleep(50 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s: %+v", what, tracked())
			}
		}
	}
	check := func() {
		t.Helper()
		if got := s.do(t, admin, http.MethodPost, adminRepos+"/check", nil); got != http.StatusAccepted {
			t.Fatalf("check = %d", got)
		}
		until("the check", func() bool { l := tracked(); return l.Check != nil && l.Check.Status == "succeeded" })
	}

	if l := tracked(); l.Check != nil || len(l.Repos) != 0 {
		t.Fatalf("before anything = %+v, want nothing: no check runs by itself", l)
	}
	// Added while it is empty: its ingest gives up, and nothing says when it
	// stops being so. The retries are run without waiting out their backoff.
	if got := s.do(t, addedWebhook(t, 9, "acme/late"), http.MethodPost, "/webhooks/github", nil); got != http.StatusAccepted {
		t.Fatalf("webhook = %d", got)
	}
	insp := asynq.NewInspector(asynq.RedisClientOpt{Addr: strings.TrimPrefix(b.redisURL, "redis://")})
	t.Cleanup(func() { _ = insp.Close() })
	until("the first ingest to give up", func() bool {
		_, err := insp.GetTaskInfo("ingest", "ingest:acme/late")
		if errors.Is(err, asynq.ErrTaskNotFound) {
			return true
		}
		_ = insp.RunTask("ingest", "ingest:acme/late") // an error is a task that is running
		return false
	})
	check()
	if l := tracked(); len(l.Repos) != 0 {
		t.Fatalf("an empty repository is listed: %+v", l)
	}

	gh.Update(func() {
		inst.Repos["late"].Files = map[string]string{
			".docz.yaml":             "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\naccess:\n  scopes: [public:read]\n",
			"docs/rfc/0001-intro.md": "---\nid: RFC-0001\ntitle: Intro\nstatus: Draft\nauthor: A\ncreated: 2026-01-01\n---\n\n# RFC-0001: Intro\n",
		}
	})
	check()
	if l := tracked(); len(l.Repos) != 1 || l.Repos[0] != (repo{"acme", "late", "not_ingested", "never_ingested"}) {
		t.Fatalf("after the check = %+v, want acme/late not_ingested", l)
	}
	if got := s.do(t, reader, http.MethodGet, "/api/v1/repos/acme/late", nil); got != http.StatusNotFound {
		t.Fatalf("a reader before the ingest = %d, want 404: a check ingests nothing", got)
	}

	if got := s.do(t, admin, http.MethodPost, adminRepos+"/acme/late/ingest", nil); got != http.StatusAccepted {
		t.Fatalf("ingest = %d", got)
	}
	until("the ingest", func() bool { return tracked().Repos[0].State == "ingested" })
	if got := s.do(t, reader, http.MethodGet, "/api/v1/repos/acme/late/types/rfc/docs/RFC-0001", nil); got != http.StatusOK {
		t.Errorf("a reader after the ingest = %d, want 200", got)
	}
	if got := s.do(t, admin, http.MethodDelete, adminRepos+"/acme/late", nil); got != http.StatusConflict {
		t.Errorf("remove while visible = %d, want 409", got)
	}
}
