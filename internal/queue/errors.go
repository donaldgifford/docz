package queue

import "errors"

// The two outcomes of an ingest that are a state of the repository and not a
// fault (INV-0041). An Ingestor wraps one of them so the worker can finish the
// job quietly instead of retrying and reporting it as a failure. They are
// declared here because internal/ingest imports this package; ingest re-exports
// them beside RepoFetcher, whose implementations return them.
var (
	// ErrNoManifest means the default branch has no root .docz.yaml. The push
	// that adds one enqueues the repository again.
	ErrNoManifest = errors.New("no .docz.yaml at HEAD")
	// ErrEmptyRepository means the repository has no commit yet. It is worth
	// retrying, because the first push usually follows within minutes.
	ErrEmptyRepository = errors.New("repository is empty")
)
