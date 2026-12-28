package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/store"
)

// fakeIngestor records Run calls and returns a fixed result/error.
type fakeIngestor struct {
	calls  []ingestCall
	result IngestResult
	err    error
}

type ingestCall struct {
	installationID int64
	owner, name    string
}

func (f *fakeIngestor) Run(
	_ context.Context, installationID int64, owner, name string,
) (IngestResult, error) {
	f.calls = append(f.calls, ingestCall{installationID: installationID, owner: owner, name: name})
	return f.result, f.err
}

// makeTask builds an asynq task carrying job's JSON payload.
func makeTask(t *testing.T, job *IngestJob) *asynq.Task {
	t.Helper()
	payload, err := json.Marshal(job)
	if err != nil {
		t.Fatalf("marshal job: %v", err)
	}
	return asynq.NewTask(TaskTypeIngest, payload)
}

func TestHandleIngestSuccess(t *testing.T) {
	ing := &fakeIngestor{result: IngestResult{ReconcileResult: store.ReconcileResult{DocsUpserted: 3}}}
	w := &Worker{ingestor: ing}

	job := &IngestJob{InstallationID: 42, Owner: "acme", Name: "platform", Reason: "test"}
	if err := w.handleIngest(t.Context(), makeTask(t, job)); err != nil {
		t.Fatalf("handleIngest: %v", err)
	}
	if len(ing.calls) != 1 {
		t.Fatalf("Run called %d times, want 1", len(ing.calls))
	}
	got := ing.calls[0]
	if got.installationID != 42 || got.owner != "acme" || got.name != "platform" {
		t.Errorf("call = %+v, want 42/acme/platform", got)
	}
}

func TestHandleIngestMalformedPayloadSkipsRetry(t *testing.T) {
	w := &Worker{ingestor: &fakeIngestor{}}
	task := asynq.NewTask(TaskTypeIngest, []byte("not json"))

	err := w.handleIngest(t.Context(), task)
	if err == nil {
		t.Fatal("want an error for a malformed payload")
	}
	if !errors.Is(err, asynq.SkipRetry) {
		t.Errorf("want SkipRetry in the error chain, got: %v", err)
	}
}

func TestHandleIngestTransientErrorRetries(t *testing.T) {
	ing := &fakeIngestor{err: errors.New("postgres timeout")}
	w := &Worker{ingestor: ing}

	err := w.handleIngest(t.Context(), makeTask(t, &IngestJob{InstallationID: 1, Owner: "a", Name: "b"}))
	if err == nil {
		t.Fatal("want an error for a transient failure")
	}
	// A transient error must NOT carry SkipRetry so asynq retries it.
	if errors.Is(err, asynq.SkipRetry) {
		t.Errorf("transient error should not carry SkipRetry: %v", err)
	}
}

// fakeOutcomes records what the worker reports. getErr answers GetRepo: nil means
// registered. recordErr fails every write.
type fakeOutcomes struct {
	getErr, recordErr error
	recorded          []store.IngestOutcome
	forgotten         []string
}

func (f *fakeOutcomes) GetRepo(context.Context, string, string) (store.Repo, error) {
	return store.Repo{}, f.getErr
}

func (f *fakeOutcomes) RecordIngest(ctx context.Context, o *store.IngestOutcome) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	f.recorded = append(f.recorded, *o)
	return f.recordErr
}

func (f *fakeOutcomes) ForgetIngest(_ context.Context, owner, name string) error {
	f.forgotten = append(f.forgotten, owner+"/"+name)
	return f.recordErr
}

func TestFinishWithoutIngest(t *testing.T) {
	noManifest := fmt.Errorf("fetch acme/docs: %w", ErrNoManifest)
	empty := fmt.Errorf("fetch acme/docs: %w", ErrEmptyRepository)
	unknown := &fakeOutcomes{getErr: pgx.ErrNoRows}

	tests := []struct {
		name  string
		err   error
		last  bool
		repos OutcomeRecorder
		want  bool
		level slog.Level // of the one line, when want is true
	}{
		{"no manifest, first attempt", noManifest, false, unknown, true, slog.LevelInfo},
		{"no manifest, last attempt", noManifest, true, unknown, true, slog.LevelInfo},
		{"no manifest, registered", noManifest, false, &fakeOutcomes{}, true, slog.LevelWarn},
		{"no manifest, no lookup", noManifest, false, nil, true, slog.LevelInfo},
		{"empty, first attempt", empty, false, unknown, false, 0},
		{"empty, last attempt", empty, true, unknown, true, slog.LevelInfo},
		{"other error, last attempt", errors.New("boom"), true, unknown, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := captureLogs(t)
			w := &Worker{outcomes: tt.repos}
			job := &IngestJob{Owner: "acme", Name: "docs", Reason: "push"}

			if got := w.finishWithoutIngest(t.Context(), job, nil, tt.err, tt.last); got != tt.want {
				t.Fatalf("finishWithoutIngest(%v, last=%v) = %v, want %v", tt.err, tt.last, got, tt.want)
			}
			if !tt.want {
				if len(rec.records) != 0 {
					t.Errorf("records = %+v, want none", rec.records)
				}
				return
			}
			got := rec.only(t)
			if got.level != tt.level || got.attrs["repo"] != "acme/docs" {
				t.Errorf("record = %+v, want level %v for acme/docs", got, tt.level)
			}
		})
	}
}

func TestHandleIngestExpectedStates(t *testing.T) {
	job := &IngestJob{InstallationID: 1, Owner: "acme", Name: "docs", Reason: "repo_added"}

	w := &Worker{ingestor: &fakeIngestor{err: ErrNoManifest}}
	if err := w.handleIngest(t.Context(), makeTask(t, job)); err != nil {
		t.Errorf("handleIngest without a manifest = %v, want nil so asynq finishes the task", err)
	}

	w = &Worker{ingestor: &fakeIngestor{err: ErrEmptyRepository}}
	err := w.handleIngest(t.Context(), makeTask(t, job))
	if !errors.Is(err, ErrEmptyRepository) || errors.Is(err, asynq.SkipRetry) {
		t.Errorf("handleIngest of an empty repository = %v, want a retryable ErrEmptyRepository", err)
	}
}

func TestHandleIngestConfigErrorIsFinal(t *testing.T) {
	cfgErr := &ConfigError{Code: AccessMissing, Message: "private"}
	w := &Worker{ingestor: &fakeIngestor{err: fmt.Errorf("fetch: %w", cfgErr)}}
	job := &IngestJob{Owner: "acme", Name: "docs", Reason: "push"}

	err := w.handleIngest(t.Context(), makeTask(t, job))

	if !errors.Is(err, asynq.SkipRetry) || !errors.Is(err, cfgErr) {
		t.Errorf("handleIngest = %v, want SkipRetry and the config error", err)
	}

	rec := captureLogs(t)
	logIngestFailure(t.Context(), makeTask(t, job), err)
	if got := rec.only(t); got.attrs["code"] != "access_missing" {
		t.Errorf("code = %q, want access_missing", got.attrs["code"])
	}
}

func TestIsFailureIgnoresCancellation(t *testing.T) {
	if isFailure(context.Canceled) {
		t.Error("context.Canceled should not count as a failure")
	}
	if !isFailure(errors.New("real failure")) {
		t.Error("a real error should count as a failure")
	}
}
