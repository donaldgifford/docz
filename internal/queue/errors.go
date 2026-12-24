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

// ErrTreeTooLarge means GitHub cut the repository's file listing short, so an
// ingest would drop documents. Unlike the two above it is a failure.
var ErrTreeTooLarge = errors.New("repository has too many files to list")

// ConfigCode says what is wrong with a repository's .docz.yaml. It is part of
// the admin API's contract (DESIGN-0031 §3).
type ConfigCode string

// The ways a .docz.yaml keeps its repository from being ingested.
const (
	ConfigUnparseable ConfigCode = "config_unparseable" // not valid YAML
	ConfigInvalid     ConfigCode = "config_invalid"     // a value docz does not accept
	ConfigIncomplete  ConfigCode = "config_incomplete"  // a required block is missing
	AccessMissing     ConfigCode = "access_missing"     // private, with no access: scope
)

// ConfigError is a fault in the repository's own .docz.yaml. The same file
// fails the same way every time, so the worker does not retry it; the push that
// fixes the file enqueues a new ingest.
type ConfigError struct {
	Code ConfigCode
	// Message is written for the person who can fix the file. It may quote it.
	Message string
	// Err is the underlying error, nil when a rule of docz-api's own failed.
	Err error
}

func (e *ConfigError) Error() string { return string(e.Code) + ": " + e.Message }

func (e *ConfigError) Unwrap() error { return e.Err }
