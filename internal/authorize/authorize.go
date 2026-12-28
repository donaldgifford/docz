// Package authorize is the authorization seam for docz-api's read endpoints.
//
// A Middleware resolves the set of repos the current request may read (via an
// Authorizer) and injects it into the request context; handlers read it back
// with FromContext and use it for existence-hiding (404 for repos not in the
// set). Phase 2 ships AllReposAuthorizer, which grants every onboarded repo;
// Phase 5 swaps in a per-user implementation behind the same Authorizer
// interface without touching handlers.
package authorize

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
)

// AllowedRepos is the set of repo IDs the current request may read. A nil or
// empty value means no repos are visible.
type AllowedRepos []int64

// Contains reports whether the repo id is in the allowed set.
func (a AllowedRepos) Contains(id int64) bool {
	return slices.Contains(a, id)
}

// ctxKey is the unexported context key type for the allowed-repo set.
type ctxKey struct{}

// Without returns the set less ids. The result is never nil, because a search
// reads a nil set as "no restriction".
func (a AllowedRepos) Without(ids []int64) AllowedRepos {
	out := make(AllowedRepos, 0, len(a))
	for _, id := range a {
		if !slices.Contains(ids, id) {
			out = append(out, id)
		}
	}
	return out
}

// ContextWithAllowed returns ctx carrying repos as the allowed set, as
// Middleware would have injected it: the entry for a caller that is not an
// HTTP request, such as a test driving the MCP server over an in-memory
// transport.
func ContextWithAllowed(ctx context.Context, repos AllowedRepos) context.Context {
	return context.WithValue(ctx, ctxKey{}, repos)
}

// FromContext returns the AllowedRepos injected by Middleware, or nil if the
// request did not pass through it.
func FromContext(ctx context.Context) AllowedRepos {
	v, ok := ctx.Value(ctxKey{}).(AllowedRepos)
	if !ok {
		return nil
	}
	return v
}

// Authorizer resolves the allowed-repo set for one request.
type Authorizer interface {
	Allowed(ctx context.Context, r *http.Request) (AllowedRepos, error)
}

// Middleware resolves the allowed-repo set with a and injects it into the
// request context. An authorizer error yields 500; the injected set may be
// empty, which handlers treat as "no access".
func Middleware(a Authorizer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, err := a.Allowed(r.Context(), r)
			if err != nil {
				// The production authorizer reads the repo list from Postgres, so
				// this is where a database outage on the hot /api/v1 path lands.
				// Without this line the wrapped error chain died here and the
				// outage showed only as unexplained 500s (INV-0007 F7.1).
				slog.ErrorContext(r.Context(), "authorization failed",
					"err", err, "path", r.URL.Path)
				http.Error(w, `{"error":"authorization failed"}`, http.StatusInternalServerError)
				return
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, allowed)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
