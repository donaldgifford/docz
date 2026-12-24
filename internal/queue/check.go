package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// TaskTypeCheck is the asynq task type for a check for missed repositories
// (DESIGN-0031 §2). It is also the task's id, since one runs at a time.
const TaskTypeCheck = "check:repos"

// checkQueueName is the asynq queue holding the check, weighted below ingest.
const checkQueueName = "check"

// checkTimeout bounds one check.
const checkTimeout = 10 * time.Minute

var checkSpec = taskSpec{taskType: TaskTypeCheck, queue: checkQueueName, kind: "check"}

// Checker runs the check an admin asked for. *repocheck.Service satisfies it.
// Which check that is stands in the database, so the job does not name it.
type Checker interface {
	Run(ctx context.Context) error
}

// checkJob is the payload of the check task.
type checkJob struct {
	TraceParent string `json:"traceparent,omitempty"`
	TraceState  string `json:"tracestate,omitempty"`
}

func (*checkJob) repoLabel() string { return "all" }
func (*checkJob) jobReason() string { return "manual" }
func (*checkJob) spec() taskSpec    { return checkSpec }

// options asks for no retry: whoever pressed the button can press it again.
func (*checkJob) options(*Client) []asynq.Option {
	return []asynq.Option{asynq.MaxRetry(0), asynq.Timeout(checkTimeout)}
}

// EnqueueCheck schedules the check recorded in the database. A task left by an
// earlier check is cleared, and one still to run is joined, as for an ingest.
func (c *Client) EnqueueCheck(ctx context.Context) error {
	job := &checkJob{}
	job.TraceParent, job.TraceState = injectTrace(ctx)
	payload, err := marshalJob(job)
	if err != nil {
		return err
	}

	err = c.enqueue(ctx, job, payload, TaskTypeCheck)
	switch {
	case err == nil:
		slog.InfoContext(ctx, "repository check enqueued")
		return nil
	case isTaskIDConflict(err):
		return c.resolveTaskIDConflict(ctx, job, payload, TaskTypeCheck)
	default:
		return fmt.Errorf("enqueue check: %w", err)
	}
}

// WithChecker makes the worker run checks. Call it before Start.
func (w *Worker) WithChecker(c Checker) *Worker {
	w.checker = c
	return w
}

// handleCheck is the asynq handler for TaskTypeCheck. How the check went is in
// its row, its metric, and its log line, which are the checker's; an error here
// means it could not write them.
func (w *Worker) handleCheck(ctx context.Context, task *asynq.Task) error {
	var job checkJob
	if err := json.Unmarshal(task.Payload(), &job); err != nil {
		return fmt.Errorf("%w: unmarshal check job: %w", asynq.SkipRetry, err)
	}
	ctx = extractTrace(ctx, job.TraceParent, job.TraceState)
	ctx, span := tracer.Start(ctx, "queue.check", trace.WithSpanKind(trace.SpanKindConsumer))
	defer span.End()

	if err := w.checker.Run(ctx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repository check: %w", err)
	}
	return nil
}
