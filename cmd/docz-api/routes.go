package main

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/donaldgifford/docz/v2/internal/adminapi"
	"github.com/donaldgifford/docz/v2/internal/auth"
	"github.com/donaldgifford/docz/v2/internal/authhttp"
	"github.com/donaldgifford/docz/v2/internal/config"
	"github.com/donaldgifford/docz/v2/internal/httpapi"
	"github.com/donaldgifford/docz/v2/internal/oauth"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/search"
	"github.com/donaldgifford/docz/v2/internal/session"
	"github.com/donaldgifford/docz/v2/internal/store"
	"github.com/donaldgifford/docz/v2/internal/telemetry"
	"github.com/donaldgifford/docz/v2/internal/webhook"
)

// surfaceDeps is what the HTTP surface is served from.
type surfaceDeps struct {
	store     *store.Store
	search    *search.Client
	queue     *queue.Client
	sessions  *session.Store
	tokens    tokenAuth
	providers []auth.Provider
	// authServer is nil when there is none: MCP off, or no login.
	authServer *oauth.Server
}

// newSurface builds every route docz-api serves.
func newSurface(cfg *config.Config, d *surfaceDeps) chi.Router {
	router := newRouter([]namedChecker{
		{name: "postgres", check: d.store.Ping},
		{name: "meilisearch", check: d.search.Health},
		{name: "redis", check: d.queue.Ping},
	})
	// The Prometheus scrape endpoint sits alongside the probes, outside the auth
	// gate (pull-based, typically scraped on the internal network).
	if cfg.Telemetry.MetricsEnabled {
		router.Handle("/metrics", telemetry.MetricsHandler())
	}
	// The /api/v1 gate: authentication (a bearer, the cookie, or the anonymous
	// principal) composed over the authorize seam, which resolves the allowed
	// repositories from the principal's scopes. See buildGate.
	gate := buildGate(cfg, d.store, d.sessions, d.tokens)
	// With MCP on, /mcp is mounted here and the /api/v1 gate gains the
	// token-only rate limiter (DESIGN-0023 §8).
	gate = mountMCP(router, cfg, d.store, d.search, gate)
	authHandler := authhttp.New(
		auth.NewRegistry(d.providers), d.sessions, d.store, []byte(cfg.Session.Secret.Reveal()),
	)
	// The read/search API, the two session-gated auth endpoints, and the admin
	// endpoints share the gate, as do the consent endpoints when the
	// authorization server is on.
	extras := []func(chi.Router){
		authHandler.MountAPI,
		adminapi.New(d.store, d.queue, d.search, cfg.OAuth.Issuer).Mount,
	}
	if d.authServer != nil {
		extras = append(extras, d.authServer.MountAPI)
	}
	httpapi.NewHandlerWithSearch(d.store, d.search).
		WithConfluenceExport(cfg.Confluence.Enabled()).
		Mount(router, gate, extras...)
	if d.authServer != nil {
		// The metadata documents and the three OAuth endpoints are public by
		// definition: the client has no token yet.
		d.authServer.MountPublic(router)
		slog.Info("authorization server mounted", "issuer", cfg.OAuth.Issuer, "consent", cfg.OAuth.SiteURL+"/oauth/consent")
	}
	if !cfg.AuthDisabled() {
		// /auth/login and /auth/callback are public (state is their CSRF guard).
		// Under none-mode there is no provider to redirect to, so the routes are
		// left unmounted and 404 — the absent-route precedent from search.
		authHandler.MountPublic(router)
	}

	// The GitHub webhook receiver sits outside /api/v1 and the auth gate: it is
	// authenticated by its HMAC signature, not a session. It inherits the
	// router's RequestID + Recoverer middleware and enqueues onto the same queue.
	webhookHandler := webhook.New(
		[]byte(cfg.GitHub.WebhookSecret.Reveal()), d.store, d.queue,
	)
	router.Post("/webhooks/github", webhookHandler.ServeHTTP)

	return router
}

// newRouter builds the base chi router with the liveness and readiness probes.
// The /api/v1 read routes are mounted onto it by the caller so they sit behind
// the authorize middleware while the probes stay open.
func newRouter(checkers []namedChecker) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	// RequestLogger + Instrument sit outside Recoverer so a recovered panic is
	// still logged and metered as a 500; probe paths are skipped inside them.
	r.Use(telemetry.RequestLogger(slog.Default()))
	r.Use(telemetry.Instrument())
	r.Use(middleware.Recoverer)
	r.Get("/healthz", handleHealthz)
	r.Get("/readyz", handleReadyz(checkers))
	// The OpenAPI contract is public (outside the /api/v1 auth gate) so consumers
	// like the docz-site can fetch the machine contract without a session. There
	// is no /docs UI page (IMPL-0002 OQ-3d); this raw spec is the only surface.
	r.Get("/openapi.yaml", handleOpenAPISpec)
	return r
}
