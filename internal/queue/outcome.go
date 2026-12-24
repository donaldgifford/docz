package queue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v88/github"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/store"
)

const (
	// maxOutcomeMessage bounds a recorded message. One from a config can quote
	// the file it came from.
	maxOutcomeMessage = 2 << 10
	// recordTimeout bounds one write of an outcome, so a slow database cannot
	// hold a worker slot for the sake of a report.
	recordTimeout = 5 * time.Second
)

// OutcomeRecorder keeps where each repository's ingest stands, for the ingest
// page (DESIGN-0031 §4). *store.Store satisfies it.
type OutcomeRecorder interface {
	// GetRepo tells whether a repository is registered.
	GetRepo(ctx context.Context, owner, name string) (store.Repo, error)
	RecordIngest(ctx context.Context, o *store.IngestOutcome) error
	ForgetIngest(ctx context.Context, owner, name string) error
}

var _ OutcomeRecorder = (*store.Store)(nil)

// record writes job's outcome. It never fails the ingest: the row is a report,
// so an error is logged and dropped. The write outlives the job's own context,
// which a shutdown cancels.
func (w *Worker) record(ctx context.Context, job *IngestJob, o *store.IngestOutcome) {
	if w.outcomes == nil {
		return
	}
	o.InstallationID, o.Owner, o.Name = job.InstallationID, job.Owner, job.Name

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if err := w.outcomes.RecordIngest(ctx, o); err != nil {
		slog.WarnContext(ctx, "could not record the ingest's outcome",
			"repo", job.repoLabel(), "state", o.State, "err", err)
	}
}

// recordNoConfig records that job's repository has no docz config. Only a
// registered one is worth a row, because it is still served.
func (w *Worker) recordNoConfig(ctx context.Context, job *IngestJob, registered bool) {
	if registered {
		w.record(ctx, job, &store.IngestOutcome{
			State:  store.IngestFailed,
			Reason: store.ReasonConfigMissing,
			Message: "This repository no longer has a .docz.yaml on its default branch. " +
				"docz still serves its last ingest.",
		})
		return
	}
	if w.outcomes == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if err := w.outcomes.ForgetIngest(ctx, job.Owner, job.Name); err != nil {
		slog.WarnContext(ctx, "could not drop the ingest's row", "repo", job.repoLabel(), "err", err)
	}
}

// registered reports whether job's repository has a row. A failed lookup is
// reported and treated as "no": it picks a log level, and ForgetIngest checks
// again for itself.
func (w *Worker) registered(ctx context.Context, job *IngestJob) bool {
	if w.outcomes == nil {
		return false
	}
	_, err := w.outcomes.GetRepo(ctx, job.Owner, job.Name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		slog.WarnContext(ctx, "could not look up the repository", "repo", job.repoLabel(), "err", err)
	}
	return err == nil
}

// failureOutcome describes a failed attempt for the ingest page. An attempt that
// will be retried reads as queued, with the reason it failed; the last one reads
// as failed. A config error is final whichever attempt it is.
//
// Only a config error's text is shown as it is, since it is about the
// repository's own file. Any other error can hold a query or an address, so the
// page gets a sentence of its own and the logs keep the error.
func failureOutcome(err error, last bool, now time.Time) *store.IngestOutcome {
	var cfgErr *ConfigError
	if errors.As(err, &cfgErr) {
		return &store.IngestOutcome{
			State:   store.IngestInvalidConfig,
			Reason:  store.IngestReason(cfgErr.Code),
			Message: clip(cfgErr.Message, maxOutcomeMessage),
		}
	}

	o := &store.IngestOutcome{State: store.IngestQueued}
	if errors.Is(err, context.Canceled) {
		// The process is stopping, and asynq gives the job to another worker.
		return o
	}
	if last {
		o.State = store.IngestFailed
	}
	o.Reason, o.Message = failureReason(err, now)
	return o
}

func failureReason(err error, now time.Time) (store.IngestReason, string) {
	if errors.Is(err, ErrTreeTooLarge) {
		return store.ReasonRepoTooLarge,
			"GitHub cut this repository's file listing short, so docz stopped before it could miss a document."
	}

	status, ok := githubStatus(err)
	switch {
	case !ok:
		return store.ReasonInternal,
			"docz-api could not finish this ingest. Look in its logs around " +
				now.UTC().Format("2006-01-02 15:04:05") + " UTC."
	case status == http.StatusUnauthorized, status == http.StatusForbidden, status == http.StatusNotFound:
		return store.ReasonGitHubDenied, fmt.Sprintf(
			"GitHub refused the request (%d). The GitHub App may have lost access to this repository.", status)
	case status == http.StatusTooManyRequests:
		return store.ReasonGitHubUnavailable, "GitHub's rate limit was reached. Try again later."
	case status == 0:
		return store.ReasonGitHubUnavailable, "GitHub did not answer."
	default:
		return store.ReasonGitHubUnavailable, fmt.Sprintf("GitHub answered with an error (%d).", status)
	}
}

// githubStatus reports whether err came from a request to GitHub, and the HTTP
// status it got: 0 when there was no answer, and 429 for every form of rate
// limit, because GitHub also uses 403 for one.
func githubStatus(err error) (status int, ok bool) {
	var (
		rate     *github.RateLimitError
		abuse    *github.AbuseRateLimitError
		response *github.ErrorResponse
		token    *ghinstallation.HTTPError
		request  *url.Error
	)
	switch {
	case errors.As(err, &rate), errors.As(err, &abuse):
		return http.StatusTooManyRequests, true
	case errors.As(err, &response) && response.Response != nil:
		return response.Response.StatusCode, true
	case errors.As(err, &token):
		if token.Response == nil {
			return 0, true
		}
		return token.Response.StatusCode, true
	case errors.As(err, &request):
		return 0, true
	default:
		return 0, false
	}
}

// clip shortens s to at most limit bytes without splitting a character.
func clip(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	const ellipsis = "…"
	cut := limit - len(ellipsis)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + ellipsis
}
