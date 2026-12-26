package githubapp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/go-github/v88/github"

	"github.com/donaldgifford/docz/v2/internal/ingest"
)

// fakeRepo answers the REST and GraphQL calls Fetch makes for one repository,
// holding its files as raw bytes. GraphQL answers the way GitHub's does: text
// only, with invalid UTF-8 replaced and a file holding a NUL called binary.
type fakeRepo struct {
	files map[string][]byte // path -> content

	graphqlStatus int                           // non-zero: GraphQL answers with this
	graphqlHeader http.Header                   // sent with graphqlStatus
	mutate        func(answer map[string]any)   // last word on a GraphQL answer
	batches       []int                         // files asked for, per GraphQL call
	rest          []string                      // SHAs read over REST
	lastQuery     string                        // the last GraphQL query text
	restFailure   func(sha string) (status int) // non-zero fails a REST blob read
}

func (f *fakeRepo) client(t *testing.T) *Client {
	t.Helper()
	gh, err := github.NewClient(github.WithTransport(f))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return &Client{gh: gh}
}

func (f *fakeRepo) tree() string {
	type entry struct {
		Path string `json:"path"`
		Type string `json:"type"`
		SHA  string `json:"sha"`
		Size int    `json:"size"`
	}
	entries := make([]entry, 0, len(f.files))
	for p, content := range f.files {
		entries = append(entries, entry{Path: p, Type: "blob", SHA: gitBlobSHA(content), Size: len(content)})
	}
	b, err := json.Marshal(map[string]any{"sha": "headsha", "tree": entries})
	if err != nil {
		panic(err) // plain strings and ints always marshal
	}
	return string(b)
}

func (f *fakeRepo) bySHA(sha string) ([]byte, bool) {
	for _, content := range f.files {
		if gitBlobSHA(content) == sha {
			return content, true
		}
	}
	return nil, false
}

func (f *fakeRepo) RoundTrip(r *http.Request) (*http.Response, error) {
	sha := path.Base(r.URL.Path)
	switch {
	case r.URL.Path == "/graphql":
		return f.graphql(r)
	case strings.Contains(r.URL.Path, "/git/blobs/"):
		f.rest = append(f.rest, sha)
		if f.restFailure != nil {
			if status := f.restFailure(sha); status != 0 {
				return respond(r, status, nil, `{"message":"no"}`), nil
			}
		}
		content, ok := f.bySHA(sha)
		if !ok {
			return respond(r, http.StatusNotFound, nil, `{}`), nil
		}
		return respond(r, http.StatusOK, nil,
			fmt.Sprintf(`{"sha":%q,"encoding":"base64","content":%q}`, sha, b64(string(content)))), nil
	default:
		return stubTransport{tree: f.tree()}.RoundTrip(r)
	}
}

func (f *fakeRepo) graphql(r *http.Request) (*http.Response, error) {
	var body graphqlRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode request: %w", err)
	}
	f.lastQuery = body.Query
	f.batches = append(f.batches, len(body.Variables)-2) // less owner and name
	if f.graphqlStatus != 0 {
		return respond(r, f.graphqlStatus, f.graphqlHeader, `{"message":"no"}`), nil
	}

	repo := map[string]any{}
	for i := range len(body.Variables) - 2 {
		sha, ok := body.Variables["o"+strconv.Itoa(i)].(string)
		if !ok {
			return nil, fmt.Errorf("variable o%d is not a string", i)
		}
		content, ok := f.bySHA(sha)
		switch {
		case !ok:
			repo["f"+strconv.Itoa(i)] = nil
		case bytes.ContainsRune(content, 0):
			repo["f"+strconv.Itoa(i)] = map[string]any{"text": nil, "isBinary": true, "isTruncated": false}
		default:
			text := strings.ToValidUTF8(string(content), string(utf8.RuneError))
			repo["f"+strconv.Itoa(i)] = map[string]any{"text": text, "isBinary": false, "isTruncated": false}
		}
	}
	answer := map[string]any{"data": map[string]any{"repository": repo}}
	if f.mutate != nil {
		f.mutate(answer)
	}
	b, err := json.Marshal(answer)
	if err != nil {
		return nil, fmt.Errorf("encode answer: %w", err)
	}
	return respond(r, http.StatusOK, f.graphqlHeader, string(b)), nil
}

// respond builds a JSON response to r.
func respond(r *http.Request, status int, header http.Header, body string) *http.Response {
	h := header.Clone()
	if h == nil {
		h = http.Header{}
	}
	h.Set("Content-Type", "application/json")
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}

// numbered returns n small distinct files under docs/rfc.
func numbered(n int) map[string][]byte {
	files := make(map[string][]byte, n)
	for i := range n {
		files[fmt.Sprintf("docs/rfc/%04d-doc.md", i+1)] = fmt.Appendf(nil, "# Doc %d\n", i+1)
	}
	return files
}

// treeEntries lists files as the tree would.
func treeEntries(files map[string][]byte) []*github.TreeEntry {
	entries := make([]*github.TreeEntry, 0, len(files))
	for p, content := range files {
		entries = append(entries, &github.TreeEntry{
			Path: github.Ptr(p), Type: github.Ptr("blob"),
			SHA: github.Ptr(gitBlobSHA(content)), Size: github.Ptr(len(content)),
		})
	}
	return entries
}

func TestReadBlobsBatches(t *testing.T) {
	big := bytes.Repeat([]byte("x"), maxBatchBytes+1)
	half := func(c string) []byte { return bytes.Repeat([]byte(c), maxBatchBytes/2+1) }

	tests := []struct {
		name        string
		files       map[string][]byte
		wantBatches []int
		wantREST    int
	}{
		{"no files", nil, nil, 0},
		{"exactly one batch", numbered(50), []int{50}, 0},
		{"one more than a batch", numbered(51), []int{50, 1}, 0},
		{"two that together pass the byte limit", map[string][]byte{"a": half("a"), "b": half("b")}, []int{1, 1}, 0},
		{"one over the byte limit", map[string][]byte{"big": big, "small": []byte("s")}, []int{1}, 1},
		{"one content at two paths", map[string][]byte{"a": []byte("same"), "b": []byte("same")}, []int{1}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{files: tt.files}

			got, err := repo.client(t).readBlobs(t.Context(), "acme", "docs", treeEntries(tt.files))
			if err != nil {
				t.Fatalf("readBlobs: %v", err)
			}

			for p, want := range tt.files {
				if !bytes.Equal(got[gitBlobSHA(want)], want) {
					t.Errorf("%s = %d bytes, want %d", p, len(got[gitBlobSHA(want)]), len(want))
				}
			}
			if !reflect.DeepEqual(repo.batches, tt.wantBatches) {
				t.Errorf("batches = %v, want %v", repo.batches, tt.wantBatches)
			}
			if len(repo.rest) != tt.wantREST {
				t.Errorf("REST reads = %d, want %d", len(repo.rest), tt.wantREST)
			}
		})
	}
}

// TestReadBlobsFallsBack covers every way GraphQL can fail to give a file: each
// is read over REST and the content is right all the same.
func TestReadBlobsFallsBack(t *testing.T) {
	// field digs one file's object out of an answer.
	field := func(answer map[string]any, set func(blob map[string]any)) {
		repo := answer["data"].(map[string]any)["repository"].(map[string]any)
		set(repo["f0"].(map[string]any))
	}
	reset := http.Header{}
	reset.Set("X-RateLimit-Remaining", "0")
	reset.Set("X-RateLimit-Reset", "4102444800")

	tests := []struct {
		name     string
		repo     fakeRepo
		wantREST int // of the three files
	}{
		{"null text", fakeRepo{mutate: func(a map[string]any) {
			field(a, func(b map[string]any) { b["text"] = nil })
		}}, 1},
		{"binary", fakeRepo{mutate: func(a map[string]any) {
			field(a, func(b map[string]any) { b["isBinary"] = true })
		}}, 1},
		{"cut short", fakeRepo{mutate: func(a map[string]any) {
			field(a, func(b map[string]any) { b["isTruncated"] = true })
		}}, 1},
		{"altered text", fakeRepo{mutate: func(a map[string]any) {
			field(a, func(b map[string]any) { b["text"] = "something else" })
		}}, 1},
		{"one field failed", fakeRepo{mutate: func(a map[string]any) {
			a["data"].(map[string]any)["repository"].(map[string]any)["f0"] = nil
			a["errors"] = []any{map[string]any{"message": "timeout", "path": []any{"repository", "f0"}}}
		}}, 1},
		{"repository not found", fakeRepo{mutate: func(a map[string]any) {
			a["data"].(map[string]any)["repository"] = nil
			a["errors"] = []any{map[string]any{"type": "NOT_FOUND", "message": "no", "path": []any{"repository"}}}
		}}, 3},
		{"error about the whole request", fakeRepo{mutate: func(a map[string]any) {
			a["errors"] = []any{map[string]any{"message": "something went wrong"}}
		}}, 3},
		{"rate limited in the answer", fakeRepo{mutate: func(a map[string]any) {
			delete(a, "data")
			a["errors"] = []any{map[string]any{"type": "RATE_LIMITED", "message": "slow down"}}
		}}, 3},
		{"token may not use graphql", fakeRepo{graphqlStatus: http.StatusForbidden}, 3},
		{"rate limited by status", fakeRepo{graphqlStatus: http.StatusForbidden, graphqlHeader: reset}, 3},
		{"server error", fakeRepo{graphqlStatus: http.StatusBadGateway}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := numbered(3)
			repo := tt.repo
			repo.files = files

			got, err := repo.client(t).readBlobs(t.Context(), "acme", "docs", treeEntries(files))
			if err != nil {
				t.Fatalf("readBlobs: %v", err)
			}

			for p, want := range files {
				if !bytes.Equal(got[gitBlobSHA(want)], want) {
					t.Errorf("%s = %q, want %q", p, got[gitBlobSHA(want)], want)
				}
			}
			if len(repo.rest) != tt.wantREST {
				t.Errorf("REST reads = %d, want %d", len(repo.rest), tt.wantREST)
			}
		})
	}
}

func TestReadBlobsMissingEverywhere(t *testing.T) {
	entry := treeEntries(map[string][]byte{"docs/rfc/0001-gone.md": []byte("gone")})

	_, err := (&fakeRepo{}).client(t).readBlobs(t.Context(), "acme", "docs", entry)

	if err == nil || !strings.Contains(err.Error(), "docs/rfc/0001-gone.md") {
		t.Errorf("readBlobs of a blob neither API has = %v, want an error naming the file", err)
	}
}

// The values of a query travel as variables, so a name cannot change it.
func TestReadBlobsSendsVariables(t *testing.T) {
	files := numbered(1)
	repo := &fakeRepo{files: files}
	const hostile = `docs"){id}}#`

	if _, err := repo.client(t).readBlobs(t.Context(), "acme", hostile, treeEntries(files)); err != nil {
		t.Fatalf("readBlobs: %v", err)
	}
	if strings.Contains(repo.lastQuery, hostile) || strings.Contains(repo.lastQuery, "acme") {
		t.Errorf("query holds a value: %s", repo.lastQuery)
	}
}

// TestFetchSameSnapshotEitherWay reads files GraphQL is known to mangle through
// both readers. What is stored must not depend on which one read it.
func TestFetchSameSnapshotEitherWay(t *testing.T) {
	files := map[string][]byte{
		".docz.yaml": []byte("docs_dir: docs\nchangelog:\n  enabled: true\n" +
			"api:\n  enabled: true\n  additional_docs: [CONTRIBUTING.md]\n"),
		"CHANGELOG.md":              []byte("# Changelog\n"),
		"CONTRIBUTING.md":           []byte("# Contributing\n"),
		"docs/index.md":             []byte("# Home\n"),
		"docs/rfc/0001-bom.md":      []byte("\xef\xbb\xbf# BOM\n"),
		"docs/rfc/0002-crlf.md":     []byte("# CRLF\r\n\r\ntext\r\n"),
		"docs/rfc/0003-latin1.md":   []byte("# Caf\xe9\n"),
		"docs/rfc/0004-nul.md":      []byte("# NUL \x00\n"),
		"docs/rfc/0005-no-eol.md":   []byte("# No newline"),
		"docs/rfc/0006-empty.md":    {},
		"docs/rfc/0007-astral.md":   []byte("# \U0001F600 and \u2028\n"),
		"docs/guide/not-a-type.md":  []byte("# Page\n"),
		"cmd/main.go":               []byte("package main\n"),
		"docs/images/0001-logo.svg": []byte("<svg/>"),
	}
	batched := &fakeRepo{files: files}
	single := &fakeRepo{files: files, graphqlStatus: http.StatusBadGateway}

	got, err := batched.client(t).Fetch(t.Context(), "acme", "docs")
	if err != nil {
		t.Fatalf("Fetch in batches: %v", err)
	}
	want, err := single.client(t).Fetch(t.Context(), "acme", "docs")
	if err != nil {
		t.Fatalf("Fetch one at a time: %v", err)
	}

	index := func(blobs []ingest.BlobEntry) map[string][]byte {
		m := make(map[string][]byte, len(blobs))
		for _, b := range blobs {
			m[b.Path] = b.Content
		}
		return m
	}
	gotBlobs, wantBlobs := index(got.Blobs), index(want.Blobs)
	if len(gotBlobs) != 10 || len(wantBlobs) != 10 {
		t.Fatalf("blobs = %d and %d, want 10 from both", len(gotBlobs), len(wantBlobs))
	}
	for p := range wantBlobs {
		if !bytes.Equal(gotBlobs[p], files[p]) || !bytes.Equal(wantBlobs[p], files[p]) {
			t.Errorf("%s = %q and %q, want %q", p, gotBlobs[p], wantBlobs[p], files[p])
		}
	}
	got.Blobs, want.Blobs = nil, nil
	if !reflect.DeepEqual(got, want) {
		t.Errorf("snapshots differ:\n%+v\n%+v", got, want)
	}
}

func TestGraphqlRateLimit(t *testing.T) {
	reset := time.Unix(4102444800, 0)
	limited := http.Header{}
	limited.Set("X-RateLimit-Limit", "5000")
	limited.Set("X-RateLimit-Remaining", "0")
	limited.Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))

	tests := []struct {
		name      string
		repo      fakeRepo
		want      bool
		wantReset time.Time
	}{
		{"in the answer", fakeRepo{graphqlHeader: limited, mutate: func(a map[string]any) {
			a["errors"] = []any{map[string]any{"type": "RATE_LIMITED", "message": "slow down"}}
		}}, true, reset},
		{"403 with nothing remaining", fakeRepo{graphqlStatus: http.StatusForbidden, graphqlHeader: limited}, true, reset},
		{"429 with nothing remaining", fakeRepo{graphqlStatus: http.StatusTooManyRequests, graphqlHeader: limited}, true, reset},
		{"bare 429", fakeRepo{graphqlStatus: http.StatusTooManyRequests}, true, time.Time{}},
		{"bare 403", fakeRepo{graphqlStatus: http.StatusForbidden}, false, time.Time{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dst any
			_, err := tt.repo.client(t).graphql(t.Context(), "query{viewer{id}}",
				map[string]any{"owner": "a", "name": "b"}, &dst)

			var rl *RateLimitedError
			if got := errors.As(err, &rl); got != tt.want {
				t.Fatalf("graphql() = %v, rate limited = %v, want %v", err, got, tt.want)
			}
			if tt.want && !rl.Reset.Equal(tt.wantReset) {
				t.Errorf("Reset = %v, want %v", rl.Reset, tt.wantReset)
			}
		})
	}
}

func TestGraphqlURL(t *testing.T) {
	tests := []struct{ base, want string }{
		{"https://api.github.com/", "https://api.github.com/graphql"},
		{"https://ghe.example.com/api/v3/", "https://ghe.example.com/api/graphql"},
		{"https://api.octo.ghe.com/", "https://api.octo.ghe.com/graphql"},
	}
	for _, tt := range tests {
		if got := graphqlURL(tt.base); got != tt.want {
			t.Errorf("graphqlURL(%q) = %q, want %q", tt.base, got, tt.want)
		}
	}
}
