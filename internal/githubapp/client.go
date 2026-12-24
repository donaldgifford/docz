// Package githubapp authenticates to GitHub as the docz-api App and fetches a
// repo's docz content over the Git Trees API and GraphQL (no checkout). It is the concrete
// implementation of ingest.RepoFetcher.
//
// Authentication uses the App JWT → installation-token flow via
// bradleyfalzon/ghinstallation, which signs a short-lived app JWT, exchanges it
// for an installation access token, and caches/refreshes that token
// transparently on every request.
package githubapp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v88/github"
	"gopkg.in/yaml.v3"

	"github.com/donaldgifford/docz/v2/internal/ingest"
	doczcfg "github.com/donaldgifford/docz/v2/pkg/doczcore/config"
	doczdoc "github.com/donaldgifford/docz/v2/pkg/doczcore/document"
)

const (
	defaultAPIBase = "https://api.github.com"
	doczConfigFile = ".docz.yaml"
)

// Client fetches repo docz content from GitHub as one App installation. It
// satisfies ingest.RepoFetcher.
type Client struct {
	gh *github.Client
}

var _ ingest.RepoFetcher = (*Client)(nil)

// NewClient builds a Client authenticated as the given installation. pemKey is
// the PEM-encoded RSA app private key; apiBase overrides the GitHub API root
// for GitHub Enterprise ("" or the public root uses api.github.com).
func NewClient(appID int64, pemKey []byte, apiBase string, installationID int64) (*Client, error) {
	itr, err := ghinstallation.New(http.DefaultTransport, appID, installationID, pemKey)
	if err != nil {
		return nil, fmt.Errorf("build installation transport: %w", err)
	}

	opts := []github.ClientOptionsFunc{github.WithTransport(itr)}
	if apiBase != "" && apiBase != defaultAPIBase {
		base := strings.TrimSuffix(apiBase, "/")
		itr.BaseURL = base
		opts = append(opts, github.WithEnterpriseURLs(base, base))
	}

	gh, err := github.NewClient(opts...)
	if err != nil {
		return nil, fmt.Errorf("build github client: %w", err)
	}
	return &Client{gh: gh}, nil
}

// Fetch resolves the default-branch HEAD, pulls the recursive tree, and fetches
// .docz.yaml, the configured changelog and landing-page files when present,
// every doc blob matching the docz filename convention, and — when the api:
// block is enabled — every .md under docs_dir plus each present
// additional_docs file (DESIGN-0004). Precise filtering (per-type assignment,
// api exclusions, page classification) is left to ingest, which has the parsed
// config; githubapp only decides what to fetch.
func (c *Client) Fetch(ctx context.Context, owner, name string) (*ingest.RepoSnapshot, error) {
	branch, headSHA, tree, err := c.resolveHead(ctx, owner, name)
	if err != nil {
		return nil, err
	}

	configEntry := findBlob(tree, doczConfigFile)
	if configEntry == nil {
		return nil, fmt.Errorf("%s/%s: %w", owner, name, ingest.ErrNoManifest)
	}

	snap := &ingest.RepoSnapshot{HeadSHA: headSHA, DefaultBranch: branch}
	if snap.ConfigYAML, err = c.fetchBlob(ctx, owner, name, configEntry.GetSHA()); err != nil {
		return nil, fmt.Errorf("fetch %s: %w", doczConfigFile, err)
	}

	files := selectFiles(tree, snap.ConfigYAML)
	contents, err := c.readBlobs(ctx, owner, name, files.entries())
	if err != nil {
		return nil, err
	}
	if e := files.changelog; e != nil {
		snap.ChangelogMD, snap.ChangelogSHA = contents[e.GetSHA()], e.GetSHA()
	}
	if e := files.index; e != nil {
		snap.IndexMD, snap.IndexSHA = contents[e.GetSHA()], e.GetSHA()
	}
	snap.Blobs = make([]ingest.BlobEntry, 0, len(files.docs))
	for _, e := range files.docs {
		snap.Blobs = append(snap.Blobs, ingest.BlobEntry{
			Path:    e.GetPath(),
			GitSHA:  e.GetSHA(),
			Content: contents[e.GetSHA()],
		})
	}
	return snap, nil
}

// repoFiles is what a snapshot is made of besides the config. changelog and
// index are nil when the repository has none, or has not opted in.
type repoFiles struct {
	changelog, index *github.TreeEntry
	docs             []*github.TreeEntry
}

// entries returns every file to read.
func (f *repoFiles) entries() []*github.TreeEntry {
	all := make([]*github.TreeEntry, 0, len(f.docs)+2)
	for _, e := range []*github.TreeEntry{f.changelog, f.index} {
		if e != nil {
			all = append(all, e)
		}
	}
	return append(all, f.docs...)
}

// selectFiles picks the files to read from an already-listed tree, using a
// fetch-scoped hint parse of the config, so nothing absent is requested.
func selectFiles(tree *github.Tree, configYAML []byte) *repoFiles {
	docsDir := docsDirHint(configYAML)
	api := apiHint(configYAML)
	files := &repoFiles{
		// The repo home (DESIGN-0003).
		index: findBlob(tree, landingPath(docsDir, &api)),
		docs:  classifyTree(tree, docsDir, api.enabled),
	}
	// The changelog is opt-in (IMPL-0005): a repo that never enables the
	// changelog: block costs nothing extra and serves no changelog.
	if enabled, clPath := changelogHint(configYAML); enabled {
		files.changelog = findBlob(tree, clPath)
	}
	// Dormancy gates the additional_docs too: a disabled block's entries are
	// never requested.
	if api.enabled {
		files.docs = append(files.docs, additionalDocs(tree, api.additionalDocs)...)
	}
	return files
}

// resolveHead resolves the default branch, its HEAD sha, and the full
// recursive tree for one repo.
func (c *Client) resolveHead(
	ctx context.Context, owner, name string,
) (branch, headSHA string, tree *github.Tree, err error) {
	repo, _, err := c.gh.Repositories.Get(ctx, owner, name)
	if err != nil {
		return "", "", nil, fmt.Errorf("get repo %s/%s: %w", owner, name, err)
	}
	branch = repo.GetDefaultBranch()

	ref, _, err := c.gh.Git.GetRef(ctx, owner, name, "heads/"+branch)
	if err != nil {
		return "", "", nil, fmt.Errorf("get ref heads/%s: %w", branch, markEmpty(err))
	}
	headSHA = ref.GetObject().GetSHA()

	tree, _, err = c.gh.Git.GetTree(ctx, owner, name, headSHA, true)
	if err != nil {
		return "", "", nil, fmt.Errorf("get tree %s: %w", headSHA, markEmpty(err))
	}
	if tree.GetTruncated() {
		return "", "", nil, fmt.Errorf(
			"tree for %s/%s at %s is truncated; shallow-clone path not implemented", owner, name, headSHA)
	}
	return branch, headSHA, tree, nil
}

// markEmpty adds ingest.ErrEmptyRepository to the chain when GitHub answered
// 409, which its Git database endpoints do for a repository with no commits.
// GitHub's own error stays in the chain.
func markEmpty(err error) error {
	var apiErr *github.ErrorResponse
	if errors.As(err, &apiErr) && apiErr.Response != nil && apiErr.Response.StatusCode == http.StatusConflict {
		return fmt.Errorf("%w: %w", ingest.ErrEmptyRepository, err)
	}
	return err
}

// landingPath returns the path the repo-home cache is sourced from: with a
// dormant api: block, the DESIGN-0003 docs_dir/index.md; with an enabled one,
// the hint's landing_page (DESIGN-0004), falling back to docz's own
// <docs_dir>/index.md backfill.
func landingPath(docsDir string, api *apiHints) string {
	if !api.enabled {
		return path.Join(docsDir, doczcfg.WikiIndexName)
	}
	if api.landingPage != "" {
		return api.landingPage
	}
	return path.Join(docsDir, doczcfg.APILandingFileName)
}

// additionalDocs resolves each additional_docs entry against the
// already-listed tree, leaving out absent ones (R10: docz never checked
// existence; ingest skips and reports). Non-markdown entries are left out too:
// ingest discards them (DESIGN-0011 clause 1) and warns from the config, so
// there is no point buffering bytes that will never publish.
func additionalDocs(tree *github.Tree, paths []string) []*github.TreeEntry {
	var found []*github.TreeEntry
	for _, p := range paths {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		if e := findBlob(tree, p); e != nil {
			found = append(found, e)
		}
	}
	return found
}

// docsDirHint extracts docs_dir from raw .docz.yaml bytes for path targeting
// only — the authoritative parse and validation stay in ingest's loadConfig,
// so a malformed config falls back to docz's default here and still fails
// ingest there. The default and dialect both come from the pinned docz
// library, keeping the hint drift-free by construction.
func docsDirHint(configYAML []byte) string {
	var cfg struct {
		DocsDir string `yaml:"docs_dir"`
	}
	if err := yaml.Unmarshal(configYAML, &cfg); err == nil && cfg.DocsDir != "" {
		// hintPath keeps the hint aligned with docz's normalization (and the
		// classifier's cleanRepoDir), so "./docs" targets the same tree
		// prefix "docs" does.
		return strings.TrimSuffix(hintPath(cfg.DocsDir), "/")
	}
	return doczcfg.DefaultConfig().DocsDir
}

// changelogHint extracts the changelog: block from raw .docz.yaml bytes for
// path targeting only, on the same terms as docsDirHint: the authoritative
// parse, normalization, and validation stay in ingest's loadConfig, so a
// malformed config yields the docz defaults here and still fails ingest there.
// A dormant or absent block reports enabled=false, which is what keeps the
// fetch opt-in.
func changelogHint(configYAML []byte) (enabled bool, file string) {
	def := doczcfg.DefaultConfig().Changelog

	var cfg struct {
		Changelog struct {
			Enabled bool   `yaml:"enabled"`
			File    string `yaml:"file"`
		} `yaml:"changelog"`
	}
	if err := yaml.Unmarshal(configYAML, &cfg); err != nil {
		return def.Enabled, def.File
	}
	file = strings.TrimPrefix(strings.TrimSpace(cfg.Changelog.File), "./")
	if file == "" {
		file = def.File
	}
	return cfg.Changelog.Enabled, file
}

// apiHints is the fetch-scoped read of the .docz.yaml api: block, on the same
// terms as the other hints: the authoritative parse, normalization, and
// validation stay in ingest's loadConfig; the hint only decides what to
// fetch, so a malformed config yields the docz defaults here (disabled) and
// still fails ingest there. exclude is parsed for hint completeness (it
// mirrors docz's normalization and is the future sha-gated-fetch cost lever,
// DESIGN-0004 OQ-2) but the fetch deliberately does not prune by it —
// exclusion filtering is ingest's, where the authoritative config lives.
type apiHints struct {
	enabled        bool
	landingPage    string
	exclude        []string
	additionalDocs []string
}

// apiHint extracts the api: block from raw .docz.yaml bytes for path
// targeting only — the third hint beside docsDirHint and changelogHint.
func apiHint(configYAML []byte) apiHints {
	var cfg struct {
		API struct {
			Enabled        bool     `yaml:"enabled"`
			LandingPage    string   `yaml:"landing_page"`
			Exclude        []string `yaml:"exclude"`
			AdditionalDocs []string `yaml:"additional_docs"`
		} `yaml:"api"`
	}
	if err := yaml.Unmarshal(configYAML, &cfg); err != nil {
		return apiHints{} // the docz default: a dormant block
	}

	h := apiHints{enabled: cfg.API.Enabled, landingPage: hintPath(cfg.API.LandingPage)}
	for _, entry := range cfg.API.Exclude {
		// Exclude entries name directories: a single trailing "/" means the
		// same thing without it (docz's normalizeExcludePrefix).
		if e := strings.TrimSuffix(hintPath(entry), "/"); e != "" {
			h.exclude = append(h.exclude, e)
		}
	}
	for _, entry := range cfg.API.AdditionalDocs {
		if e := hintPath(entry); e != "" {
			h.additionalDocs = append(h.additionalDocs, e)
		}
	}
	return h
}

// hintPath mirrors docz's normalizeRepoPath for hint purposes: surrounding
// whitespace trimmed and every leading "./" stripped.
func hintPath(value string) string {
	value = strings.TrimSpace(value)
	for strings.HasPrefix(value, "./") {
		value = value[len("./"):]
	}
	return value
}

// findBlob returns the blob at exactly path p in tree, or nil when no such blob
// exists.
func findBlob(tree *github.Tree, p string) *github.TreeEntry {
	for _, e := range tree.Entries {
		if e.GetType() == "blob" && e.GetPath() == p {
			return e
		}
	}
	return nil
}

// classifyTree collects the doc blobs matching the docz filename convention
// and — only when the api: block is enabled — every other .md under docsDir
// (the page candidates, DESIGN-0004; exclusion pruning stays in ingest). With
// a dormant block the keep-set is exactly the pre-api one. The .docz.yaml,
// changelog, landing-page, and additional_docs files are config-driven, so
// they are resolved by exact path against the same tree rather than
// recognized here.
func classifyTree(tree *github.Tree, docsDir string, apiEnabled bool) (docs []*github.TreeEntry) {
	pagePrefix := docsDir + "/"
	for _, e := range tree.Entries {
		if e.GetType() != "blob" {
			continue
		}
		switch p := e.GetPath(); {
		case doczdoc.IsDoczFile(path.Base(p)):
			docs = append(docs, e)
		case apiEnabled && strings.HasPrefix(p, pagePrefix) && strings.HasSuffix(p, ".md"):
			docs = append(docs, e)
		}
	}
	return docs
}

// fetchBlob fetches one blob by sha and decodes it.
func (c *Client) fetchBlob(ctx context.Context, owner, name, sha string) ([]byte, error) {
	blob, _, err := c.gh.Git.GetBlob(ctx, owner, name, sha)
	if err != nil {
		return nil, fmt.Errorf("get blob %s: %w", sha, err)
	}
	return decodeBlob(blob)
}

// decodeBlob decodes a Git blob's content per its declared encoding. GitHub
// wraps base64 payloads at 76 columns with newlines, which must be stripped.
func decodeBlob(blob *github.Blob) ([]byte, error) {
	switch enc := blob.GetEncoding(); enc {
	case "base64":
		raw := strings.ReplaceAll(blob.GetContent(), "\n", "")
		data, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, fmt.Errorf("decode base64 blob: %w", err)
		}
		return data, nil
	case "utf-8", "":
		return []byte(blob.GetContent()), nil
	default:
		return nil, fmt.Errorf("unsupported blob encoding %q", enc)
	}
}
