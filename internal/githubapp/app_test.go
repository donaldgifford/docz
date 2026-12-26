package githubapp

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/donaldgifford/docz/v2/internal/githubapp/githubtest"
)

func fakeApp(t *testing.T, gh *githubtest.Server) *App {
	t.Helper()
	app, err := NewApp(githubtest.AppID, gh.Key, gh.URL)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	return app
}

func fakeInstallation(t *testing.T, gh *githubtest.Server, id int64) *Client {
	t.Helper()
	c, err := NewClient(githubtest.AppID, gh.Key, gh.URL, id)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestListInstallationsFollowsPages(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	for id := range int64(150) {
		gh.Install(id+1, fmt.Sprintf("org-%d", id+1)).Suspended = id == 149
	}

	got, err := fakeApp(t, gh).ListInstallations(t.Context())
	if err != nil {
		t.Fatalf("ListInstallations: %v", err)
	}
	if len(got) != 150 || got[0].AccountLogin != "org-1" || got[0].AccountType != "Organization" {
		t.Errorf("listed %d, first %+v, want 150 from org-1", len(got), got[0])
	}
	if got[0].Suspended || !got[149].Suspended {
		t.Errorf("suspended = %v and %v, want only the last", got[0].Suspended, got[149].Suspended)
	}

	// A page that fails leaves no half list behind.
	gh.Fail(func(r *http.Request) int {
		if r.URL.Query().Get("page") == "2" {
			return http.StatusBadGateway
		}
		return 0
	})
	if got, err := fakeApp(t, gh).ListInstallations(t.Context()); err == nil || got != nil {
		t.Errorf("ListInstallations with a broken page = %d, %v, want an error and nothing", len(got), err)
	}
}

func TestListRepositories(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	inst := gh.Install(1, "acme")
	for i := range 230 {
		inst.Repos[fmt.Sprintf("r%03d", i)] = &githubtest.Repo{Private: i == 0, Archived: i == 1}
	}
	client := fakeInstallation(t, gh, 1)

	got, err := client.ListRepositories(t.Context())
	if err != nil {
		t.Fatalf("ListRepositories: %v", err)
	}
	if len(got) != 230 {
		t.Errorf("listed %d, want 230", len(got))
	}
	want := []Repository{{"acme", "r000", true, false}, {"acme", "r001", false, true}, {"acme", "r002", false, false}}
	if !slices.Equal(got[:3], want) {
		t.Errorf("first three = %+v, want %+v", got[:3], want)
	}

	gh.Update(func() { inst.ShortBy = 1 })
	if got, err := client.ListRepositories(t.Context()); !errors.Is(err, ErrIncompleteListing) || got != nil {
		t.Errorf("a short listing = %d, %v, want ErrIncompleteListing and nothing", len(got), err)
	}
}

func TestFindRepository(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	repos := gh.Install(1, "acme").Repos
	repos["Docs"] = &githubtest.Repo{}
	repos["old"] = &githubtest.Repo{RenamedTo: "acme/new"}
	client := fakeInstallation(t, gh, 1)

	for name, want := range map[string]string{"docs": "acme/Docs", "old": "acme/new"} {
		if got, err := client.FindRepository(t.Context(), "acme", name); got != want || err != nil {
			t.Errorf("FindRepository(%s) = %q, %v, want %q", name, got, err, want)
		}
	}
	if _, err := client.FindRepository(t.Context(), "acme", "gone"); !errors.Is(err, ErrRepositoryNotFound) {
		t.Errorf("FindRepository(gone) = %v, want ErrRepositoryNotFound", err)
	}
	// No token is given out for an installation that is gone.
	if _, err := fakeInstallation(t, gh, 9).FindRepository(t.Context(), "acme", "docs"); !errors.Is(err, ErrRepositoryNotFound) {
		t.Errorf("FindRepository without an installation = %v, want ErrRepositoryNotFound", err)
	}
	for _, status := range []int{401, 403, 429, 500} {
		gh.Fail(func(r *http.Request) int {
			if r.URL.Path == "/repos/acme/docs" {
				return status
			}
			return 0
		})
		_, err := fakeInstallation(t, gh, 1).FindRepository(t.Context(), "acme", "docs")
		if err == nil || errors.Is(err, ErrRepositoryNotFound) {
			t.Errorf("FindRepository answered %d = %v, want an error that is not ErrRepositoryNotFound", status, err)
		}
	}
}

func TestReadConfigs(t *testing.T) {
	t.Parallel()

	const invalidUTF8 = "docs_dir: \xff\n" // the fake sends it as JSON, which replaces the byte
	gh := githubtest.New(t)
	repos := gh.Install(1, "acme").Repos
	repos["docs"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": "docs_dir: docs\n"}}
	repos["odd"] = &githubtest.Repo{Files: map[string]string{".docz.yaml": invalidUTF8}}
	repos["plain"] = &githubtest.Repo{Files: map[string]string{"README.md": "hi"}}
	repos["empty"] = &githubtest.Repo{}
	client := fakeInstallation(t, gh, 1)

	ask := make([]Repository, 0, 5)
	for _, name := range []string{"docs", "odd", "plain", "empty", "gone"} {
		ask = append(ask, Repository{Owner: "acme", Name: name})
	}
	got, err := client.ReadConfigs(t.Context(), ask)
	if err != nil {
		t.Fatalf("ReadConfigs: %v", err)
	}

	for i, want := range []string{"docs_dir: docs\n", invalidUTF8} {
		if got[i].Err != nil || string(got[i].Content) != want || got[i].SHA != githubtest.BlobSHA(want) {
			t.Errorf("%s = %+v, want its exact bytes", ask[i].Name, got[i])
		}
	}
	for i := 2; i < 4; i++ {
		if got[i].Err != nil || got[i].SHA != "" {
			t.Errorf("%s = %+v, want no config and no error", ask[i].Name, got[i])
		}
	}
	if got[4].Err == nil {
		t.Error("a repository GitHub could not find reads as one without a config")
	}
	// One request for the batch, and one for the file GraphQL could not give.
	if requests := gh.Requests(); len(requests) != 2 {
		t.Errorf("requests = %v, want 2", requests)
	}

	if _, err := client.ReadConfigs(t.Context(), make([]Repository, MaxConfigBatch+1)); err == nil {
		t.Error("ReadConfigs of more than a batch = nil, want an error")
	}
	gh.Fail(func(*http.Request) int { return http.StatusTooManyRequests })
	var limited *RateLimitedError
	if _, err := fakeInstallation(t, gh, 1).ReadConfigs(t.Context(), ask); !errors.As(err, &limited) {
		t.Errorf("ReadConfigs over the limit = %v, want a *RateLimitedError", err)
	}
}
