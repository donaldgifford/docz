// Package adminapi serves /api/v1/admin/repos: which repositories have a docz
// config and where each one's ingest stands, and the actions an admin may take
// (DESIGN-0031). It reports on every repository docz-api tracks, whatever the
// caller may read, and opens no document.
package adminapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/authorize"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/session"
	"github.com/donaldgifford/docz/v2/internal/store"
)

// afterTimeout bounds the work that finishes an accepted change, which the
// caller hanging up does not cancel.
const afterTimeout = 30 * time.Second

// Store is what the handlers read and write. *store.Store satisfies it.
type Store interface {
	ListTrackedRepos(ctx context.Context) ([]store.ListTrackedReposRow, error)
	GetTrackedRepo(ctx context.Context, owner, name string) (store.ListTrackedReposRow, error)
	QueueIngest(ctx context.Context, owner, name string) (*store.QueuedIngest, error)
	UnqueueIngest(ctx context.Context, q *store.QueuedIngest) error
	RemoveRepo(ctx context.Context, owner, name string) (int64, error)
	LatestCheck(ctx context.Context) (store.RepoCheck, error)
	StartCheck(ctx context.Context, requestedBy string) (store.RepoCheck, bool, error)
	FinishCheck(ctx context.Context, id int64, status store.CheckStatus, message string, c store.CheckCounts) error
}

// Queue starts the work. *queue.Client satisfies it.
type Queue interface {
	queue.Enqueuer
	EnqueueCheck(ctx context.Context) error
}

// Index is the search index a removed repository's documents are deleted from.
// *search.Client satisfies it.
type Index interface {
	DeleteRepoDocuments(ctx context.Context, repoID int64) error
}

var (
	_ Store = (*store.Store)(nil)
	_ Queue = (*queue.Client)(nil)
)

// Handler serves the admin endpoints.
type Handler struct {
	store     Store
	queue     Queue
	index     Index
	ownIssuer string
}

// New builds a Handler. ownIssuer is docz-api's own OAUTH_ISSUER, whose tokens
// are never an admin's.
func New(st Store, q Queue, idx Index, ownIssuer string) *Handler {
	return &Handler{store: st, queue: q, index: idx, ownIssuer: strings.TrimSuffix(ownIssuer, "/")}
}

// Mount registers the routes on r, which the caller has placed inside the
// authenticated /api/v1 group.
func (h *Handler) Mount(r chi.Router) {
	// These are the requests that start work or delete content from a cookie
	// session, so a browser may only make them from this origin.
	sameOrigin := http.NewCrossOriginProtection()
	sameOrigin.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusForbidden, "cross-origin request refused")
	}))

	r.Route("/admin/repos", func(r chi.Router) {
		r.Use(h.requireAdmin, sameOrigin.Handler)
		r.Get("/", h.listRepos)
		r.Post("/check", h.startCheck)
		r.Post("/ingest", h.ingestAll)
		r.Post("/{owner}/{name}/ingest", h.ingestRepo)
		r.Delete("/{owner}/{name}", h.removeRepo)
	})
}

// requireAdmin lets a principal holding authorize.ScopeAdmin through. A token
// docz-api issued is refused whatever it claims: it was approved for an MCP
// client, not for a person (DESIGN-0031 §7).
func (h *Handler) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := session.FromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		own := sess.Via == session.ViaToken && strings.TrimSuffix(sess.Issuer, "/") == h.ownIssuer
		if own || !slices.Contains(sess.Scopes, authorize.ScopeAdmin) {
			writeError(w, http.StatusForbidden, "this needs the "+authorize.ScopeAdmin+" scope")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) listRepos(w http.ResponseWriter, r *http.Request) {
	out := listDTO{}
	switch check, err := h.store.LatestCheck(r.Context()); {
	case err == nil:
		dto := toCheckDTO(&check)
		out.Check = &dto
	case !errors.Is(err, pgx.ErrNoRows):
		serverError(w, r, "get latest check", err)
		return
	}
	rows, err := h.store.ListTrackedRepos(r.Context())
	if err != nil {
		serverError(w, r, "list tracked repos", err)
		return
	}
	out.Repos = make([]repoDTO, 0, len(rows))
	for i := range rows {
		out.Repos = append(out.Repos, toRepoDTO(&rows[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

// startCheck starts a check, or answers with the one in progress.
func (h *Handler) startCheck(w http.ResponseWriter, r *http.Request) {
	check, started, err := h.store.StartCheck(r.Context(), callerName(r))
	if err != nil {
		serverError(w, r, "start check", err)
		return
	}
	if started {
		if err := h.queue.EnqueueCheck(r.Context()); err != nil {
			// Without its job the check would read as running until it is taken
			// for interrupted.
			ctx, cancel := after(r.Context())
			defer cancel()
			ferr := h.store.FinishCheck(ctx, check.ID, store.CheckFailed, "could not be started", store.CheckCounts{})
			serverError(w, r, "enqueue check", errors.Join(err, ferr))
			return
		}
	}
	audit(r, "check", "", "check_id", check.ID, "started", started)
	writeJSON(w, http.StatusAccepted, toCheckDTO(&check))
}

func (h *Handler) ingestRepo(w http.ResponseWriter, r *http.Request) {
	owner, name := chi.URLParam(r, "owner"), chi.URLParam(r, "name")
	if err := h.ingest(r, owner, name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "repo not found")
			return
		}
		serverError(w, r, "ingest repo", err)
		return
	}
	audit(r, "ingest", owner+"/"+name)
	repo, err := h.store.GetTrackedRepo(r.Context(), owner, name)
	if err != nil {
		serverError(w, r, "get tracked repo", err)
		return
	}
	writeJSON(w, http.StatusAccepted, toRepoDTO(&repo))
}

// ingestAll ingests the repositories that only need someone to ask: an invalid
// config or a failure needs a look first.
func (h *Handler) ingestAll(w http.ResponseWriter, r *http.Request) {
	rows, err := h.store.ListTrackedRepos(r.Context())
	if err != nil {
		serverError(w, r, "list tracked repos", err)
		return
	}
	queued := 0
	for i := range rows {
		if store.IngestState(rows[i].State) != store.IngestNotIngested {
			continue
		}
		owner, name := rows[i].Owner, rows[i].Name
		err := h.ingest(r, owner, name)
		if errors.Is(err, store.ErrNotFound) {
			continue // dropped since the list was read
		}
		if err != nil {
			serverError(w, r, fmt.Sprintf("ingest all, after %d", queued), err)
			return
		}
		audit(r, "ingest", owner+"/"+name)
		queued++
	}
	writeJSON(w, http.StatusAccepted, map[string]int{"queued": queued})
}

// ingest marks a repository as queued and enqueues the same job a push does.
func (h *Handler) ingest(r *http.Request, owner, name string) error {
	q, err := h.store.QueueIngest(r.Context(), owner, name)
	if err != nil {
		return err
	}
	job := &queue.IngestJob{InstallationID: q.InstallationID, Owner: owner, Name: name, Reason: "manual"}
	if err := h.queue.EnqueueIngest(r.Context(), job); err != nil {
		ctx, cancel := after(r.Context())
		defer cancel()
		return errors.Join(err, h.store.UnqueueIngest(ctx, q))
	}
	return nil
}

func (h *Handler) removeRepo(w http.ResponseWriter, r *http.Request) {
	owner, name := chi.URLParam(r, "owner"), chi.URLParam(r, "name")
	repoID, err := h.store.RemoveRepo(r.Context(), owner, name)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "repo not found")
		return
	case errors.Is(err, store.ErrStillVisible):
		writeError(w, http.StatusConflict, "only a repository the GitHub App can no longer see can be removed")
		return
	case err != nil:
		serverError(w, r, "remove repo", err)
		return
	}
	audit(r, "remove", owner+"/"+name, "repo_id", repoID)
	if repoID != 0 {
		ctx, cancel := after(r.Context())
		defer cancel()
		if err := h.index.DeleteRepoDocuments(ctx, repoID); err != nil {
			// The repository is gone, and no caller's allowed set holds its id
			// any more, so what is left in the index is unreachable.
			slog.ErrorContext(ctx, "removed repository left in the search index",
				"repo", owner+"/"+name, "repo_id", repoID, "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func after(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), afterTimeout)
}

// callerName is how the page names whoever asked for a check.
func callerName(r *http.Request) string {
	sess, _ := session.FromContext(r.Context())
	who := sess.Identity
	for _, name := range []string{who.Login, who.Name, who.Email, who.Subject} {
		if name != "" {
			return name
		}
	}
	return ""
}

// audit logs one accepted change.
func audit(r *http.Request, action, repo string, attrs ...any) {
	sess, _ := session.FromContext(r.Context())
	args := []any{"action", action, "principal", sess.PrincipalKey(), "via", sess.Via.String()}
	if repo != "" {
		args = append(args, "repo", repo)
	}
	slog.InfoContext(r.Context(), "admin action", append(args, attrs...)...)
}
