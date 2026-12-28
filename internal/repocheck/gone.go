package repocheck

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/donaldgifford/docz/v2/internal/githubapp"
	"github.com/donaldgifford/docz/v2/internal/store"
)

// secondLook is how long after the first look a second one may hide a
// repository. A listing, or GitHub, can be wrong for a moment.
const secondLook = 10 * time.Minute

const (
	missingMessage = "The GitHub App can no longer see this repository: it was removed from the App, made private to it, " +
		"or deleted. docz still serves its last ingest. A check ten minutes from now or later that agrees will hide it."
	hiddenMessage = "The GitHub App can no longer see this repository. docz hides it from readers and keeps its last ingest."
)

// missing goes through what docz-api knows and the App did not list. An
// unregistered repository has nothing to keep, so its row goes. A registered one
// is asked about itself.
//
// Nothing is concluded about an installation that is suspended or whose listing
// failed. One the App is no longer installed on has no listing to fail.
func (c *check) missing(ctx context.Context, rows []store.ListTrackedReposRow) error {
	for i := range rows {
		row := &rows[i]
		if c.visible[key(row.Owner, row.Name)] {
			continue
		}
		if l, known := c.listings[row.InstallationID]; known && l != listingComplete {
			continue
		}
		var err error
		if row.Registered {
			err = c.look(ctx, row)
		} else {
			err = c.store.DropChecked(ctx, c.started, row.Owner, row.Name)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// look asks GitHub for one registered repository that was not in its
// installation's listing. Only a 404 counts towards hiding it, and only the
// second one, ten minutes or more after the first, hides it.
func (c *check) look(ctx context.Context, row *store.ListTrackedReposRow) error {
	if row.Hidden && row.State == string(store.IngestNotVisible) {
		return nil // nothing left to find out
	}

	label := row.Owner + "/" + row.Name
	client, err := c.open(row.InstallationID)
	if err != nil {
		return err
	}
	fullName, err := client.FindRepository(ctx, row.Owner, row.Name)
	switch {
	case err == nil && strings.EqualFold(fullName, label):
		// GitHub contradicts its own listing, so neither answer counts.
		slog.WarnContext(ctx, "github listed no such repository, and then found it", "check", c.id, "repo", label)
		return nil
	case err == nil:
		// It has another name now, which is reported and not held against it.
		_, err := c.store.RecordMissing(ctx, c.started, row.RepoID,
			"GitHub answers for this repository under another name: "+fullName+". docz still serves its last ingest "+
				"under the old one.", false, c.now())
		return err
	case !errors.Is(err, githubapp.ErrRepositoryNotFound):
		if stops(ctx, err) {
			return err
		}
		c.counts.Errors++
		slog.WarnContext(ctx, "could not ask github for a repository", "check", c.id, "repo", label, "err", err)
		return nil
	}

	now := c.now()
	since, err := c.store.RecordMissing(ctx, c.started, row.RepoID, missingMessage, true, now)
	if err != nil {
		return err
	}
	if since.IsZero() || now.Sub(since) < secondLook {
		return nil
	}
	if _, err := c.store.HideRepo(ctx, row.Owner, row.Name, store.ReasonUnreachable, hiddenMessage); err != nil {
		return err
	}
	slog.InfoContext(ctx, "hid a repository the app can no longer see",
		"check", c.id, "repo", label, "missing_since", since)
	return nil
}
