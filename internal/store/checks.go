package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// CheckStatus is how a check for missed repositories stands or ended.
type CheckStatus string

// The statuses. A partial check found what it could: part of GitHub's answer
// was missing.
const (
	CheckRunning   CheckStatus = "running"
	CheckSucceeded CheckStatus = "succeeded"
	CheckPartial   CheckStatus = "partial"
	CheckFailed    CheckStatus = "failed"
)

// CheckCounts is a check's progress, and its result once it has finished.
type CheckCounts struct {
	Visible    int // repositories the App can see
	Registered int // repositories docz-api serves or hides
	Probed     int // unregistered ones whose config was looked for
	WithConfig int // of those, the ones that have one
	Errors     int // of those, the ones that could not be read
}

// CheckedRepo is what a check found in a repository docz-api does not serve.
type CheckedRepo struct {
	IngestOutcome // Config is required

	Archived bool
}

// SeenRepo is a registered repository a check saw.
type SeenRepo struct {
	ID                int64
	Private, Archived bool
}

// StartCheck records a new check and returns it, or returns the unfinished one
// with started false. A check left behind by a process that died is failed
// first, and the oldest rows are pruned.
func (s *Store) StartCheck(ctx context.Context, requestedBy string) (check RepoCheck, started bool, err error) {
	err = s.inTx(ctx, func(q *Queries) error {
		if err := q.FailInterruptedChecks(ctx); err != nil {
			return err
		}
		check, err = q.InsertRepoCheck(ctx, requestedBy)
		if errors.Is(err, pgx.ErrNoRows) {
			check, err = q.GetUnfinishedCheck(ctx)
			return err
		}
		if err != nil {
			return err
		}
		started = true
		return q.PruneRepoChecks(ctx)
	})
	if err != nil {
		return RepoCheck{}, false, fmt.Errorf("start check: %w", err)
	}
	return check, started, nil
}

// UnfinishedCheck returns the check waiting to run or running, or
// pgx.ErrNoRows.
func (s *Store) UnfinishedCheck(ctx context.Context) (RepoCheck, error) {
	check, err := s.q.GetUnfinishedCheck(ctx)
	if err != nil {
		return RepoCheck{}, fmt.Errorf("get unfinished check: %w", err)
	}
	return check, nil
}

// LatestCheck returns the newest check, or pgx.ErrNoRows before the first. One
// left behind by a process that died is failed first, so that nobody waits for
// it.
func (s *Store) LatestCheck(ctx context.Context) (RepoCheck, error) {
	if err := s.q.FailInterruptedChecks(ctx); err != nil {
		return RepoCheck{}, fmt.Errorf("fail interrupted checks: %w", err)
	}
	check, err := s.q.GetLatestCheck(ctx)
	if err != nil {
		return RepoCheck{}, fmt.Errorf("get latest check: %w", err)
	}
	return check, nil
}

// UpdateCheck writes a running check's progress.
func (s *Store) UpdateCheck(ctx context.Context, id int64, c CheckCounts) error {
	if err := s.q.UpdateRepoCheck(ctx, UpdateRepoCheckParams{
		ID: id, Visible: int32Of(c.Visible), Registered: int32Of(c.Registered),
		Probed: int32Of(c.Probed), WithConfig: int32Of(c.WithConfig), Errors: int32Of(c.Errors),
	}); err != nil {
		return fmt.Errorf("update check %d: %w", id, err)
	}
	return nil
}

// FinishCheck ends a check. One that has already ended keeps its first end.
func (s *Store) FinishCheck(ctx context.Context, id int64, status CheckStatus, message string, c CheckCounts) error {
	if err := s.q.FinishRepoCheck(ctx, FinishRepoCheckParams{
		ID: id, Status: string(status), Message: clip(message),
		Visible: int32Of(c.Visible), Registered: int32Of(c.Registered),
		Probed: int32Of(c.Probed), WithConfig: int32Of(c.WithConfig), Errors: int32Of(c.Errors),
	}); err != nil {
		return fmt.Errorf("finish check %d: %w", id, err)
	}
	return nil
}

// RecordChecked writes what the check that began at started found in an
// unregistered repository. It changes nothing when the repository was registered
// or its row was written since then, or while an ingest of it is in progress.
func (s *Store) RecordChecked(ctx context.Context, started time.Time, r *CheckedRepo) error {
	warnings := jsonStringsOrNull(r.Config.Warnings)
	if warnings == nil {
		warnings = []byte("[]")
	}
	if err := s.q.UpsertCheckedRepo(ctx, UpsertCheckedRepoParams{
		CheckStarted:   timestamptz(started),
		Owner:          r.Owner,
		Name:           r.Name,
		InstallationID: r.InstallationID,
		State:          string(r.State),
		Reason:         string(r.Reason),
		Message:        clip(r.Message),
		Warnings:       warnings,
		Private:        r.Config.Private,
		Archived:       r.Archived,
		PublicRead:     r.Config.PublicRead,
		ConfigSha:      r.Config.SHA,
	}); err != nil {
		return fmt.Errorf("record checked repo %s/%s: %w", r.Owner, r.Name, err)
	}
	return nil
}

// DropChecked drops the row of an unregistered repository in which the check
// that began at started found no docz config, on RecordChecked's terms.
func (s *Store) DropChecked(ctx context.Context, started time.Time, owner, name string) error {
	if _, err := s.q.DropCheckedRepo(ctx, DropCheckedRepoParams{
		CheckStarted: timestamptz(started), Owner: owner, Name: name,
	}); err != nil {
		return fmt.Errorf("drop checked repo %s/%s: %w", owner, name, err)
	}
	return nil
}

// RecordSeen notes that a check saw registered repositories, which ends any
// doubt about them. One that is hidden stays hidden until its next ingest, and
// reads as not ingested with hiddenMessage. It returns the ones whose visibility
// on GitHub is not what was recorded. That record is left as it was, for the
// ingest each of them needs.
func (s *Store) RecordSeen(
	ctx context.Context, started time.Time, repos []SeenRepo, hiddenMessage string,
) ([]ListVisibilityChangesRow, error) {
	if len(repos) == 0 {
		return nil, nil
	}
	params := MarkReposSeenParams{CheckStarted: timestamptz(started), HiddenMessage: clip(hiddenMessage)}
	for _, r := range repos {
		params.Ids = append(params.Ids, r.ID)
		params.Private = append(params.Private, r.Private)
		params.Archived = append(params.Archived, r.Archived)
	}
	changed, err := s.q.ListVisibilityChanges(ctx, ListVisibilityChangesParams{
		Ids: params.Ids, Private: params.Private, CheckStarted: params.CheckStarted,
	})
	if err != nil {
		return nil, fmt.Errorf("compare the visibility of %d repos: %w", len(repos), err)
	}
	if err := s.q.MarkReposSeen(ctx, params); err != nil {
		return nil, fmt.Errorf("record %d repos as seen: %w", len(repos), err)
	}
	return changed, nil
}

// RecordMissing marks a registered repository the check that began at started
// could not see as not visible, still served. evidence says that this look
// counts towards hiding it. It returns when the first such look was, or the zero
// time when there has been none, or when an ingest since then knows better.
func (s *Store) RecordMissing(
	ctx context.Context, started time.Time, repoID int64, message string, evidence bool, now time.Time,
) (since time.Time, err error) {
	rows, err := s.q.MarkRepoMissing(ctx, MarkRepoMissingParams{
		CheckStarted: timestamptz(started), ID: repoID, Message: clip(message),
		Evidence: evidence, SeenAt: timestamptz(now),
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("record repo %d as missing: %w", repoID, err)
	}
	if len(rows) == 0 || !rows[0].Valid {
		return time.Time{}, nil
	}
	return rows[0].Time, nil
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// int32Of narrows a count for an INTEGER column.
func int32Of(n int) int32 {
	return int32(min(max(n, 0), math.MaxInt32)) //nolint:gosec // bounded just here.
}
