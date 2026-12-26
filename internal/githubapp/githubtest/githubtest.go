// Package githubtest is a GitHub for tests: an HTTP server that answers the
// requests docz-api makes as a GitHub App, over REST and GraphQL, from
// repositories held in memory. Point githubapp's clients at URL.
package githubtest

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // git names a blob by its SHA-1.
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Repo is one repository. Files is what its default branch holds; a repository
// without any has no commit.
type Repo struct {
	Private, Archived bool
	Files             map[string]string
	// RenamedTo is the "owner/name" GitHub redirects to.
	RenamedTo string
	// Hidden keeps the repository out of its installation's listing.
	Hidden bool
}

// Installation is one account the App is installed on.
type Installation struct {
	Account   string
	Suspended bool
	Repos     map[string]*Repo // by name
	// ShortBy makes the listing claim this many repositories more than it has.
	ShortBy int
}

// Server is the fake. Change it through Update once clients are running.
type Server struct {
	URL string
	Key []byte // the App's private key, PEM

	mu            sync.Mutex
	installations map[int64]*Installation
	fail          func(r *http.Request) int
	requests      []string
}

// Keys many of GitHub's answers share.
const (
	keyData = "data"
	keySHA  = "sha"
	keyType = "type"
)

// AppID is the fake App's id. The server accepts any.
const AppID = 1

// New starts a Server that stops with the test.
func New(tb testing.TB) *Server {
	tb.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		tb.Fatalf("generate app key: %v", err)
	}
	s := &Server{
		Key:           pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
		installations: map[int64]*Installation{},
	}
	srv := httptest.NewServer(s)
	tb.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// Install adds an installation and returns it, for the caller to fill before
// any request.
func (s *Server) Install(id int64, account string) *Installation {
	s.mu.Lock()
	defer s.mu.Unlock()
	inst := &Installation{Account: account, Repos: map[string]*Repo{}}
	s.installations[id] = inst
	return inst
}

// Uninstall removes an installation.
func (s *Server) Uninstall(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.installations, id)
}

// Update runs fn while no request is being answered.
func (s *Server) Update(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}

// Fail makes a request for which fn returns a status answer with it. The path is
// without GitHub Enterprise Server's /api/v3. A status of 429 reads as a spent
// rate limit. nil makes everything work again.
func (s *Server) Fail(fn func(r *http.Request) int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = fn
}

// Requests returns "METHOD path" for each request since the last call, without
// the ones that fetch a token.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	got := s.requests
	s.requests = nil
	return got
}

// ServeHTTP answers one request.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// githubapp treats URL as a GitHub Enterprise Server, whose REST API is
	// under /api/v3; tokens are fetched without the prefix.
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api/v3")
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	isToken := strings.HasSuffix(r.URL.Path, "/access_tokens")
	if !isToken {
		s.requests = append(s.requests, r.Method+" "+r.URL.Path)
	}
	if s.fail != nil {
		if status := s.fail(r); status != 0 {
			if status == http.StatusTooManyRequests {
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", "4102444800") // 2100-01-01
			}
			refuse(w, status, "made to fail")
			return
		}
	}

	switch {
	case isToken && len(parts) == 4: // app/installations/{id}/access_tokens
		if inst := s.installations[atoi(parts[2])]; inst == nil || inst.Suspended {
			notFound(w)
			return
		}
		reply(w, http.StatusCreated, map[string]any{"token": parts[2], "expires_at": time.Now().Add(time.Hour)})
	case r.URL.Path == "/app/installations":
		s.listInstallations(w, r)
	case r.URL.Path == "/installation/repositories":
		s.listRepositories(w, r)
	case r.URL.Path == "/api/graphql":
		s.graphql(w, r)
	case len(parts) >= 3 && parts[0] == "repos":
		s.repository(w, r, parts[1], parts[2], parts[3:])
	default:
		refuse(w, http.StatusNotFound, "no such route in githubtest: "+r.URL.Path)
	}
}

// caller is the installation whose token the request carries: the token is its
// id.
func (s *Server) caller(r *http.Request) *Installation {
	token := strings.TrimPrefix(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "token ")
	return s.installations[atoi(token)]
}

// find returns a repository the caller can see, by name without regard to case,
// and the account and name GitHub spells it with.
func (s *Server) find(r *http.Request, owner, name string) (repo *Repo, account, spelled string) {
	inst := s.caller(r)
	if inst == nil || !strings.EqualFold(inst.Account, owner) {
		return nil, "", ""
	}
	for n, repo := range inst.Repos {
		if strings.EqualFold(n, name) {
			return repo, inst.Account, n
		}
	}
	return nil, "", ""
}

func (s *Server) listInstallations(w http.ResponseWriter, r *http.Request) {
	all := make([]any, 0, len(s.installations))
	for _, id := range slices.Sorted(maps.Keys(s.installations)) {
		inst := s.installations[id]
		entry := map[string]any{"id": id, "account": map[string]any{"login": inst.Account, keyType: "Organization"}}
		if inst.Suspended {
			entry["suspended_at"] = "2026-01-01T00:00:00Z"
		}
		all = append(all, entry)
	}
	reply(w, http.StatusOK, s.page(w, r, all))
}

func (s *Server) listRepositories(w http.ResponseWriter, r *http.Request) {
	inst := s.caller(r)
	if inst == nil {
		refuse(w, http.StatusUnauthorized, "Bad credentials")
		return
	}
	var all []any
	for i, name := range slices.Sorted(maps.Keys(inst.Repos)) {
		if repo := inst.Repos[name]; !repo.Hidden && repo.RenamedTo == "" {
			all = append(all, describe(int64(i+1), inst.Account, name, repo))
		}
	}
	reply(w, http.StatusOK, map[string]any{"total_count": len(all) + inst.ShortBy, "repositories": s.page(w, r, all)})
}

// page cuts one page out of all, and links to the next one.
func (s *Server) page(w http.ResponseWriter, r *http.Request, all []any) []any {
	size, err := strconv.Atoi(r.URL.Query().Get("per_page"))
	if err != nil || size <= 0 {
		size = 30
	}
	number, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || number <= 0 {
		number = 1
	}
	from, to := min((number-1)*size, len(all)), min(number*size, len(all))
	if to < len(all) {
		w.Header().Set("Link", fmt.Sprintf(`<%s%s?per_page=%d&page=%d>; rel="next"`, s.URL, r.URL.Path, size, number+1))
	}
	return all[from:to:to]
}

func describe(id int64, account, name string, repo *Repo) map[string]any {
	return map[string]any{
		"id": id, "name": name, "full_name": account + "/" + name, "owner": map[string]any{"login": account},
		"private": repo.Private, "archived": repo.Archived, "default_branch": "main",
	}
}

func (s *Server) repository(w http.ResponseWriter, r *http.Request, owner, name string, rest []string) {
	repo, account, spelled := s.find(r, owner, name)
	if repo == nil {
		notFound(w)
		return
	}
	if repo.RenamedTo != "" {
		// GitHub redirects to an address by id; what matters is the name in the
		// answer behind it.
		to, renamed, _ := strings.Cut(repo.RenamedTo, "/")
		reply(w, http.StatusOK, describe(1, to, renamed, repo))
		return
	}
	switch {
	case len(rest) == 0:
		reply(w, http.StatusOK, describe(1, account, spelled, repo))
	case len(repo.Files) == 0:
		refuse(w, http.StatusConflict, "Git Repository is empty.")
	case len(rest) >= 2 && rest[1] == "ref":
		reply(w, http.StatusOK, map[string]any{
			"ref": "refs/heads/main", "object": map[string]any{keyType: "commit", keySHA: repo.head()},
		})
	case len(rest) >= 2 && rest[1] == "trees":
		entries := make([]any, 0, len(repo.Files))
		for _, path := range slices.Sorted(maps.Keys(repo.Files)) {
			content := repo.Files[path]
			entries = append(entries, map[string]any{"path": path, keyType: "blob", keySHA: BlobSHA(content), "size": len(content)})
		}
		reply(w, http.StatusOK, map[string]any{keySHA: repo.head(), "tree": entries})
	case len(rest) == 3 && rest[1] == "blobs":
		content, ok := repo.blob(rest[2])
		if !ok {
			notFound(w)
			return
		}
		reply(w, http.StatusOK, map[string]any{
			keySHA: rest[2], "encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(content)),
		})
	default:
		refuse(w, http.StatusNotFound, "no such route in githubtest: "+r.URL.Path)
	}
}

// graphql answers the two queries githubapp sends, told apart by their
// variables: many repositories' configs, or many blobs of one repository.
func (s *Server) graphql(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Variables map[string]string `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, err.Error())
		return
	}
	vars := body.Variables

	if rev, ok := vars["path"]; ok {
		_, path, _ := strings.Cut(rev, ":")
		data, errs := map[string]any{}, []any{}
		for i := range (len(vars) - 1) / 2 {
			n := strconv.Itoa(i)
			repo, _, _ := s.find(r, vars["o"+n], vars["n"+n])
			if repo == nil {
				data["r"+n] = nil
				errs = append(errs, map[string]any{keyType: "NOT_FOUND", "message": "no such repository", "path": []any{"r" + n}})
				continue
			}
			var object any
			if content, ok := repo.Files[path]; ok {
				object = blobObject(content)
			}
			data["r"+n] = map[string]any{"object": object}
		}
		reply(w, http.StatusOK, map[string]any{keyData: data, "errors": errs})
		return
	}

	repo, _, _ := s.find(r, vars["owner"], vars["name"])
	if repo == nil {
		reply(w, http.StatusOK, map[string]any{keyData: map[string]any{"repository": nil}})
		return
	}
	fields := map[string]any{}
	for i := range len(vars) - 2 {
		n := strconv.Itoa(i)
		fields["f"+n] = nil
		if content, ok := repo.blob(vars["o"+n]); ok {
			fields["f"+n] = blobObject(content)
		}
	}
	reply(w, http.StatusOK, map[string]any{keyData: map[string]any{"repository": fields}})
}

func blobObject(content string) map[string]any {
	return map[string]any{"oid": BlobSHA(content), "text": content, "isBinary": false, "isTruncated": false}
}

func (r *Repo) blob(sha string) (string, bool) {
	for _, content := range r.Files {
		if BlobSHA(content) == sha {
			return content, true
		}
	}
	return "", false
}

// head names the current commit: it changes when any file does.
func (r *Repo) head() string {
	var tree strings.Builder
	for _, path := range slices.Sorted(maps.Keys(r.Files)) {
		tree.WriteString(path + " " + BlobSHA(r.Files[path]) + "\n")
	}
	return BlobSHA(tree.String())
}

// BlobSHA is the name git gives a file with this content.
func BlobSHA(content string) string {
	sum := sha1.Sum([]byte("blob " + strconv.Itoa(len(content)) + "\x00" + content)) //nolint:gosec // see the import.
	return hex.EncodeToString(sum[:])
}

func atoi(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// refuse answers with GitHub's error body.
func refuse(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]any{"message": message})
}

func notFound(w http.ResponseWriter) { refuse(w, http.StatusNotFound, "Not Found") }

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		panic(err) // the values above always encode
	}
}
