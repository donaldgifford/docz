package webhook

import (
	"testing"

	"github.com/google/go-github/v88/github"
)

func TestLogReleaseDoesNotPanic(_ *testing.T) {
	// Release handling is log-only (versions feature deferred); this just proves
	// the wired subscription runs without touching the store or index.
	logRelease(&github.ReleaseEvent{
		Action:  github.Ptr("published"),
		Release: &github.RepositoryRelease{TagName: github.Ptr("v1.2.3")},
		Repo:    &github.Repository{FullName: github.Ptr("acme/widgets")},
	})
}
