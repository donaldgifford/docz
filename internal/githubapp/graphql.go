package githubapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v88/github"
)

// RateLimitedError means GitHub refused a request because a rate limit is spent.
// GraphQL and REST each have their own.
type RateLimitedError struct {
	// Reset is when to try again; zero when GitHub did not say.
	Reset time.Time
	err   error
}

func (e *RateLimitedError) Error() string {
	if e.Reset.IsZero() {
		return fmt.Sprintf("github rate limit reached: %v", e.err)
	}
	return fmt.Sprintf("github rate limit reached until %s: %v", e.Reset.UTC().Format(time.RFC3339), e.err)
}

func (e *RateLimitedError) Unwrap() error { return e.err }

// graphqlRequest is the body of a GraphQL POST.
type graphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

// graphqlResponse is a GraphQL answer. Data and Errors can both be present: the
// fields that failed are null in the first and named in the second.
type graphqlResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphqlError  `json:"errors"`
}

// graphqlError is one entry of an answer's errors. Path names the field it is
// about, by response key; an entry without one is about the whole request.
type graphqlError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Path    []any  `json:"path"`
}

func (e *graphqlError) Error() string {
	if e.Type == "" {
		return "graphql: " + e.Message
	}
	return "graphql: " + e.Type + ": " + e.Message
}

// key returns the response key at depth in the error's path, or "" when the
// path is shorter than that.
func (e *graphqlError) key(depth int) string {
	if depth >= len(e.Path) {
		return ""
	}
	s, ok := e.Path[depth].(string)
	if !ok {
		return ""
	}
	return s
}

// graphqlURL is the GraphQL endpoint beside a REST base URL: /graphql on
// github.com, and /api/graphql on GitHub Enterprise Server, whose REST base
// ends in /api/v3.
func graphqlURL(restBase string) string {
	base := strings.TrimSuffix(restBase, "/")
	if root, ok := strings.CutSuffix(base, "/api/v3"); ok {
		return root + "/api/graphql"
	}
	return base + "/graphql"
}

// graphql sends one query and decodes its data into dst. Values belong in vars,
// never in the query text. The errors GitHub tied to one field are returned as
// a list, for the caller to match to what it asked for; anything that spoils
// the whole answer is the error. A spent rate limit is a *RateLimitedError.
func (c *Client) graphql(ctx context.Context, query string, vars map[string]any, dst any) ([]graphqlError, error) {
	req, err := c.gh.NewRequest(ctx, http.MethodPost, graphqlURL(c.gh.BaseURL()),
		graphqlRequest{Query: query, Variables: vars})
	if err != nil {
		return nil, fmt.Errorf("build graphql request: %w", err)
	}

	var answer graphqlResponse
	resp, err := c.gh.Do(req, &answer)
	if err != nil {
		return nil, fmt.Errorf("send graphql request: %w", markRateLimited(err))
	}

	for i := range answer.Errors {
		e := &answer.Errors[i]
		if e.Type == "RATE_LIMITED" {
			return nil, &RateLimitedError{Reset: resp.Rate.Reset.Time, err: e}
		}
		if len(e.Path) == 0 {
			return nil, e
		}
	}
	if len(answer.Data) == 0 {
		return nil, errors.New("graphql: answer has no data")
	}
	if err := json.Unmarshal(answer.Data, dst); err != nil {
		return nil, fmt.Errorf("decode graphql data: %w", err)
	}
	return answer.Errors, nil
}

// markRateLimited turns go-github's two rate-limit errors, and a bare 429, into
// a *RateLimitedError. The 429 can also be the answer to a request for the
// installation's token. Any other error is returned as it is.
func markRateLimited(err error) error {
	var primary *github.RateLimitError
	if errors.As(err, &primary) {
		return &RateLimitedError{Reset: primary.Rate.Reset.Time, err: err}
	}

	var secondary *github.AbuseRateLimitError
	if errors.As(err, &secondary) {
		limited := &RateLimitedError{err: err}
		if secondary.RetryAfter != nil {
			limited.Reset = time.Now().Add(*secondary.RetryAfter)
		}
		return limited
	}

	var apiErr *github.ErrorResponse
	if errors.As(err, &apiErr) && apiErr.Response != nil && apiErr.Response.StatusCode == http.StatusTooManyRequests {
		return &RateLimitedError{err: err}
	}

	var token *ghinstallation.HTTPError
	if errors.As(err, &token) && token.Response != nil && token.Response.StatusCode == http.StatusTooManyRequests {
		return &RateLimitedError{err: err}
	}
	return err
}
