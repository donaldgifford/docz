package store

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// IngestState is where a repository's ingest stands (DESIGN-0031 §3). It says
// what happened last, not whether the repository is served: a registered one
// whose latest ingest failed still serves the one before.
type IngestState string

// The states, as the admin API reports them.
const (
	IngestNotIngested   IngestState = "not_ingested"
	IngestInvalidConfig IngestState = "invalid_config"
	IngestQueued        IngestState = "queued"
	IngestRunning       IngestState = "running"
	IngestIngested      IngestState = "ingested"
	IngestFailed        IngestState = "failed"
	IngestNotVisible    IngestState = "not_visible"
)

// IngestReason is the code behind a state that needs attention. The
// invalid_config reasons are queue.ConfigCode's.
type IngestReason string

// The reasons that do not come from the config itself.
const (
	ReasonNeverIngested     IngestReason = "never_ingested"
	ReasonConfigMissing     IngestReason = "config_missing"
	ReasonGitHubDenied      IngestReason = "github_denied"
	ReasonGitHubUnavailable IngestReason = "github_unavailable"
	ReasonRepoTooLarge      IngestReason = "repo_too_large"
	ReasonInternal          IngestReason = "internal"
	ReasonRemoved           IngestReason = "removed"
	ReasonUnreachable       IngestReason = "unreachable"
	ReasonVisibleAgain      IngestReason = "visible_again"
)

// ConfigFacts is what reading a repository's .docz.yaml showed, whether or not
// the config was then accepted.
type ConfigFacts struct {
	SHA        string // the file's git blob sha
	Private    bool   // GitHub's visibility
	PublicRead bool   // access.scopes holds public:read
	Warnings   []string
}

// IngestOutcome is one repository's ingest at one moment. Config is nil when
// the attempt never read the config.
type IngestOutcome struct {
	InstallationID int64
	Owner, Name    string
	State          IngestState
	Reason         IngestReason
	Message        string
	Config         *ConfigFacts
	// IfPrivatized, when set, hides the repository if Config says it is private
	// and it was last recorded as public, and is then put before Message. It is
	// for an attempt whose config names nobody who may read it (INV-0042).
	IfPrivatized string
}

// RecordIngest writes where a repository's ingest stands. Without config facts
// it writes only a repository that is already tracked or registered, so one
// without a docz config never appears.
func (s *Store) RecordIngest(ctx context.Context, o *IngestOutcome) error {
	params := UpsertRepoIngestParams{
		Owner:          o.Owner,
		Name:           o.Name,
		InstallationID: o.InstallationID,
		State:          string(o.State),
		Reason:         string(o.Reason),
		Message:        clip(o.Message),
	}
	c := o.Config
	if c != nil {
		params.Warnings = jsonStringsOrNull(c.Warnings)
		if params.Warnings == nil {
			params.Warnings = []byte("[]")
		}
		params.Private = pgtype.Bool{Bool: c.Private, Valid: true}
		params.PublicRead = pgtype.Bool{Bool: c.PublicRead, Valid: true}
		params.Visible = pgtype.Bool{Bool: true, Valid: true}
		params.ConfigSha = pgtype.Text{String: c.SHA, Valid: true}
	}
	err := s.inTx(ctx, func(q *Queries) error {
		if o.IfPrivatized != "" && c != nil && c.Private {
			hidden, err := q.HidePrivatizedRepo(ctx, HidePrivatizedRepoParams{Owner: o.Owner, Name: o.Name})
			if err != nil {
				return err
			}
			if hidden > 0 {
				params.Message = clip(o.IfPrivatized + "\n\n" + o.Message)
			}
		}
		return q.UpsertRepoIngest(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("record ingest of %s/%s: %w", o.Owner, o.Name, err)
	}
	return nil
}

// ForgetIngest drops the row of a repository that was never ingested. A
// registered one keeps its row, whatever the caller believed.
func (s *Store) ForgetIngest(ctx context.Context, owner, name string) error {
	params := DeleteUnregisteredIngestParams{Owner: owner, Name: name}
	if _, err := s.q.DeleteUnregisteredIngest(ctx, params); err != nil {
		return fmt.Errorf("forget ingest of %s/%s: %w", owner, name, err)
	}
	return nil
}

// HideRepo hides a repository GitHub says is gone and records it as not
// visible. Its content stays. A repository that was never ingested has none, so
// its row goes instead. It reports whether there was one to hide.
func (s *Store) HideRepo(
	ctx context.Context, owner, name string, reason IngestReason, message string,
) (hidden bool, err error) {
	err = s.inTx(ctx, func(q *Queries) error {
		ids, err := q.HideRepoByOwnerName(ctx, HideRepoByOwnerNameParams{Owner: owner, Name: name})
		if err != nil {
			return err
		}
		hidden = len(ids) > 0
		if !hidden {
			_, err = q.DeleteUnregisteredIngest(ctx, DeleteUnregisteredIngestParams{Owner: owner, Name: name})
			return err
		}
		return q.MarkReposNotVisible(ctx, MarkReposNotVisibleParams{
			Ids: ids, Reason: string(reason), Message: message,
		})
	})
	if err != nil {
		return false, fmt.Errorf("hide repo %s/%s: %w", owner, name, err)
	}
	return hidden, nil
}

// HideInstallation hides every repository of an installation, as HideRepo does
// for one, and returns how many. The installation's row stays: deleting it
// would delete its repositories.
func (s *Store) HideInstallation(
	ctx context.Context, installationID int64, reason IngestReason, message string,
) (hidden int, err error) {
	err = s.inTx(ctx, func(q *Queries) error {
		ids, err := q.HideReposByInstallation(ctx, installationID)
		if err != nil {
			return err
		}
		hidden = len(ids)
		if err := q.MarkReposNotVisible(ctx, MarkReposNotVisibleParams{
			Ids: ids, Reason: string(reason), Message: message,
		}); err != nil {
			return err
		}
		_, err = q.DeleteUnregisteredIngestsByInstallation(ctx, installationID)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("hide repos of installation %d: %w", installationID, err)
	}
	return hidden, nil
}

// ListHiddenRepoIDs returns the repositories hidden from readers. Search asks
// it on every query, because the caller's allowed set may be older than a
// repository's hiding.
func (s *Store) ListHiddenRepoIDs(ctx context.Context) ([]int64, error) {
	ids, err := s.q.ListHiddenRepoIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list hidden repo ids: %w", err)
	}
	return ids, nil
}

// ListTrackedRepos returns every repository with a docz config that docz-api
// knows of, ingested or not, hidden ones included. It is for admins only.
func (s *Store) ListTrackedRepos(ctx context.Context) ([]ListTrackedReposRow, error) {
	rows, err := s.q.ListTrackedRepos(ctx, ListTrackedReposParams{})
	if err != nil {
		return nil, fmt.Errorf("list tracked repos: %w", err)
	}
	return rows, nil
}

// GetTrackedRepo returns one of the repositories ListTrackedRepos lists, or
// ErrNotFound.
func (s *Store) GetTrackedRepo(ctx context.Context, owner, name string) (ListTrackedReposRow, error) {
	rows, err := s.q.ListTrackedRepos(ctx, ListTrackedReposParams{Owner: textOrNull(owner), Name: textOrNull(name)})
	if err != nil {
		return ListTrackedReposRow{}, fmt.Errorf("get tracked repo %s/%s: %w", owner, name, err)
	}
	if len(rows) == 0 {
		return ListTrackedReposRow{}, ErrNotFound
	}
	return rows[0], nil
}

// QueuedIngest is a repository marked as queued, and what the mark replaced.
type QueuedIngest struct {
	InstallationID int64
	Owner, Name    string

	was    ListTrackedReposRow
	marked pgtype.Timestamptz // not valid when nothing was replaced
}

// QueueIngest marks a tracked repository as queued, before its job is enqueued:
// afterwards, the mark could land on top of what the job wrote. It returns
// ErrNotFound for a repository docz-api does not track. One whose ingest is
// waiting or running is left as it is.
func (s *Store) QueueIngest(ctx context.Context, owner, name string) (*QueuedIngest, error) {
	was, err := s.GetTrackedRepo(ctx, owner, name)
	if err != nil {
		return nil, err
	}
	q := &QueuedIngest{InstallationID: was.InstallationID, Owner: owner, Name: name, was: was}
	q.marked, err = s.q.MarkIngestQueued(ctx, MarkIngestQueuedParams{
		Owner: owner, Name: name, InstallationID: was.InstallationID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("queue ingest of %s/%s: %w", owner, name, err)
	}
	return q, nil
}

// UnqueueIngest puts back the state QueueIngest replaced, for a job that could
// not be enqueued.
func (s *Store) UnqueueIngest(ctx context.Context, q *QueuedIngest) error {
	if !q.marked.Valid {
		return nil
	}
	if err := s.q.UnmarkIngestQueued(ctx, UnmarkIngestQueuedParams{
		Owner: q.Owner, Name: q.Name, MarkedAt: q.marked,
		State: q.was.State, Reason: q.was.Reason, Message: q.was.Message,
	}); err != nil {
		return fmt.Errorf("unqueue ingest of %s/%s: %w", q.Owner, q.Name, err)
	}
	return nil
}

// ErrStillVisible is RemoveRepo's refusal: only a repository the GitHub App can
// no longer see may be removed.
var ErrStillVisible = errors.New("repository is not in the state not_visible")

// RemoveRepo deletes a repository the App can no longer see, with everything
// ingested from it, and returns its id so the caller can purge the search index:
// 0 when it was never ingested. The state is judged under a lock, in the
// transaction that deletes. It returns ErrNotFound for a repository docz-api
// does not track, and ErrStillVisible for one in any other state.
func (s *Store) RemoveRepo(ctx context.Context, owner, name string) (repoID int64, err error) {
	err = s.inTx(ctx, func(q *Queries) error {
		state, err := q.LockIngestState(ctx, LockIngestStateParams{Owner: owner, Name: name})
		if errors.Is(err, pgx.ErrNoRows) {
			// A registered repository without a row of its own reads as ingested.
			if _, err := q.GetRepoByOwnerName(ctx, GetRepoByOwnerNameParams{Owner: owner, Name: name}); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrNotFound
				}
				return err
			}
			return ErrStillVisible
		}
		if err != nil {
			return err
		}
		if IngestState(state) != IngestNotVisible {
			return ErrStillVisible
		}
		repoID, err = q.DeleteRepoByOwnerName(ctx, DeleteRepoByOwnerNameParams{Owner: owner, Name: name})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return q.DeleteRepoIngest(ctx, DeleteRepoIngestParams{Owner: owner, Name: name})
	})
	if err != nil {
		return 0, fmt.Errorf("remove repo %s/%s: %w", owner, name, err)
	}
	return repoID, nil
}

// maxMessage bounds a recorded message. One from a config can quote the file it
// came from.
const maxMessage = 2 << 10

// clip shortens a message to at most maxMessage bytes without splitting a
// character.
func clip(s string) string {
	if len(s) <= maxMessage {
		return s
	}
	const ellipsis = "…"
	cut := maxMessage - len(ellipsis)
	for !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + ellipsis
}

// inTx runs fn in a transaction, committed when fn returns nil.
func (s *Store) inTx(ctx context.Context, fn func(*Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	if err := fn(s.q.WithTx(tx)); err != nil {
		if rerr := tx.Rollback(ctx); rerr != nil && !errors.Is(rerr, pgx.ErrTxClosed) {
			return errors.Join(err, fmt.Errorf("rollback tx: %w", rerr))
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
