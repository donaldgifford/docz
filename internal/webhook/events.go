package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/google/go-github/v88/github"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/queue"
	"github.com/donaldgifford/docz/v2/internal/store"
)

// route dispatches a parsed webhook payload to its event handler. Unhandled
// event types (ping, and anything the app is not subscribed to) are accepted
// and ignored.
func (h *Handler) route(ctx context.Context, payload any) error {
	switch ev := payload.(type) {
	case *github.InstallationEvent:
		return h.handleInstallation(ctx, ev)
	case *github.InstallationRepositoriesEvent:
		return h.handleInstallationRepos(ctx, ev)
	case *github.PushEvent:
		return h.handlePush(ctx, ev)
	case *github.RepositoryEvent:
		return h.handleRepository(ctx, ev)
	case *github.ReleaseEvent:
		logRelease(ev)
		return nil
	default:
		slog.Debug("ignoring unhandled webhook event", "type", fmt.Sprintf("%T", payload))
		return nil
	}
}

// handleInstallation onboards an installation on "created" (upsert the
// installation, enqueue an ingest per granted repo) and hides its repositories on
// "deleted". Other actions (suspend/unsuspend/new_permissions_accepted) are
// logged and ignored.
func (h *Handler) handleInstallation(ctx context.Context, ev *github.InstallationEvent) error {
	inst := ev.GetInstallation()
	switch action := ev.GetAction(); action {
	case "created":
		if err := h.store.UpsertInstallation(ctx, installationInput(inst)); err != nil {
			return fmt.Errorf("upsert installation %d: %w", inst.GetID(), err)
		}
		return h.enqueueRepos(ctx, inst.GetID(), ev.Repositories, "onboard")
	case "deleted":
		return h.offboardInstallation(ctx, inst.GetID())
	default:
		slog.Debug("ignoring installation action", "action", action, "installation", inst.GetID())
		return nil
	}
}

// handleInstallationRepos onboards repos added to an existing installation and
// hides repos removed from it.
func (h *Handler) handleInstallationRepos(ctx context.Context, ev *github.InstallationRepositoriesEvent) error {
	inst := ev.GetInstallation()
	switch action := ev.GetAction(); action {
	case "added":
		// The installation row should already exist, but upsert defensively so a
		// missed installation event cannot leave the enqueued ingest without its
		// required foreign key.
		if err := h.store.UpsertInstallation(ctx, installationInput(inst)); err != nil {
			return fmt.Errorf("upsert installation %d: %w", inst.GetID(), err)
		}
		return h.enqueueRepos(ctx, inst.GetID(), ev.RepositoriesAdded, "repo_added")
	case "removed":
		return h.offboardRepos(ctx, ev.RepositoriesRemoved)
	default:
		slog.Debug("ignoring installation_repositories action", "action", action)
		return nil
	}
}

// handleRepository re-ingests a registered repository that was made private or
// public, so that who may read it is judged again (INV-0043). An App gets this
// event only if it subscribes to it; without it, the next ingest or check finds
// the same.
func (h *Handler) handleRepository(ctx context.Context, ev *github.RepositoryEvent) error {
	action := ev.GetAction()
	if action != "privatized" && action != "publicized" {
		slog.DebugContext(ctx, "ignoring repository action", "action", action)
		return nil
	}
	owner, name := ev.GetRepo().GetOwner().GetLogin(), ev.GetRepo().GetName()
	repo, err := h.store.GetRepo(ctx, owner, name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get repo %s/%s: %w", owner, name, err)
	}
	if err := h.enq.EnqueueIngest(ctx, &queue.IngestJob{
		InstallationID: repo.InstallationID, Owner: owner, Name: name, Reason: "visibility",
	}); err != nil {
		return fmt.Errorf("enqueue ingest for %s/%s: %w", owner, name, err)
	}
	return nil
}

// handlePush enqueues a re-ingest when a push targets the default branch and
// touches docz content. It looks the repo up to learn its docs_dir; a push for
// a repo that is not registered goes to handleUnknownPush.
func (h *Handler) handlePush(ctx context.Context, ev *github.PushEvent) error {
	owner := ev.GetRepo().GetOwner().GetLogin()
	name := ev.GetRepo().GetName()

	repo, err := h.store.GetRepo(ctx, owner, name)
	if errors.Is(err, pgx.ErrNoRows) {
		return h.handleUnknownPush(ctx, ev, owner, name)
	}
	if err != nil {
		return fmt.Errorf("get repo %s/%s: %w", owner, name, err)
	}

	if !shouldIngest(ev, repo.DocsDir, watchedFiles(&repo)) {
		slog.Debug("push not relevant to docz; skipping", "repo", owner+"/"+name, "ref", ev.GetRef())
		return nil
	}

	// A full re-ingest through the queue re-fetches HEAD and reconciles the whole
	// repo: the content-hash gate keeps unchanged docs cheap and the reconcile
	// deletes docs absent from the new HEAD. Narrowing blob fetches to the push's
	// changed paths is a possible future optimization, not needed at homelab scale.
	err = h.enq.EnqueueIngest(ctx, &queue.IngestJob{
		InstallationID: ev.GetInstallation().GetID(),
		Owner:          owner,
		Name:           name,
		Reason:         "push",
	})
	if err != nil {
		return fmt.Errorf("enqueue ingest for %s/%s: %w", owner, name, err)
	}
	return nil
}

// handleUnknownPush ingests a repository that has no row yet when the push
// brings its manifest (INV-0041). GitHub reports an added repository once, so
// one that was empty or had no .docz.yaml at that moment is only ever seen
// again here. Any other push is skipped: without a manifest there is nothing
// to ingest.
func (h *Handler) handleUnknownPush(ctx context.Context, ev *github.PushEvent, owner, name string) error {
	if !addsManifest(ev) {
		slog.DebugContext(ctx, "push for unknown repo without a manifest change; skipping",
			"repo", owner+"/"+name, "ref", ev.GetRef())
		return nil
	}

	// repos.installation_id is a foreign key, and a push can be the first event
	// a new database sees for an installation.
	installationID := ev.GetInstallation().GetID()
	accountType := ev.GetRepo().GetOwner().GetType()
	if accountType == "" {
		accountType = "Organization"
	}
	if err := h.store.EnsureInstallation(ctx, store.InstallationInput{
		ID:           installationID,
		AccountLogin: owner,
		AccountType:  accountType,
	}); err != nil {
		return fmt.Errorf("ensure installation %d: %w", installationID, err)
	}

	if err := h.enq.EnqueueIngest(ctx, &queue.IngestJob{
		InstallationID: installationID,
		Owner:          owner,
		Name:           name,
		Reason:         "push_unknown",
	}); err != nil {
		return fmt.Errorf("enqueue ingest for %s/%s: %w", owner, name, err)
	}
	return nil
}

// The messages the ingest page shows for a repository a webhook hid.
const (
	uninstalledMessage = "The docz GitHub App was uninstalled from this account. " +
		"docz hides this repository from readers and keeps its last ingest."
	removedMessage = "This repository was removed from the docz GitHub App. " +
		"docz hides it from readers and keeps its last ingest."
)

// offboardInstallation hides every repository of an installation from readers.
// Nothing is deleted: that takes an admin (DESIGN-0031 §5). The installation's
// row stays too, since deleting it would delete its repositories.
func (h *Handler) offboardInstallation(ctx context.Context, installationID int64) error {
	hidden, err := h.store.HideInstallation(ctx, installationID, store.ReasonRemoved, uninstalledMessage)
	if err != nil {
		return fmt.Errorf("offboard installation %d: %w", installationID, err)
	}
	slog.InfoContext(ctx, "app uninstalled; its repositories are hidden",
		"installation", installationID, "repos", hidden)
	return nil
}

// offboardRepos hides each removed repository from readers and keeps its
// content. One that was never ingested is a no-op.
func (h *Handler) offboardRepos(ctx context.Context, repos []*github.Repository) error {
	for _, repo := range repos {
		owner, name, ok := ownerName(repo)
		if !ok {
			slog.Warn("skipping repo with unparseable full name", "full_name", repo.GetFullName())
			continue
		}
		hidden, err := h.store.HideRepo(ctx, owner, name, store.ReasonRemoved, removedMessage)
		if err != nil {
			return fmt.Errorf("offboard repo %s/%s: %w", owner, name, err)
		}
		slog.InfoContext(ctx, "repository removed from the app",
			"repo", owner+"/"+name, "hidden", hidden)
	}
	return nil
}

// enqueueRepos enqueues an ingest job for each repo, tagging it with reason for
// log correlation. Repos with an unparseable full name are skipped with a
// warning rather than failing the whole batch.
func (h *Handler) enqueueRepos(
	ctx context.Context, installationID int64, repos []*github.Repository, reason string,
) error {
	for _, repo := range repos {
		owner, name, ok := ownerName(repo)
		if !ok {
			slog.Warn("skipping repo with unparseable full name", "full_name", repo.GetFullName())
			continue
		}
		if err := h.enq.EnqueueIngest(ctx, &queue.IngestJob{
			InstallationID: installationID,
			Owner:          owner,
			Name:           name,
			Reason:         reason,
		}); err != nil {
			return fmt.Errorf("enqueue ingest for %s/%s: %w", owner, name, err)
		}
	}
	return nil
}

// logRelease records a release event and takes no other action. Release/tag
// snapshots (the versions feature) are deferred (DESIGN-0001 Open Question 12);
// keeping the subscription wired lets the feature light up without re-plumbing.
func logRelease(ev *github.ReleaseEvent) {
	slog.Info("release event received (versions feature deferred; no action)",
		"repo", ev.GetRepo().GetFullName(),
		"action", ev.GetAction(),
		"tag", ev.GetRelease().GetTagName())
}

// onDefaultBranch reports whether a push targets the repo's default branch.
func onDefaultBranch(ev *github.PushEvent) bool {
	return ev.GetRef() == "refs/heads/"+ev.GetRepo().GetDefaultBranch()
}

// addsManifest reports whether a push puts a root .docz.yaml on the default
// branch: some commit in it adds or modifies the file. A removal does not count.
func addsManifest(ev *github.PushEvent) bool {
	return onDefaultBranch(ev) && slices.ContainsFunc(ev.Commits, func(c *github.HeadCommit) bool {
		return slices.Contains(c.Added, doczConfigFile) || slices.Contains(c.Modified, doczConfigFile)
	})
}

// shouldIngest reports whether a push warrants a re-ingest: it must target the
// repo's default branch and touch either .docz.yaml, a path under docsDir, or
// one of the watched exact paths. The changed-path set is the union of
// added/modified/removed across every commit in the push, not just the head
// commit (which would miss files from intermediate commits in a multi-commit
// or force push).
//
// watched is the repo row's set of files served from outside docsDir (the
// resolved changelog, the api landing page, api additional docs) — without the
// exact-path match a push touching only one of them would leave its served
// copy stale.
func shouldIngest(ev *github.PushEvent, docsDir string, watched []string) bool {
	if !onDefaultBranch(ev) {
		return false
	}
	prefix := docsDir + "/"
	for _, c := range ev.Commits {
		// Added/Modified/Removed together are the commit's changed paths; scan
		// them without materializing a union, returning on the first match.
		for _, set := range [][]string{c.Added, c.Modified, c.Removed} {
			for _, p := range set {
				if p == doczConfigFile || strings.HasPrefix(p, prefix) || slices.Contains(watched, p) {
					return true
				}
			}
		}
	}
	return false
}

// watchedFiles collects the repo row's exact-path push triggers: the resolved
// changelog file, the api landing page, and every api_additional_docs entry.
// All three columns are NULL until their features are opted into, and a NULL
// column contributes nothing — a repo that never opted in matches exactly as
// before.
func watchedFiles(repo *store.Repo) []string {
	var files []string
	for _, f := range []string{repo.ChangelogFile.String, repo.ApiLandingPage.String} {
		if f != "" {
			files = append(files, f)
		}
	}
	return append(files, jsonStrings(repo.ApiAdditionalDocs)...)
}

// jsonStrings decodes a JSONB string-array column, mapping NULL to nil. The
// column is written by ingest from a validated config, so malformed JSON is a
// bug, not caller input — warn and match nothing rather than fail the webhook.
func jsonStrings(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		slog.Warn("ignoring malformed JSON array column on repo row", "err", err)
		return nil
	}
	return out
}

// installationInput maps a GitHub installation to the store's boundary input.
func installationInput(inst *github.Installation) store.InstallationInput {
	acct := inst.GetAccount()
	return store.InstallationInput{
		ID:           inst.GetID(),
		AccountLogin: acct.GetLogin(),
		AccountType:  acct.GetType(),
	}
}

// ownerName splits a repo's "owner/name" full name. Installation event payloads
// carry full_name but not always a nested owner object, so full_name is the
// reliable source. ok is false when the full name is not "owner/name" shaped.
func ownerName(repo *github.Repository) (owner, name string, ok bool) {
	owner, name, found := strings.Cut(repo.GetFullName(), "/")
	return owner, name, found && owner != "" && name != ""
}
