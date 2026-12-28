// Package ingest runs the synchronous fetch → parse → map → upsert pipeline
// that turns a repo's docz content at HEAD into rows in the store.
//
// It defines the RepoFetcher boundary (implemented by internal/githubapp) so
// the pipeline is unit-testable with an in-memory fake, and owns the parse and
// row-mapping steps built on the pinned docz parsing library.
package ingest

import (
	"context"

	"github.com/donaldgifford/docz/v2/internal/queue"
)

// The states a RepoFetcher reports as errors although nothing went wrong.
// FetchHead wraps them; the queue's worker finishes the job quietly on either. They are
// the queue's own values, since this package imports that one.
var (
	// ErrNoManifest: the default branch has no root .docz.yaml.
	ErrNoManifest = queue.ErrNoManifest
	// ErrEmptyRepository: the repository has no commit yet.
	ErrEmptyRepository = queue.ErrEmptyRepository
	// ErrTreeTooLarge: GitHub cut the file listing short.
	ErrTreeTooLarge = queue.ErrTreeTooLarge
)

// RepoFetcher retrieves a snapshot of one repo's docz content at HEAD. The
// concrete implementation lives in internal/githubapp; tests use an in-memory
// fake. The snapshot carries raw bytes so ingest never touches the network
// again after FetchFiles returns.
type RepoFetcher interface {
	// FetchHead returns the config and the file listing at HEAD, or an error
	// wrapping ErrNoManifest or ErrEmptyRepository when there is no docz content.
	// With ErrNoManifest it may still return the head, which says whether the
	// repository is private.
	FetchHead(ctx context.Context, owner, name string) (*RepoHead, error)
	// FetchFiles reads the files head's config asks for. It is separate so that
	// a config docz-api refuses costs no file reads.
	FetchFiles(ctx context.Context, head *RepoHead) (*RepoSnapshot, error)
}

// RepoHead is one repo at a single HEAD sha before any document is read: its
// config, and the files there are.
type RepoHead struct {
	Owner, Name string
	// HeadSHA is the resolved HEAD commit sha of the default branch.
	HeadSHA string
	// DefaultBranch is the repo's default branch name (e.g. "main").
	DefaultBranch string
	// Private is GitHub's visibility, which decides whether an access: block is
	// required.
	Private bool
	// ConfigYAML is the raw bytes of .docz.yaml, and ConfigSHA its blob sha.
	ConfigYAML []byte
	ConfigSHA  string
	// Files is every file in the repository.
	Files []FileRef
}

// FileRef names one file at HEAD.
type FileRef struct {
	Path string
	SHA  string // the git blob sha
	Size int
}

// RepoSnapshot is the raw, fetched state of one repo at a single HEAD sha. All
// content is plain bytes; no docz-library types cross this boundary.
type RepoSnapshot struct {
	// HeadSHA is the resolved HEAD commit sha of the default branch.
	HeadSHA string
	// DefaultBranch is the repo's default branch name (e.g. "main").
	DefaultBranch string
	// ConfigYAML is the raw bytes of .docz.yaml fetched from HEAD.
	ConfigYAML []byte
	// ChangelogMD is the raw bytes of a root CHANGELOG.md, or nil if absent.
	ChangelogMD []byte
	// ChangelogSHA is the git blob sha of CHANGELOG.md, or "" if absent.
	ChangelogSHA string
	// IndexMD is the raw bytes of docs_dir/index.md — the repo home document
	// docz's wiki renders as its landing page (DESIGN-0003) — or nil if absent.
	IndexMD []byte
	// IndexSHA is the git blob sha of docs_dir/index.md, or "" if absent.
	IndexSHA string
	// Blobs is every matched doc file fetched under docs_dir/<type.dir>/.
	Blobs []BlobEntry
}

// BlobEntry is one fetched file blob from the Git Trees API.
type BlobEntry struct {
	// Path is the repo-relative path (e.g. "docs/frameworks/0001-intro.md").
	Path string
	// GitSHA is the blob sha, stored for stable reference.
	GitSHA string
	// Content is the decoded (base64-decoded) file bytes.
	Content []byte
}
