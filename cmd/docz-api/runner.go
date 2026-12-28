package main

import (
	"context"
	"fmt"

	"github.com/donaldgifford/docz/v2/internal/config"
	"github.com/donaldgifford/docz/v2/internal/export"
	"github.com/donaldgifford/docz/v2/internal/githubapp"
	"github.com/donaldgifford/docz/v2/internal/ingest"
	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/repocheck"
	"github.com/donaldgifford/docz/v2/internal/search"
	"github.com/donaldgifford/docz/v2/internal/store"
	"github.com/donaldgifford/docz/v2/pkg/export/confluence"
)

// ingestRunner adapts the ingest pipeline to queue.Ingestor. It builds a
// per-installation GitHub client for each job, so one worker serves every
// installation without being pinned to one at construction time. Building a
// client per job is cheap (ghinstallation caches the JWT) and jobs are
// infrequent (debounced, content-hash gated).
type ingestRunner struct {
	store   *store.Store
	indexer *search.Client
	github  config.GitHubConfig
	// exporter enqueues a Confluence export after each ingest; nil when the
	// server has no Atlassian credential.
	exporter ingest.Exporter
}

// *ingestRunner is the production queue.Ingestor.
var _ queue.Ingestor = (*ingestRunner)(nil)

// Run builds a GitHub client for installationID and runs one ingest of
// owner/name through the full fetch → parse → reconcile → index pipeline.
func (r *ingestRunner) Run(
	ctx context.Context, installationID int64, owner, name string,
) (queue.IngestResult, error) {
	ghClient, err := githubapp.NewClient(
		r.github.AppID,
		[]byte(r.github.PrivateKey.Reveal()),
		r.github.APIBase,
		installationID,
	)
	if err != nil {
		return queue.IngestResult{}, fmt.Errorf("build github client for installation %d: %w", installationID, err)
	}
	svc := ingest.NewService(r.store, ghClient, r.indexer)
	if r.exporter != nil {
		svc.WithExporter(r.exporter)
	}
	return svc.Run(ctx, installationID, owner, name)
}

// newWorker builds the worker that runs in-process alongside the HTTP server
// (single-binary ethos). It builds a per-installation GitHub client per job via
// ingestRunner. With a Confluence credential configured, each ingest enqueues an
// export and the same worker runs it over the one process-wide client.
func newWorker(
	cfg *config.Config, st *store.Store, searchClient *search.Client, queueClient *queue.Client,
	confluenceClient *confluence.HTTPClient,
) (*queue.Worker, error) {
	runner := &ingestRunner{store: st, indexer: searchClient, github: cfg.GitHub}
	var exporter queue.Exporter
	if confluenceClient != nil {
		runner.exporter = queueClient
		exporter = export.NewService(st, confluenceClient, &cfg.Confluence, version)
	}
	worker, err := queue.NewWorker(cfg.Store.RedisURL, workerConcurrency, runner, exporter)
	if err != nil {
		return nil, fmt.Errorf("building queue worker: %w", err)
	}
	checker, err := newChecker(st, &cfg.GitHub)
	if err != nil {
		return nil, err
	}
	if cfg.Repos.OnPrivate == config.RepoKeep {
		worker.KeepPrivatized()
	}
	return worker.WithOutcomes(st).WithChecker(checker.WithIngests(queueClient)), nil
}

// newChecker builds the service that looks for missed repositories. It runs only
// what an admin asked for: nothing here starts a check.
func newChecker(st *store.Store, cfg *config.GitHubConfig) (*repocheck.Service, error) {
	key := []byte(cfg.PrivateKey.Reveal())
	app, err := githubapp.NewApp(cfg.AppID, key, cfg.APIBase)
	if err != nil {
		return nil, fmt.Errorf("build github app client: %w", err)
	}
	return repocheck.NewService(st, app, func(installationID int64) (repocheck.Installation, error) {
		return githubapp.NewClient(cfg.AppID, key, cfg.APIBase, installationID)
	}), nil
}
