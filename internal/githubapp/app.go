package githubapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v88/github"
)

// MaxConfigBatch is how many repositories ReadConfigs takes at once.
const MaxConfigBatch = 50

// pageSize is GitHub's largest page.
const pageSize = 100

var (
	// ErrIncompleteListing means GitHub's pages did not add up to the count it
	// gave, so a repository missing from them may still be there.
	ErrIncompleteListing = errors.New("github's repository listing is incomplete")
	// ErrRepositoryNotFound means GitHub answered 404 for a repository. It says
	// the same about one that is gone and one the App may no longer see.
	ErrRepositoryNotFound = errors.New("repository not found")
)

// App is the GitHub App itself, as opposed to one of its installations.
type App struct{ gh *github.Client }

// NewApp builds an App client. apiBase is as for NewClient.
func NewApp(appID int64, pemKey []byte, apiBase string) (*App, error) {
	gh, err := newAppClient(appID, pemKey, apiBase)
	if err != nil {
		return nil, err
	}
	return &App{gh: gh}, nil
}

// Installation is one account the App is installed on.
type Installation struct {
	ID           int64
	AccountLogin string
	AccountType  string
	// Suspended installations keep their repositories but may not read them.
	Suspended bool
}

// ListInstallations returns every installation of the App. An error means the
// list could not be read to the end.
func (a *App) ListInstallations(ctx context.Context) ([]Installation, error) {
	var all []Installation
	opts := &github.ListOptions{PerPage: pageSize}
	for {
		page, resp, err := a.gh.Apps.ListInstallations(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("list installations: %w", markRateLimited(err))
		}
		for _, inst := range page {
			all = append(all, Installation{
				ID:           inst.GetID(),
				AccountLogin: inst.GetAccount().GetLogin(),
				AccountType:  inst.GetAccount().GetType(),
				Suspended:    inst.SuspendedAt != nil,
			})
		}
		if resp.NextPage == 0 {
			return all, nil
		}
		opts.Page = resp.NextPage
	}
}

// Repository is one repository an installation can see.
type Repository struct {
	Owner, Name       string
	Private, Archived bool
}

// ListRepositories returns every repository the installation can see. It is
// all of them or an error: ErrIncompleteListing when the pages do not add up to
// GitHub's own count.
func (c *Client) ListRepositories(ctx context.Context) ([]Repository, error) {
	var (
		all   []Repository
		seen  = map[int64]bool{}
		opts  = &github.ListOptions{PerPage: pageSize}
		total = -1
	)
	for {
		page, resp, err := c.gh.Apps.ListRepos(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("list repositories: %w", markRateLimited(err))
		}
		if page.TotalCount != nil {
			total = *page.TotalCount
		}
		for _, r := range page.Repositories {
			// A repository added while the pages are read can move one from one
			// page to the next.
			if seen[r.GetID()] {
				continue
			}
			seen[r.GetID()] = true
			all = append(all, Repository{
				Owner: r.GetOwner().GetLogin(), Name: r.GetName(),
				Private: r.GetPrivate(), Archived: r.GetArchived(),
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	if len(all) != total {
		return nil, fmt.Errorf("%w: %d of %d", ErrIncompleteListing, len(all), total)
	}
	return all, nil
}

// FindRepository asks GitHub for one repository and returns the name it has
// now, which is another one after a rename. It returns ErrRepositoryNotFound
// for a 404, whether the repository or the installation is what is gone; any
// other error says nothing about either.
func (c *Client) FindRepository(ctx context.Context, owner, name string) (fullName string, err error) {
	repo, _, err := c.gh.Repositories.Get(ctx, owner, name)
	if err != nil {
		var (
			response *github.ErrorResponse
			token    *ghinstallation.HTTPError
		)
		if errors.As(err, &response) && response.Response != nil && response.Response.StatusCode == http.StatusNotFound ||
			errors.As(err, &token) && token.Response != nil && token.Response.StatusCode == http.StatusNotFound {
			return "", fmt.Errorf("get repo %s/%s: %w: %w", owner, name, ErrRepositoryNotFound, err)
		}
		return "", fmt.Errorf("get repo %s/%s: %w", owner, name, markRateLimited(err))
	}
	return repo.GetFullName(), nil
}

// ConfigFile is a repository's root .docz.yaml at HEAD. SHA is "" when it has
// none, as for a repository with no commits. Err is set when GitHub did not say.
type ConfigFile struct {
	SHA     string
	Content []byte
	Err     error
}

// ReadConfigs reads the .docz.yaml of up to MaxConfigBatch repositories in one
// request and returns them in order. A failure that is one repository's is in
// its ConfigFile; an error is the whole request's.
func (c *Client) ReadConfigs(ctx context.Context, repos []Repository) ([]ConfigFile, error) {
	if len(repos) == 0 {
		return nil, nil
	}
	if len(repos) > MaxConfigBatch {
		return nil, fmt.Errorf("read configs: %d repositories in one request, at most %d", len(repos), MaxConfigBatch)
	}

	var params, fields strings.Builder
	vars := map[string]any{"path": "HEAD:" + doczConfigFile}
	for i, r := range repos {
		n := strconv.Itoa(i)
		params.WriteString(",$o" + n + ":String!,$n" + n + ":String!")
		fields.WriteString("r" + n + ":repository(owner:$o" + n + ",name:$n" + n +
			"){object(expression:$path){oid ...on Blob{text isBinary isTruncated}}}\n")
		vars["o"+n], vars["n"+n] = r.Owner, r.Name
	}
	query := "query($path:String!" + params.String() + "){\n" + fields.String() + "}"

	var data map[string]*struct {
		Object *struct {
			graphqlBlob

			OID string `json:"oid"`
		} `json:"object"`
	}
	fieldErrs, err := c.graphql(ctx, query, vars, &data)
	if err != nil {
		return nil, fmt.Errorf("read configs: %w", err)
	}
	failed := make(map[string]error, len(fieldErrs))
	for i := range fieldErrs {
		failed[fieldErrs[i].key(0)] = &fieldErrs[i]
	}

	files := make([]ConfigFile, len(repos))
	for i, r := range repos {
		key := "r" + strconv.Itoa(i)
		repo := data[key]
		switch {
		case failed[key] != nil:
			files[i].Err = failed[key]
		case repo == nil:
			files[i].Err = errors.New("github gave no answer for this repository")
		case repo.Object == nil:
			// No commits, or no such file: no docz config either way.
		default:
			files[i].SHA = repo.Object.OID
			content, ok := repo.Object.exact(repo.Object.OID)
			if !ok {
				// Not text, or too long for GraphQL: REST gives the bytes.
				slog.DebugContext(ctx, "reading one config over rest", "repo", r.Owner+"/"+r.Name)
				content, files[i].Err = c.fetchBlob(ctx, r.Owner, r.Name, repo.Object.OID)
			}
			files[i].Content = content
		}
	}
	return files, nil
}
