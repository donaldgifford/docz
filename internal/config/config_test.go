package config_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donaldgifford/docz/v2/internal/config"
)

const testPEM = "-----BEGIN RSA PRIVATE KEY-----\nMIIfakekeybody\n-----END RSA PRIVATE KEY-----\n"

// validEnv returns a complete, valid environment with the default github auth
// provider enabled. Tests copy it and override or clear individual keys.
func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":               "postgres://u:p@db:5432/docz?sslmode=disable",
		"REDIS_URL":                  "redis://redis:6379/0",
		"MEILI_HOST":                 "http://meili:7700",
		"MEILI_API_KEY":              "meili-key",
		"GITHUB_APP_ID":              "123456",
		"GITHUB_APP_PRIVATE_KEY":     testPEM,
		"GITHUB_WEBHOOK_SECRET":      "whsec",
		"SESSION_SECRET":             "sess",
		"AUTH_REDIRECT_BASE":         "https://docz-api.internal",
		"GITHUB_OAUTH_CLIENT_ID":     "gh-oauth-id",
		"GITHUB_OAUTH_CLIENT_SECRET": "gh-oauth-secret",
	}
}

// envKeys is every variable Load reads. load clears each one before applying
// the test's map, so a developer shell that exports the server's own
// configuration (an AUTH_PROVIDERS=none in particular, which makes the
// session and OAuth keys optional) cannot reach the code under test.
var envKeys = []string{
	"AUTH_PROVIDERS", "AUTH_REDIRECT_BASE", "AUTHZ_CACHE_TTL", "AUTHZ_SCOPE_MAP",
	"CONFLUENCE_API_TOKEN", "CONFLUENCE_EMAIL", "CONFLUENCE_SITE", "CONFLUENCE_SPACES",
	"DATABASE_URL", "DOCZ_SITE_URL", "REDIS_URL",
	"GITHUB_API_BASE", "GITHUB_APP_ID", "GITHUB_APP_PRIVATE_KEY", "GITHUB_WEBHOOK_SECRET",
	"GITHUB_OAUTH_CLIENT_ID", "GITHUB_OAUTH_CLIENT_SECRET",
	"HTTP_ADDR", "INGEST_DEBOUNCE",
	"KEYCLOAK_CLIENT_ID", "KEYCLOAK_CLIENT_SECRET", "KEYCLOAK_ISSUER", "KEYCLOAK_SCOPES",
	"LOG_FORMAT", "LOG_LEVEL",
	"MCP_ENABLED", "MCP_RATE_LIMIT",
	"MEILI_API_KEY", "MEILI_HOST", "METRICS_ENABLED",
	"OAUTH_ACCESS_TTL", "OAUTH_ISSUER", "OAUTH_REFRESH_TTL", "OAUTH_SIGNING_KEY", "OAUTH_TRUSTED_ISSUERS",
	"OKTA_CLIENT_ID", "OKTA_CLIENT_SECRET", "OKTA_ISSUER", "OKTA_SCOPES",
	"OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_SAMPLE_RATE", "OTEL_SERVICE_NAME",
	"REPOS_ON_PRIVATE",
	"SESSION_SECRET", "SESSION_TTL",
}

// load clears every key Load reads, applies env via t.Setenv (auto-restored),
// and calls config.Load. A key whose value is "" is set to empty, which Load
// treats as unset/missing.
func load(t *testing.T, env map[string]string) (config.Config, error) {
	t.Helper()
	for _, k := range envKeys {
		t.Setenv(k, "")
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
	return config.Load()
}

func TestLoadValid(t *testing.T) {
	cfg, err := load(t, validEnv())
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}

	if cfg.Store.DatabaseURL == "" || cfg.Store.RedisURL == "" {
		t.Errorf("store URLs not populated: %+v", cfg.Store)
	}
	if cfg.GitHub.AppID != 123456 {
		t.Errorf("AppID = %d, want 123456", cfg.GitHub.AppID)
	}
	if got := cfg.GitHub.PrivateKey.Reveal(); got != testPEM {
		t.Errorf("PrivateKey = %q, want the PEM body", got)
	}
	if cfg.GitHub.APIBase != "https://api.github.com" {
		t.Errorf("APIBase = %q, want the default", cfg.GitHub.APIBase)
	}
	if want := []string{"github"}; len(cfg.Auth.Providers) != 1 || cfg.Auth.Providers[0] != want[0] {
		t.Errorf("Providers = %v, want %v", cfg.Auth.Providers, want)
	}
	if cfg.Session.TTL != 720*time.Hour {
		t.Errorf("Session.TTL = %v, want 720h default", cfg.Session.TTL)
	}
	if cfg.Ingest.Debounce != 5*time.Second {
		t.Errorf("Ingest.Debounce = %v, want 5s default", cfg.Ingest.Debounce)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("HTTP.Addr = %q, want :8080 default", cfg.HTTP.Addr)
	}
	if cfg.Log.Level != "info" || cfg.Log.Format != "text" {
		t.Errorf("Log = %+v, want info/text defaults", cfg.Log)
	}
}

func TestLoadMissingRequired(t *testing.T) {
	required := []string{
		"DATABASE_URL", "REDIS_URL", "MEILI_HOST", "MEILI_API_KEY",
		"GITHUB_APP_ID", "GITHUB_APP_PRIVATE_KEY", "GITHUB_WEBHOOK_SECRET",
		"SESSION_SECRET", "AUTH_REDIRECT_BASE", "GITHUB_OAUTH_CLIENT_ID",
		"GITHUB_OAUTH_CLIENT_SECRET",
	}
	for _, name := range required {
		t.Run(name, func(t *testing.T) {
			env := validEnv()
			env[name] = "" // clear the one under test
			_, err := load(t, env)
			if !errors.Is(err, config.ErrInvalidConfig) {
				t.Fatalf("Load error = %v, want errors.Is ErrInvalidConfig", err)
			}
			if !strings.Contains(err.Error(), name) {
				t.Errorf("error %q does not mention %q", err, name)
			}
		})
	}
}

func TestLoadReposOnPrivate(t *testing.T) {
	for set, want := range map[string]string{"": config.RepoHide, "hide": config.RepoHide, "keep": config.RepoKeep} {
		env := validEnv()
		if set != "" {
			env["REPOS_ON_PRIVATE"] = set
		}
		cfg, err := load(t, env)
		if err != nil {
			t.Fatalf("Load with REPOS_ON_PRIVATE=%q: %v", set, err)
		}
		if cfg.Repos.OnPrivate != want {
			t.Errorf("REPOS_ON_PRIVATE=%q gives %q, want %q", set, cfg.Repos.OnPrivate, want)
		}
	}

	env := validEnv()
	env["REPOS_ON_PRIVATE"] = "remove"
	if _, err := load(t, env); !errors.Is(err, config.ErrInvalidConfig) || !strings.Contains(err.Error(), "REPOS_ON_PRIVATE") {
		t.Errorf("Load with REPOS_ON_PRIVATE=remove = %v, want ErrInvalidConfig naming it", err)
	}
}

func TestLoadOverridesAndDurations(t *testing.T) {
	env := validEnv()
	env["GITHUB_API_BASE"] = "https://ghe.example.com/api/v3"
	env["SESSION_TTL"] = "48h"
	env["INGEST_DEBOUNCE"] = "500ms"
	env["HTTP_ADDR"] = "127.0.0.1:9000"
	env["LOG_LEVEL"] = "debug"
	env["LOG_FORMAT"] = "json"

	cfg, err := load(t, env)
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}
	if cfg.GitHub.APIBase != "https://ghe.example.com/api/v3" {
		t.Errorf("APIBase = %q", cfg.GitHub.APIBase)
	}
	if cfg.Session.TTL != 48*time.Hour {
		t.Errorf("Session.TTL = %v, want 48h", cfg.Session.TTL)
	}
	if cfg.Ingest.Debounce != 500*time.Millisecond {
		t.Errorf("Ingest.Debounce = %v, want 500ms", cfg.Ingest.Debounce)
	}
	if cfg.HTTP.Addr != "127.0.0.1:9000" || cfg.Log.Level != "debug" || cfg.Log.Format != "json" {
		t.Errorf("overrides not applied: %+v %+v", cfg.HTTP, cfg.Log)
	}
}

func TestLoadAuthProviderConditional(t *testing.T) {
	env := validEnv()
	env["AUTH_PROVIDERS"] = "github, okta" // okta enabled but creds absent

	_, err := load(t, env)
	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Fatalf("Load error = %v, want ErrInvalidConfig", err)
	}
	for _, want := range []string{"OKTA_ISSUER", "OKTA_CLIENT_ID", "OKTA_CLIENT_SECRET"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestLoadAuthProviderEnabled(t *testing.T) {
	env := validEnv()
	env["AUTH_PROVIDERS"] = "github,keycloak"
	env["KEYCLOAK_ISSUER"] = "https://kc.example.com/realms/acme"
	env["KEYCLOAK_CLIENT_ID"] = "kc-id"
	env["KEYCLOAK_CLIENT_SECRET"] = "kc-secret"

	cfg, err := load(t, env)
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}
	if !cfg.AuthEnabled("keycloak") || !cfg.AuthEnabled("github") {
		t.Errorf("AuthEnabled: providers = %v", cfg.Auth.Providers)
	}
	if cfg.AuthEnabled("okta") {
		t.Error("AuthEnabled(okta) = true, want false")
	}
}

// TestLoadOIDCScopes pins the {OKTA,KEYCLOAK}_SCOPES contract: the default is
// the two scopes every issuer serves, "groups" is opt-in, and the two
// providers are configured independently — an issuer rejects the whole
// authorize request with invalid_scope for a scope its client is not
// assigned, so one may publish groups while the other cannot.
func TestLoadOIDCScopes(t *testing.T) {
	t.Run("default omits groups", func(t *testing.T) {
		cfg, err := load(t, validEnv())
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		want := []string{"profile", "email"}
		if !slices.Equal(cfg.Auth.Okta.Scopes, want) {
			t.Errorf("Okta.Scopes = %v, want %v", cfg.Auth.Okta.Scopes, want)
		}
		if !slices.Equal(cfg.Auth.Keycloak.Scopes, want) {
			t.Errorf("Keycloak.Scopes = %v, want %v", cfg.Auth.Keycloak.Scopes, want)
		}
	})

	t.Run("configured per provider", func(t *testing.T) {
		env := validEnv()
		env["OKTA_SCOPES"] = "profile, email, groups"
		env["KEYCLOAK_SCOPES"] = "profile"

		cfg, err := load(t, env)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if want := []string{"profile", "email", "groups"}; !slices.Equal(cfg.Auth.Okta.Scopes, want) {
			t.Errorf("Okta.Scopes = %v, want %v", cfg.Auth.Okta.Scopes, want)
		}
		if want := []string{"profile"}; !slices.Equal(cfg.Auth.Keycloak.Scopes, want) {
			t.Errorf("Keycloak.Scopes = %v, want %v", cfg.Auth.Keycloak.Scopes, want)
		}
	})
}

// none-mode is the first-setup shape: it must boot with no session secret, no
// redirect base, and no provider credentials at all, so an operator can prove
// GitHub App ingestion works before configuring a login provider.
func TestLoadAuthProvidersNoneDropsLoginRequirements(t *testing.T) {
	env := validEnv()
	env["AUTH_PROVIDERS"] = "none"
	for _, k := range []string{
		"SESSION_SECRET", "AUTH_REDIRECT_BASE",
		"GITHUB_OAUTH_CLIENT_ID", "GITHUB_OAUTH_CLIENT_SECRET",
	} {
		env[k] = ""
	}

	cfg, err := load(t, env)
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}
	if !cfg.AuthDisabled() {
		t.Errorf("AuthDisabled() = false, want true for providers %v", cfg.Auth.Providers)
	}
	if cfg.AuthEnabled("github") {
		t.Error("AuthEnabled(github) = true under none-mode")
	}
}

// "none" alongside a real provider describes two incompatible shapes, so it is
// a config error rather than a silent precedence rule.
func TestLoadAuthProvidersNoneMustBeAlone(t *testing.T) {
	env := validEnv()
	env["AUTH_PROVIDERS"] = "none,github"

	_, err := load(t, env)
	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Fatalf("Load error = %v, want ErrInvalidConfig", err)
	}
	if !strings.Contains(err.Error(), "must be the only entry") {
		t.Errorf("error %q does not explain the none-plus-provider conflict", err)
	}
}

// The GitHub App credentials are what none-mode exists to exercise, so they
// stay required.
func TestLoadAuthProvidersNoneStillRequiresGitHubApp(t *testing.T) {
	env := validEnv()
	env["AUTH_PROVIDERS"] = "none"
	env["GITHUB_APP_PRIVATE_KEY"] = ""

	_, err := load(t, env)
	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Fatalf("Load error = %v, want ErrInvalidConfig", err)
	}
	if !strings.Contains(err.Error(), "GITHUB_APP_PRIVATE_KEY") {
		t.Errorf("error %q does not mention GITHUB_APP_PRIVATE_KEY", err)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantSub string
	}{
		{"unknown provider", "AUTH_PROVIDERS", "github,bogus", "bogus"},
		{"empty providers", "AUTH_PROVIDERS", " , ", "at least one provider"},
		{"bad log level", "LOG_LEVEL", "verbose", "LOG_LEVEL"},
		{"bad log format", "LOG_FORMAT", "xml", "LOG_FORMAT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := validEnv()
			env[tt.key] = tt.value
			_, err := load(t, env)
			if !errors.Is(err, config.ErrInvalidConfig) {
				t.Fatalf("Load error = %v, want ErrInvalidConfig", err)
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Errorf("error %q does not contain %q", err, tt.wantSub)
			}
		})
	}
}

func TestLoadPrivateKeyFromFile(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "app.pem")
	if err := os.WriteFile(keyPath, []byte(testPEM), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}

	env := validEnv()
	env["GITHUB_APP_PRIVATE_KEY"] = keyPath // a path, not a PEM body

	cfg, err := load(t, env)
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}
	if got := cfg.GitHub.PrivateKey.Reveal(); got != testPEM {
		t.Errorf("PrivateKey = %q, want the file contents", got)
	}
}

func TestLoadPrivateKeyMissingFile(t *testing.T) {
	env := validEnv()
	env["GITHUB_APP_PRIVATE_KEY"] = filepath.Join(t.TempDir(), "does-not-exist.pem")

	_, err := load(t, env)
	if err == nil {
		t.Fatal("Load: expected an error for a missing key file")
	}
	// This is a read error, not a validation error.
	if errors.Is(err, config.ErrInvalidConfig) {
		t.Errorf("error = %v, want a file-read error, not ErrInvalidConfig", err)
	}
}

func TestSecretRedaction(t *testing.T) {
	s := config.Secret("hunter2")

	if got := s.String(); got != "REDACTED" {
		t.Errorf("String() = %q, want REDACTED", got)
	}
	if got := s.GoString(); got != "REDACTED" {
		t.Errorf("GoString() = %q, want REDACTED", got)
	}
	if got := s.LogValue().String(); got != "REDACTED" {
		t.Errorf("LogValue() = %q, want REDACTED", got)
	}
	if got := s.Reveal(); got != "hunter2" {
		t.Errorf("Reveal() = %q, want hunter2", got)
	}
	// No formatting verb may leak the value, even when the secret is a struct
	// field printed with %+v / %#v / %v.
	formatted := fmt.Sprintf("%s %v %+v %#v", s, s, struct{ S config.Secret }{S: s}, s)
	if strings.Contains(formatted, "hunter2") {
		t.Errorf("formatted output leaked the secret value: %s", formatted)
	}
}

func confluenceEnv() map[string]string {
	env := validEnv()
	env["CONFLUENCE_SITE"] = "https://example.atlassian.net/"
	env["CONFLUENCE_EMAIL"] = "bot@example.com"
	env["CONFLUENCE_API_TOKEN"] = "atlassian-token-value"
	env["CONFLUENCE_SPACES"] = " DOCZ, ,ENG "

	return env
}

func TestLoadConfluenceUnsetIsDisabled(t *testing.T) {
	env := validEnv()
	for _, k := range []string{"CONFLUENCE_SITE", "CONFLUENCE_EMAIL", "CONFLUENCE_API_TOKEN", "CONFLUENCE_SPACES"} {
		env[k] = ""
	}

	cfg, err := load(t, env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Confluence.Enabled() || cfg.Confluence.Allowed("https://example.atlassian.net", "DOCZ") {
		t.Errorf("Confluence %+v; want disabled and nothing allowed", cfg.Confluence)
	}
}

func TestLoadConfluence(t *testing.T) {
	cfg, err := load(t, confluenceEnv())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	c := cfg.Confluence
	if !c.Enabled() || c.Site != "https://example.atlassian.net" || !slices.Equal(c.Spaces, []string{"DOCZ", "ENG"}) {
		t.Fatalf("Confluence %+v; want enabled, the site trimmed, two spaces", c)
	}

	for _, tt := range []struct {
		site, space string
		want        bool
	}{
		{"https://example.atlassian.net", "DOCZ", true},
		{"https://example.atlassian.net/", "ENG", true},
		{"https://example.atlassian.net", "docz", false},
		{"https://other.atlassian.net", "DOCZ", false},
		{"https://example.atlassian.net", "OPS", false},
	} {
		if got := c.Allowed(tt.site, tt.space); got != tt.want {
			t.Errorf("Allowed(%q, %q) = %v; want %v", tt.site, tt.space, got, tt.want)
		}
	}
}

func TestLoadConfluenceMissing(t *testing.T) {
	for name, value := range map[string]string{
		"CONFLUENCE_SITE":   "",
		"CONFLUENCE_EMAIL":  "",
		"CONFLUENCE_SPACES": " , ",
	} {
		t.Run(name, func(t *testing.T) {
			env := confluenceEnv()
			env[name] = value

			_, err := load(t, env)
			if !errors.Is(err, config.ErrInvalidConfig) || !strings.Contains(err.Error(), name) {
				t.Errorf("err %v; want ErrInvalidConfig naming %s", err, name)
			}
		})
	}

	for _, site := range []string{"http://example.atlassian.net", "https://example.atlassian.net/wiki", "example.atlassian.net"} {
		t.Run(site, func(t *testing.T) {
			env := confluenceEnv()
			env["CONFLUENCE_SITE"] = site

			if _, err := load(t, env); !errors.Is(err, config.ErrInvalidConfig) || !strings.Contains(err.Error(), "CONFLUENCE_SITE") {
				t.Errorf("site %q: err %v; want ErrInvalidConfig naming CONFLUENCE_SITE", site, err)
			}
		})
	}

	// Every missing field is reported at once.
	env := confluenceEnv()
	env["CONFLUENCE_SITE"], env["CONFLUENCE_EMAIL"], env["CONFLUENCE_SPACES"] = "", "", ""

	_, err := load(t, env)
	for _, name := range []string{"CONFLUENCE_SITE", "CONFLUENCE_EMAIL", "CONFLUENCE_SPACES"} {
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("err %v; want it to name %s", err, name)
		}
	}
}

func TestLoadConfluenceTokenNeverPrinted(t *testing.T) {
	cfg, err := load(t, confluenceEnv())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	var logged bytes.Buffer

	slog.New(slog.NewTextHandler(&logged, nil)).Info("config", "confluence", cfg.Confluence, "token", cfg.Confluence.APIToken)

	for _, out := range []string{
		fmt.Sprintf("%v", cfg.Confluence), fmt.Sprintf("%+v", cfg.Confluence), fmt.Sprintf("%#v", cfg.Confluence),
		fmt.Sprintf("%+v", cfg), logged.String(),
	} {
		if strings.Contains(out, "atlassian-token-value") {
			t.Errorf("the token leaked: %s", out)
		}
	}
}

// TestEnvKeysCoverLoad pins envKeys to the keys Load actually reads, so a
// variable added to Load without a matching entry here fails by name rather
// than leaking in from the developer's shell.
func TestEnvKeysCoverLoad(t *testing.T) {
	// Load reads through config.go and the per-feature files beside it
	// (mcp.go), so every non-test source in the package is scanned.
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing sources: %v", err)
	}
	re := regexp.MustCompile(`v\.Get[A-Za-z0-9]+\("([a-z_]+)"\)`)
	read := map[string]bool{}
	for _, path := range sources {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			read[strings.ToUpper(m[1])] = true
		}
	}
	listed := map[string]bool{}
	for _, k := range envKeys {
		listed[k] = true
	}
	for k := range read {
		if !listed[k] {
			t.Errorf("Load reads %s but envKeys does not list it", k)
		}
	}
	for k := range listed {
		if !read[k] {
			t.Errorf("envKeys lists %s but Load does not read it", k)
		}
	}
}
