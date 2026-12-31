package queue

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v88/github"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v3/internal/store"
)

func TestFailureOutcome(t *testing.T) {
	t.Parallel()

	const secret = "postgres://docz@db:5432"
	now := time.Date(2026, 12, 24, 18, 2, 11, 0, time.UTC)
	status := func(code int) error {
		return &github.ErrorResponse{
			Response: &http.Response{StatusCode: code, Request: &http.Request{Method: http.MethodGet, URL: &url.URL{Host: secret}}},
			Message:  secret,
		}
	}

	tests := []struct {
		name    string
		err     error
		want    store.IngestReason
		message string // a part of it
	}{
		{"unparseable", &ConfigError{Code: ConfigUnparseable, Message: "line 3"}, "config_unparseable", "line 3"},
		{"invalid", &ConfigError{Code: ConfigInvalid, Message: "no statuses"}, "config_invalid", "no statuses"},
		{"incomplete", &ConfigError{Code: ConfigIncomplete, Message: "types:"}, "config_incomplete", "types:"},
		{"no access", &ConfigError{Code: AccessMissing, Message: "access:"}, "access_missing", "access:"},
		{"too large", ErrTreeTooLarge, store.ReasonRepoTooLarge, "file listing"},
		{"401", status(401), store.ReasonGitHubDenied, "401"},
		{"403", status(403), store.ReasonGitHubDenied, "403"},
		{"404", status(404), store.ReasonGitHubDenied, "404"},
		{"token refused", &ghinstallation.HTTPError{Message: secret, Response: &http.Response{StatusCode: 404}}, store.ReasonGitHubDenied, "404"},
		{
			"token unanswered",
			&ghinstallation.HTTPError{Message: secret, RootCause: errors.New(secret)},
			store.ReasonGitHubUnavailable,
			"did not answer",
		},
		{"502", status(502), store.ReasonGitHubUnavailable, "502"},
		{"429", status(429), store.ReasonGitHubUnavailable, "rate limit"},
		{"rate limit", &github.RateLimitError{Response: &http.Response{StatusCode: 403}}, store.ReasonGitHubUnavailable, "rate limit"},
		{"secondary rate limit", &github.AbuseRateLimitError{Response: &http.Response{StatusCode: 403}}, store.ReasonGitHubUnavailable, "rate limit"},
		{"no answer", &url.Error{Op: "Get", URL: secret, Err: errors.New("connection reset")}, store.ReasonGitHubUnavailable, "did not answer"},
		{"anything else", errors.New("reconcile: " + secret), store.ReasonInternal, "2026-12-24 18:02:11 UTC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := fmt.Errorf("fetch acme/docs: %w", tt.err)
			for _, last := range []bool{false, true} {
				got := failureOutcome(err, last, now)

				want := store.IngestQueued
				if last {
					want = store.IngestFailed
				}
				var cfgErr *ConfigError
				if errors.As(err, &cfgErr) {
					want = store.IngestInvalidConfig
				}
				if got.State != want || got.Reason != tt.want {
					t.Errorf("failureOutcome(last=%v) = %s/%s, want %s/%s", last, got.State, got.Reason, want, tt.want)
				}
				if !strings.Contains(got.Message, tt.message) {
					t.Errorf("message = %q, want it to hold %q", got.Message, tt.message)
				}
				if strings.Contains(got.Message, secret) {
					t.Errorf("message = %q, which quotes the error", got.Message)
				}
			}
		})
	}
}

func TestFailureOutcomeOfAShutdown(t *testing.T) {
	t.Parallel()

	got := failureOutcome(&url.Error{Op: "Get", Err: context.Canceled}, true, time.Now())
	if got.State != store.IngestQueued || got.Reason != "" || got.Message != "" {
		t.Errorf("failureOutcome(canceled) = %+v, want queued with no reason", got)
	}
}

func TestHandleIngestRecordsOutcome(t *testing.T) {
	facts := &store.ConfigFacts{SHA: "abc", Private: true, Warnings: []string{"typo?"}}
	cfgErr := &ConfigError{Code: AccessMissing, Message: "private"}

	tests := []struct {
		name       string
		result     IngestResult
		err        error
		registered bool
		want       []store.IngestState
		reason     store.IngestReason
		forgotten  bool
	}{
		{"success", IngestResult{Config: facts}, nil, true, []store.IngestState{"running", "ingested"}, "", false},
		{"refused config", IngestResult{Config: facts}, cfgErr, false, []store.IngestState{"running", "invalid_config"}, "access_missing", false},
		{"fault", IngestResult{}, errors.New("boom"), true, []store.IngestState{"running", "queued"}, store.ReasonInternal, false},
		{"no manifest", IngestResult{}, ErrNoManifest, false, []store.IngestState{"running"}, "", true},
		{"lost its manifest", IngestResult{}, ErrNoManifest, true, []store.IngestState{"running", "failed"}, store.ReasonConfigMissing, false},
		{"empty", IngestResult{}, ErrEmptyRepository, false, []store.IngestState{"running"}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &fakeOutcomes{getErr: pgx.ErrNoRows}
			if tt.registered {
				out.getErr = nil
			}
			w := (&Worker{ingestor: &fakeIngestor{result: tt.result, err: tt.err}}).WithOutcomes(out)
			job := &IngestJob{InstallationID: 7, Owner: "acme", Name: "docs", Reason: "push"}

			_ = w.handleIngest(t.Context(), makeTask(t, job))

			states := make([]store.IngestState, 0, len(out.recorded))
			for i := range out.recorded {
				o := &out.recorded[i]
				states = append(states, o.State)
				if o.InstallationID != 7 || o.Owner != "acme" || o.Name != "docs" {
					t.Errorf("outcome = %+v, want it for acme/docs of 7", o)
				}
			}
			if fmt.Sprint(states) != fmt.Sprint(tt.want) {
				t.Fatalf("states = %v, want %v", states, tt.want)
			}
			last := out.recorded[len(out.recorded)-1]
			if last.Reason != tt.reason || last.Config != tt.result.Config {
				t.Errorf("last outcome = %+v, want reason %q and the config's facts", last, tt.reason)
			}
			if (len(out.forgotten) == 1) != tt.forgotten {
				t.Errorf("forgotten = %v, want %v", out.forgotten, tt.forgotten)
			}
		})
	}
}

// An ingest whose config names no reader asks the store to hide a repository
// that was made private, unless the setting says to keep it. No other end does.
func TestHandleIngestAsksToHidePrivatized(t *testing.T) {
	facts := &store.ConfigFacts{Private: true}

	tests := []struct {
		name string
		err  error
		keep bool
		want bool
	}{
		{"refused config", &ConfigError{Code: AccessMissing}, false, true},
		{"unparseable config", &ConfigError{Code: ConfigUnparseable}, false, true},
		{"lost its manifest", ErrNoManifest, false, true},
		{"refused config, keep", &ConfigError{Code: AccessMissing}, true, false},
		{"lost its manifest, keep", ErrNoManifest, true, false},
		{"success", nil, false, false},
		{"fault", errors.New("boom"), false, false},
		{"empty", ErrEmptyRepository, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &fakeOutcomes{}
			w := (&Worker{ingestor: &fakeIngestor{result: IngestResult{Config: facts}, err: tt.err}}).WithOutcomes(out)
			if tt.keep {
				w.KeepPrivatized()
			}

			_ = w.handleIngest(t.Context(), makeTask(t, &IngestJob{Owner: "acme", Name: "docs"}))

			last := out.recorded[len(out.recorded)-1]
			if got := last.IfPrivatized != ""; got != tt.want {
				t.Errorf("asks to hide = %v, want %v (%+v)", got, tt.want, last)
			}
		})
	}
}

// Not being able to write the report changes nothing about the ingest.
func TestHandleIngestOutcomeWriteFailure(t *testing.T) {
	rec := captureLogs(t)
	job := makeTask(t, &IngestJob{Owner: "acme", Name: "docs"})
	out := &fakeOutcomes{recordErr: errors.New("db down")}

	w := (&Worker{ingestor: &fakeIngestor{}}).WithOutcomes(out)
	if err := w.handleIngest(t.Context(), job); err != nil {
		t.Errorf("handleIngest = %v, want the ingest's own nil", err)
	}
	boom := errors.New("boom")
	w = (&Worker{ingestor: &fakeIngestor{err: boom}}).WithOutcomes(out)
	if err := w.handleIngest(t.Context(), job); !errors.Is(err, boom) || strings.Contains(err.Error(), "db down") {
		t.Errorf("handleIngest = %v, want the ingest's own error", err)
	}

	warned := 0
	for i := range rec.records {
		if strings.Contains(rec.records[i].msg, "could not record") {
			warned++
		}
	}
	if warned != 4 {
		t.Errorf("logged %d failed writes, want 4", warned)
	}
}

// A refused config is not retried, except when its outcome could not be written:
// that write may have had to hide the repository.
func TestHandleIngestRetriesUnrecordedRefusal(t *testing.T) {
	refused := &fakeIngestor{err: &ConfigError{Code: AccessMissing}}
	job := makeTask(t, &IngestJob{Owner: "acme", Name: "docs"})

	for _, fail := range []error{nil, errors.New("db down")} {
		w := (&Worker{ingestor: refused}).WithOutcomes(&fakeOutcomes{recordErr: fail})
		err := w.handleIngest(t.Context(), job)
		if skipped := errors.Is(err, asynq.SkipRetry); skipped != (fail == nil) {
			t.Errorf("write error %v: retry skipped = %v (%v)", fail, skipped, err)
		}
	}
}

// A shutdown cancels the job's context, and the outcome is written all the same.
func TestRecordOutlivesTheJobsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	out := &fakeOutcomes{}
	w := (&Worker{}).WithOutcomes(out)

	w.record(ctx, &IngestJob{Owner: "acme", Name: "docs"}, &store.IngestOutcome{State: store.IngestQueued})

	if len(out.recorded) != 1 {
		t.Errorf("recorded = %v, want one outcome", out.recorded)
	}
}
