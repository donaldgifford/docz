package telemetry

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// The label names shared by several instruments.
const (
	labelReason = "reason"
	labelStatus = "status"
)

// The Prometheus instruments are package-level and registered once on the
// default registry (the idiomatic client_golang pattern). Route/reason labels
// are bounded (chi route templates, a small set of reasons) so cardinality
// stays flat. The default registry also carries Go-runtime and process
// collectors, so /metrics exposes them for free.
var (
	httpRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_http_requests_total",
		Help: "Total HTTP requests by method, matched route, and status code.",
	}, []string{"method", "route", labelStatus})

	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "docz_api_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds by method and matched route.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})

	ingestJobs = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_ingest_jobs_total",
		Help: "Total ingest jobs processed by trigger reason and outcome.",
	}, []string{labelReason, labelStatus})

	ingestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "docz_api_ingest_job_duration_seconds",
		Help: "Ingest job duration in seconds by trigger reason.",
		// Wider than DefBuckets (which tops out at 10s): a GitHub-bound ingest
		// of a large repo can run tens of seconds, and those must not all
		// collapse into the +Inf bucket where the tail is invisible.
		Buckets: []float64{0.1, 0.5, 1, 2.5, 5, 10, 30, 60, 120},
	}, []string{labelReason})

	repoChecks = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_repo_checks_total",
		Help: "Total checks for missed repositories by how they ended.",
	}, []string{labelStatus})

	repoCheckDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name: "docz_api_repo_check_duration_seconds",
		Help: "Duration of a check for missed repositories in seconds.",
		// The job's own timeout is ten minutes.
		Buckets: []float64{1, 5, 10, 30, 60, 120, 300, 600},
	})

	exportJobs = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_export_jobs_total",
		Help: "Total Confluence export jobs by trigger reason and status.",
	}, []string{labelReason, labelStatus})

	exportDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "docz_api_export_job_duration_seconds",
		Help: "Confluence export job duration in seconds by trigger reason.",
		// A first export of a large repository makes hundreds of requests,
		// so the buckets run to ten minutes (DESIGN-0021 §9).
		Buckets: []float64{1, 5, 10, 30, 60, 120, 300, 600},
	}, []string{labelReason})

	exportPages = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_export_pages_total",
		Help: "Total Confluence pages exported, by the action taken.",
	}, []string{"action"})

	tokenVerifications = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_token_verifications_total",
		Help: "Bearer tokens verified, by the issuer claimed and whether the token was accepted.",
	}, []string{"issuer", "status"})

	oauthTokens = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_oauth_tokens_total",
		Help: "Token endpoint requests, by grant type and whether a token was issued.",
	}, []string{"grant", "status"})

	mcpCalls = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_mcp_calls_total",
		Help: "MCP requests by tool (the Mcp-Name header for a tool call, else the method) and outcome.",
	}, []string{"tool", labelStatus})

	mcpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "docz_api_mcp_call_duration_seconds",
		Help:    "MCP request duration in seconds by tool.",
		Buckets: prometheus.DefBuckets,
	}, []string{"tool"})

	rateLimited = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "docz_api_rate_limited_total",
		Help: "Requests answered 429 by the per-principal limiter, by surface (mcp or api) and how the caller authenticated.",
	}, []string{"surface", "via"})
)

// ObserveOAuthToken records one token endpoint request (DESIGN-0023 §8).
// grant is the grant_type as sent ("unknown" when empty); status is "ok"
// or "rejected". It has the oauth.ServerOptions.Observe shape.
func ObserveOAuthToken(grant, status string) {
	if grant == "" {
		grant = "unknown"
	}
	oauthTokens.WithLabelValues(grant, status).Inc()
}

// ObserveTokenVerification records one bearer verification (DESIGN-0023
// §9). issuer is the token's iss claim when it parsed, else "unknown";
// status is "ok" or "rejected". It has the oauth.VerifierOptions.Observe
// shape so the verifier records it without importing this package.
func ObserveTokenVerification(issuer, status string) {
	if issuer == "" {
		issuer = "unknown"
	}
	tokenVerifications.WithLabelValues(issuer, status).Inc()
}

// MetricsHandler serves the Prometheus exposition of the default registry
// (docz-api instruments plus Go-runtime and process collectors). The caller
// mounts it at /metrics when metrics are enabled.
func MetricsHandler() http.Handler { return promhttp.Handler() }

// observeHTTP records one completed HTTP request.
func observeHTTP(method, route string, status int, dur time.Duration) {
	httpRequests.WithLabelValues(method, route, strconv.Itoa(status)).Inc()
	httpDuration.WithLabelValues(method, route).Observe(dur.Seconds())
}

// ObserveIngest records one completed ingest job. status is "success",
// "failure", or "skipped" for a repository with nothing to ingest: no manifest,
// or no commit by the last attempt. It is called by the queue worker after each
// job, and once per failed attempt.
func ObserveIngest(reason, status string, dur time.Duration) {
	ingestJobs.WithLabelValues(reason, status).Inc()
	ingestDuration.WithLabelValues(reason).Observe(dur.Seconds())
}

// ObserveCheck records one finished check for missed repositories. status is
// succeeded, partial, or failed.
func ObserveCheck(status string, dur time.Duration) {
	repoChecks.WithLabelValues(status).Inc()
	repoCheckDuration.Observe(dur.Seconds())
}

// ObserveExport records one completed export job. status is the run's
// status: succeeded, partial, failed, disabled, or refused.
func ObserveExport(reason, status string, dur time.Duration) {
	exportJobs.WithLabelValues(reason, status).Inc()
	exportDuration.WithLabelValues(reason).Observe(dur.Seconds())
}

// ObserveExportPages adds n pages that took action (created, updated,
// unchanged, skipped, archived, failed).
func ObserveExportPages(action string, n int) {
	if n > 0 {
		exportPages.WithLabelValues(action).Add(float64(n))
	}
}

// ObserveMCPCall records one MCP request (DESIGN-0023 §8). tool is the
// Mcp-Name header's value for a tool call and the method otherwise, so the
// label set is the tool set plus a handful of methods; status is "ok" or
// "error".
func ObserveMCPCall(tool, status string, dur time.Duration) {
	mcpCalls.WithLabelValues(tool, status).Inc()
	mcpDuration.WithLabelValues(tool).Observe(dur.Seconds())
}

// ObserveRateLimited records one request the limiter refused (IMPL-0026
// question 7): a throttled caller is an operations signal, so it lands in
// Prometheus rather than in a log line. surface is "mcp" or "api"; via is
// how the caller authenticated.
func ObserveRateLimited(surface, via string) {
	rateLimited.WithLabelValues(surface, via).Inc()
}
