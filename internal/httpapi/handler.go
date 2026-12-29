// Package httpapi serves the docz-api read endpoints under /api/v1: onboarded
// repos, repo detail, doc types, and documents. Handlers read through a narrow
// store interface, resolve the {type} URL segment by name/id_prefix/alias, and
// map rows to the DESIGN-0001 wire DTOs. Every route runs behind the authorize
// middleware and hides repos outside the caller's allowed set as 404s.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/authorize"
	"github.com/donaldgifford/docz/v2/internal/search"
	"github.com/donaldgifford/docz/v2/internal/store"
)

// StoreReader is the read surface httpapi needs. *store.Store satisfies it.
type StoreReader interface {
	ListRepos(ctx context.Context) ([]store.Repo, error)
	GetRepo(ctx context.Context, owner, name string) (store.Repo, error)
	ListHiddenRepoIDs(ctx context.Context) ([]int64, error)
	GetDocTypesForRepo(ctx context.Context, repoID int64) ([]store.DocType, error)
	ListDocumentsByType(ctx context.Context, repoID int64, typeName string) ([]store.ListDocumentsByTypeRow, error)
	GetDocumentByID(ctx context.Context, repoID int64, docID string) (store.GetDocumentByIDRow, error)
	ListRepoPages(ctx context.Context, repoID int64) ([]store.ListRepoPagesRow, error)
	GetRepoPageByPath(ctx context.Context, repoID int64, path string) (store.RepoPage, error)
	GetConfluenceSync(ctx context.Context, repoID int64) (store.ConfluenceSync, error)
	ListConfluencePages(ctx context.Context, repoID int64) ([]store.ConfluencePage, error)
}

// Searcher is the search surface httpapi needs. *search.Client satisfies it.
type Searcher interface {
	Search(ctx context.Context, p *search.SearchParams) (search.SearchResult, error)
}

// *search.Client is the production Searcher.
var _ Searcher = (*search.Client)(nil)

// Handler serves the /api/v1 read and search routes. searcher is optional: when
// nil, the /search route is not mounted.
type Handler struct {
	store    StoreReader
	searcher Searcher
	// confluence reports whether this server exports to Confluence; when it
	// does not, every repository's sync reads disabled.
	confluence bool
}

// NewHandler builds a Handler over a store reader, without search.
func NewHandler(st StoreReader) *Handler {
	return &Handler{store: st}
}

// NewHandlerWithSearch builds a Handler with both the store reader and a
// searcher, enabling the /search route.
func NewHandlerWithSearch(st StoreReader, s Searcher) *Handler {
	return &Handler{store: st, searcher: s}
}

// WithConfluenceExport tells the handler whether the server runs Confluence
// exports (CONFLUENCE_API_TOKEN set). Off, the default, every repository's
// /confluence reads disabled on this server.
func (h *Handler) WithConfluenceExport(on bool) *Handler {
	h.confluence = on
	return h
}

// Mount registers the read routes on r behind the gate middleware (Phase 6
// composes the session gate and the authorize seam into gate). Liveness and
// readiness probes are mounted elsewhere and bypass it. The /search route is
// registered only when a searcher was provided. extras run inside the same
// gated /api/v1 group, letting callers add routes (e.g. the auth session /
// logout endpoints) that share the gate without re-declaring it.
func (h *Handler) Mount(r chi.Router, gate func(http.Handler) http.Handler, extras ...func(chi.Router)) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(gate)
		r.Get("/repos", h.listRepos)
		r.Route("/repos/{owner}/{name}", func(r chi.Router) {
			r.Get("/", h.getRepo)
			r.Get("/index", h.getRepoIndex)
			r.Get("/changelog", h.getRepoChangelog)
			r.Get("/confluence", h.getRepoConfluence)
			r.Get("/pages", h.listRepoPages)
			r.Get("/pages/*", h.getRepoPage)
			r.Get("/types", h.listTypes)
			r.Get("/types/{type}/docs", h.listDocs)
			r.Get("/types/{type}/docs/{doc_id}", h.getDoc)
			r.Get("/types/{type}/docs/{doc_id}/html", h.getDocHTML)
			r.Get("/types/{type}/docs/{doc_id}/layout", h.getDocLayout)
		})
		if h.searcher != nil {
			r.Get("/search", h.searchDocs)
		}
		for _, extra := range extras {
			extra(r)
		}
	})
}

// resolveRepo loads the URL's repo and enforces the allowed-repo set, writing a
// 404 (for missing, hidden, and unauthorized repos alike, to hide existence) and
// returning ok=false when the caller should stop. A hidden repo is checked here
// as well as left out of the allowed set, because that set is cached.
func (h *Handler) resolveRepo(w http.ResponseWriter, r *http.Request) (store.Repo, bool) {
	owner := chi.URLParam(r, "owner")
	name := chi.URLParam(r, "name")

	repo, err := h.store.GetRepo(r.Context(), owner, name)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "repo not found")
		return store.Repo{}, false
	}
	if err != nil {
		serverError(w, "get repo", err)
		return store.Repo{}, false
	}
	if repo.HiddenAt.Valid || !authorize.FromContext(r.Context()).Contains(repo.ID) {
		writeError(w, http.StatusNotFound, "repo not found")
		return store.Repo{}, false
	}
	return repo, true
}

// writeJSON serializes v as a 200 JSON response. Non-200 outcomes go through
// writeError.
func writeJSON(w http.ResponseWriter, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		// Every /api/v1 response funnels through here, so a DTO that will not
		// marshal must not become an opaque 500 with no trace (INV-0007 F7.4).
		serverError(w, "encode response", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, werr := w.Write(body); werr != nil {
		slog.Debug("response write failed", "err", werr)
	}
}

// writeError writes a JSON error envelope with the given status.
func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": msg}); err != nil {
		slog.Debug("error response write failed", "status", status, "err", err)
	}
}

// serverError logs the underlying error and returns an opaque 500.
func serverError(w http.ResponseWriter, op string, err error) {
	slog.Error("httpapi server error", "op", op, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
