// Package repocheck looks for repositories that have a docz config and that
// docz-api has never ingested (DESIGN-0031 §2). GitHub reports a repository
// added to the App once, and one that had no .docz.yaml at that moment is easy
// to miss. A check compares what the App can see with what docz-api serves,
// reads the config of the rest, and records what it finds for the ingest page.
//
// A check runs only when an admin asks. It opens no document and deletes no
// content, and it ingests nothing it finds. The one ingest it asks for is of a
// repository docz-api serves already and that was made private or public since,
// because who may read it has to be judged again (INV-0042).
package repocheck

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/githubapp"
	"github.com/donaldgifford/docz/v2/internal/ingest"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/store"
	"github.com/donaldgifford/docz/v2/internal/telemetry"
	doczcfg "github.com/donaldgifford/docz/v2/pkg/doczcore/config"
)

const (
	// parallelReads is how many config requests are in flight at once.
	parallelReads = 4
	// progressEvery limits how often a running check writes its counts.
	progressEvery = time.Second
	// finishTimeout bounds the last write, which the job's own deadline must not
	// cut off.
	finishTimeout = 10 * time.Second
)

const (
	neverIngestedMessage = "Has a valid docz config, and docz-api has never ingested it. It was probably added " +
		"to the GitHub App before it had one. Ingest it to bring it in."
	visibleAgainMessage = "The GitHub App can see this repository again. It stays hidden from readers until it is ingested."
)

// Store is the persistence a check needs. *store.Store satisfies it.
type Store interface {
	UnfinishedCheck(ctx context.Context) (store.RepoCheck, error)
	UpdateCheck(ctx context.Context, id int64, c store.CheckCounts) error
	FinishCheck(ctx context.Context, id int64, status store.CheckStatus, message string, c store.CheckCounts) error
	UpsertInstallation(ctx context.Context, in store.InstallationInput) error
	ListTrackedRepos(ctx context.Context) ([]store.ListTrackedReposRow, error)
	RecordChecked(ctx context.Context, started time.Time, r *store.CheckedRepo) error
	DropChecked(ctx context.Context, started time.Time, owner, name string) error
	RecordSeen(ctx context.Context, started time.Time, repos []store.SeenRepo, hiddenMessage string) ([]store.ListVisibilityChangesRow, error)
	RecordMissing(
		ctx context.Context, started time.Time, repoID int64, message string, evidence bool, now time.Time,
	) (time.Time, error)
	HideRepo(ctx context.Context, owner, name string, reason store.IngestReason, message string) (bool, error)
}

// App lists where the GitHub App is installed. *githubapp.App satisfies it.
type App interface {
	ListInstallations(ctx context.Context) ([]githubapp.Installation, error)
}

// Installation reads as one installation. *githubapp.Client satisfies it.
type Installation interface {
	ListRepositories(ctx context.Context) ([]githubapp.Repository, error)
	ReadConfigs(ctx context.Context, repos []githubapp.Repository) ([]githubapp.ConfigFile, error)
	FindRepository(ctx context.Context, owner, name string) (string, error)
}

var (
	_ Store         = (*store.Store)(nil)
	_ App           = (*githubapp.App)(nil)
	_ Installation  = (*githubapp.Client)(nil)
	_ queue.Checker = (*Service)(nil)
)

// Service runs checks. One runs at a time: the store holds at most one
// unfinished check, and the queue one job.
type Service struct {
	store Store
	app   App
	open  func(installationID int64) (Installation, error)
	now   func() time.Time
	enq   queue.Enqueuer // nil when nothing re-ingests
}

// NewService builds a Service. open gives the client for one installation.
func NewService(st Store, app App, open func(installationID int64) (Installation, error)) *Service {
	return &Service{store: st, app: app, open: open, now: time.Now}
}

// WithIngests makes a check re-ingest a served repository whose visibility
// changed.
func (s *Service) WithIngests(enq queue.Enqueuer) *Service {
	s.enq = enq
	return s
}

// Run runs the check an admin asked for, and nothing when there is none. It
// looks again when it is done, for one asked for while this job was ending,
// whose own job was joined to this one. An error means the outcome could not be
// written.
func (s *Service) Run(ctx context.Context) error {
	for {
		row, err := s.store.UnfinishedCheck(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find the check to run: %w", err)
		}
		if err := s.runOne(ctx, &row); err != nil {
			return err
		}
	}
}

func (s *Service) runOne(ctx context.Context, row *store.RepoCheck) error {
	began := time.Now()
	c := &check{Service: s, id: row.ID, started: row.StartedAt.Time, listings: map[int64]listing{}, visible: map[string]bool{}}
	status, message := c.run(ctx)

	// The deadline may be what ended the check, and its end still has to be
	// written.
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	if err := s.store.FinishCheck(fctx, row.ID, status, message, c.counts); err != nil {
		return fmt.Errorf("finish check %d: %w", row.ID, err)
	}

	took := time.Since(began)
	telemetry.ObserveCheck(string(status), took)
	slog.InfoContext(ctx, "repository check finished",
		"check", row.ID, "status", status, "message", message, "requested_by", row.RequestedBy,
		"visible", c.counts.Visible, "registered", c.counts.Registered, "probed", c.counts.Probed,
		"with_config", c.counts.WithConfig, "errors", c.counts.Errors, "duration", took)
	return nil
}

// listing is what a check learned about one installation. An installation that
// is in no listing at all is one the App was removed from.
type listing int

const (
	listingFailed    listing = iota + 1 // could not be read to the end
	listingSuspended                    // the App may not read it for now
	listingComplete
)

// check is one check in progress.
type check struct {
	*Service

	id      int64
	started time.Time // the database's clock, to compare its rows with

	counts    store.CheckCounts
	lastWrite time.Time

	listings map[int64]listing // by installation id
	visible  map[string]bool   // by key
	notes    []string          // for the check's message
	partial  bool
}

// key compares repositories the way GitHub does, without regard to case.
func key(owner, name string) string { return strings.ToLower(owner + "/" + name) }

// source is one installation's client and the repositories it can see.
type source struct {
	id     int64
	client Installation
	repos  []githubapp.Repository
}

// run does the work and says how the check ended.
func (c *check) run(ctx context.Context) (store.CheckStatus, string) {
	err := c.work(ctx)

	var limited *githubapp.RateLimitedError
	switch {
	case err == nil && c.partial:
		return store.CheckPartial, c.message()
	case err == nil:
		return store.CheckSucceeded, c.message()
	case errors.As(err, &limited):
		note := "GitHub's rate limit was reached, so the check stopped."
		if !limited.Reset.IsZero() {
			note += " It resets at " + limited.Reset.UTC().Format("15:04:05") + " UTC."
		}
		c.notes = append(c.notes, note)
		return store.CheckPartial, c.message()
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return store.CheckFailed, "The check ran out of time."
	case ctx.Err() != nil:
		return store.CheckFailed, "interrupted"
	default:
		slog.ErrorContext(ctx, "repository check failed", "check", c.id, "err", err)
		reason, message := queue.DescribeFailure(err, c.now())
		if reason == store.ReasonInternal {
			message = "docz-api could not finish this check. Look in its logs around " +
				c.now().UTC().Format("2006-01-02 15:04:05") + " UTC."
		}
		return store.CheckFailed, message
	}
}

func (c *check) message() string { return strings.Join(c.notes, " ") }

// work lists, compares, reads, and records. An error ends the check: GitHub's
// rate limit, the first listing, or the database.
func (c *check) work(ctx context.Context) error {
	installations, err := c.app.ListInstallations(ctx)
	if err != nil {
		return err
	}
	var sources []source
	for i := range installations {
		src, err := c.list(ctx, &installations[i])
		if err != nil {
			return err
		}
		if src != nil {
			sources = append(sources, *src)
		}
	}

	// Read after listing, so a repository registered while GitHub answered is
	// not taken for an untracked one.
	rows, err := c.store.ListTrackedRepos(ctx)
	if err != nil {
		return err
	}
	registered := map[string]*store.ListTrackedReposRow{}
	for i := range rows {
		if rows[i].Registered {
			registered[key(rows[i].Owner, rows[i].Name)] = &rows[i]
		}
	}
	c.counts.Registered = len(registered)
	if err := c.progress(ctx, true); err != nil {
		return err
	}

	for i := range sources {
		if err := c.compare(ctx, &sources[i], registered); err != nil {
			return err
		}
	}
	return c.missing(ctx, rows)
}

// list reads one installation's repositories. It returns nil for one that
// cannot be read, which leaves everything known about it as it is.
func (c *check) list(ctx context.Context, inst *githubapp.Installation) (*source, error) {
	if inst.Suspended {
		c.listings[inst.ID] = listingSuspended
		c.notes = append(c.notes, inst.AccountLogin+" has suspended the GitHub App.")
		return nil, nil //nolint:nilnil // documented: nothing to read, and no error.
	}
	if err := c.store.UpsertInstallation(ctx, store.InstallationInput{
		ID: inst.ID, AccountLogin: inst.AccountLogin, AccountType: inst.AccountType,
	}); err != nil {
		return nil, err
	}

	client, err := c.open(inst.ID)
	if err != nil {
		return nil, err
	}
	repos, err := client.ListRepositories(ctx)
	if err != nil {
		if stops(ctx, err) {
			return nil, err
		}
		c.listings[inst.ID] = listingFailed
		c.partial = true
		_, why := queue.DescribeFailure(err, c.now())
		if errors.Is(err, githubapp.ErrIncompleteListing) {
			why = "GitHub's list was incomplete."
		}
		c.notes = append(c.notes, fmt.Sprintf("Could not list the repositories of %s: %s", inst.AccountLogin, why))
		slog.WarnContext(ctx, "could not list an installation's repositories",
			"check", c.id, "installation", inst.ID, "err", err)
		return nil, nil //nolint:nilnil // documented: the check goes on without it.
	}

	c.listings[inst.ID] = listingComplete
	for _, r := range repos {
		c.visible[key(r.Owner, r.Name)] = true
	}
	c.counts.Visible += len(repos)
	return &source{id: inst.ID, client: client, repos: repos}, nil
}

// stops reports whether err ends the whole check and not one part of it.
func stops(ctx context.Context, err error) bool {
	var limited *githubapp.RateLimitedError
	return ctx.Err() != nil || errors.As(err, &limited)
}

// compare notes the registered repositories of one installation as seen, and
// reads the configs of the others. A registered repository's config is never
// read: the ingest keeps its row.
func (c *check) compare(ctx context.Context, src *source, registered map[string]*store.ListTrackedReposRow) error {
	var (
		seen      []store.SeenRepo
		untracked []githubapp.Repository
	)
	for _, r := range src.repos {
		if row := registered[key(r.Owner, r.Name)]; row != nil {
			seen = append(seen, store.SeenRepo{ID: row.RepoID, Private: r.Private, Archived: r.Archived})
			continue
		}
		untracked = append(untracked, r)
	}
	changed, err := c.store.RecordSeen(ctx, c.started, seen, visibleAgainMessage)
	if err != nil {
		return err
	}
	c.reingest(ctx, changed)
	return c.probe(ctx, src, untracked)
}

// reingest asks for an ingest of each repository whose visibility changed. One
// that cannot be queued is logged and found again by the next check, since what
// was recorded about it stands.
func (c *check) reingest(ctx context.Context, changed []store.ListVisibilityChangesRow) {
	if c.enq == nil {
		return
	}
	for _, r := range changed {
		if err := c.enq.EnqueueIngest(ctx, &queue.IngestJob{
			InstallationID: r.InstallationID, Owner: r.Owner, Name: r.Name, Reason: "visibility",
		}); err != nil {
			slog.WarnContext(ctx, "could not queue the ingest of a repository whose visibility changed",
				"check", c.id, "repo", r.Owner+"/"+r.Name, "err", err)
		}
	}
}

// batch is one answered request for configs.
type batch struct {
	repos []githubapp.Repository
	files []githubapp.ConfigFile
	err   error
}

// probe reads the configs of repos, several requests at a time, and records
// what they say as the answers come in. The first error that stops the check
// cancels the requests still in flight.
func (c *check) probe(ctx context.Context, src *source, repos []githubapp.Repository) error {
	readCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs, results := make(chan []githubapp.Repository), make(chan batch)
	go func() {
		defer close(jobs)
		for chunk := range slices.Chunk(repos, githubapp.MaxConfigBatch) {
			select {
			case jobs <- chunk:
			case <-readCtx.Done():
				return
			}
		}
	}()
	var readers sync.WaitGroup
	for range parallelReads {
		readers.Go(func() {
			for chunk := range jobs {
				files, err := src.client.ReadConfigs(readCtx, chunk)
				results <- batch{repos: chunk, files: files, err: err}
			}
		})
	}
	go func() {
		readers.Wait()
		close(results)
	}()

	// Every result is received, whatever happened, so no reader is left behind.
	var stopped error
	for b := range results {
		if stopped != nil {
			continue
		}
		if err := c.recordBatch(ctx, src.id, &b); err != nil {
			stopped = err
			cancel()
		}
	}
	return stopped
}

func (c *check) recordBatch(ctx context.Context, installationID int64, b *batch) error {
	if b.err != nil && stops(ctx, b.err) {
		return b.err
	}
	for i := range b.repos {
		repo := &b.repos[i]
		file := githubapp.ConfigFile{Err: b.err}
		if b.err == nil {
			file = b.files[i]
		}
		if err := c.recordConfig(ctx, installationID, repo, &file); err != nil {
			return err
		}
	}
	return c.progress(ctx, false)
}

// recordConfig judges one repository's config and writes its row. A config that
// could not be read changes nothing.
func (c *check) recordConfig(
	ctx context.Context, installationID int64, repo *githubapp.Repository, file *githubapp.ConfigFile,
) error {
	c.counts.Probed++
	if file.Err != nil {
		if stops(ctx, file.Err) {
			return file.Err
		}
		c.counts.Errors++
		slog.WarnContext(ctx, "could not read a repository's docz config",
			"check", c.id, "repo", repo.Owner+"/"+repo.Name, "err", file.Err)
		return nil
	}
	if file.SHA == "" {
		return c.store.DropChecked(ctx, c.started, repo.Owner, repo.Name)
	}

	c.counts.WithConfig++
	found := &store.CheckedRepo{
		IngestOutcome: store.IngestOutcome{
			InstallationID: installationID,
			Owner:          repo.Owner,
			Name:           repo.Name,
			State:          store.IngestNotIngested,
			Reason:         store.ReasonNeverIngested,
			Message:        neverIngestedMessage,
			Config:         &store.ConfigFacts{SHA: file.SHA, Private: repo.Private},
		},
		Archived: repo.Archived,
	}
	cfg, warnings, err := ingest.CheckConfig(file.Content, repo.Private)
	found.Config.Warnings = warnings
	if err != nil {
		var refused *ingest.ConfigError
		if !errors.As(err, &refused) {
			return fmt.Errorf("check config of %s/%s: %w", repo.Owner, repo.Name, err)
		}
		found.State, found.Reason, found.Message = store.IngestInvalidConfig, store.IngestReason(refused.Code), refused.Message
	} else {
		found.Config.PublicRead = slices.Contains(cfg.Access.Scopes, doczcfg.ScopePublicRead)
	}
	return c.store.RecordChecked(ctx, c.started, found)
}

// progress writes the counts, at most once a second unless forced.
func (c *check) progress(ctx context.Context, force bool) error {
	now := c.now()
	if !force && now.Sub(c.lastWrite) < progressEvery {
		return nil
	}
	c.lastWrite = now
	return c.store.UpdateCheck(ctx, c.id, c.counts)
}
