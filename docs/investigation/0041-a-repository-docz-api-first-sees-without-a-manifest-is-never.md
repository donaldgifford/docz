---
id: INV-0041
title: "A repository docz-api first sees without a manifest is never ingested"
status: In Progress
author: Donald Gifford
created: 2026-12-24
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0041: A repository docz-api first sees without a manifest is never ingested

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
- [Environment](#environment)
- [Findings](#findings)
  - [1. The issue's cause is correct](#1-the-issues-cause-is-correct)
  - [2. A repository that adds docz later is stranded the same way](#2-a-repository-that-adds-docz-later-is-stranded-the-same-way)
  - [3. Almost every skipped push is from a repository that uses docz](#3-almost-every-skipped-push-is-from-a-repository-that-uses-docz)
  - [4. The load from ingesting on push would be small](#4-the-load-from-ingesting-on-push-would-be-small)
  - [5. The archived task does not block a new one](#5-the-archived-task-does-not-block-a-new-one)
  - [6. Retries sometimes save an empty repository, by luck](#6-retries-sometimes-save-an-empty-repository-by-luck)
  - [7. Both expected states can be recognised](#7-both-expected-states-can-be-recognised)
  - [8. The design covered this and the implementation dropped it](#8-the-design-covered-this-and-the-implementation-dropped-it)
  - [9. A push must also make sure of the installation row](#9-a-push-must-also-make-sure-of-the-installation-row)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
- [Open Questions](#open-questions)
  - [1. Should every installed repository with a manifest be registered?](#1-should-every-installed-repository-with-a-manifest-be-registered)
  - [2. Which pushes from an unknown repository enqueue an ingest?](#2-which-pushes-from-an-unknown-repository-enqueue-an-ingest)
  - [3. How do repositories that are never pushed to again come in?](#3-how-do-repositories-that-are-never-pushed-to-again-come-in)
  - [4. How should an empty repository's first ingest end?](#4-how-should-an-empty-repositorys-first-ingest-end)
  - [5. Should an unconfigured repository be recorded, as designed?](#5-should-an-unconfigured-repository-be-recorded-as-designed)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

Issue #262 reports that `donaldgifford/blood-vmm`, empty when the GitHub
App first saw it, never reached docz, and that every later push was
skipped.

1. Is the issue's cause right?
2. Is it only empty repositories, or any repository docz-api could not
   ingest the first time it saw it?
3. How many repositories does it affect, and are the skipped pushes
   noise from repositories that do not use docz?
4. What is the smallest change that gets a repository in once its
   default branch has a valid `.docz.yaml`, with no manual step?

<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

The issue is right about the path, and the empty repository is one case
of a wider fault: `installation_repositories` is the only event that
brings a repository in, it arrives once, and `handlePush` assumes it
succeeded. If so, a repository that gains its `.docz.yaml` after that
event is stranded the same way. The issue expects most of the skipped
pushes to come from repositories without docz.

<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

On docz-api 2.8.1 the first ingest of `blood-vmm` failed with GitHub's
`409 Git Repository is empty`, ran out of retries in ten minutes, and
the push that added its `.docz.yaml` 36 minutes later was dropped.
Creating a repository first and running `docz init` later is an ordinary
way to start one.

**Triggered by:** issue #262

<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

1. Read the path a repository takes in: `internal/webhook/events.go`,
   `internal/queue`, `internal/ingest`, and `internal/githubapp`, and
   compare it with DESIGN-0008.
2. Read the running docz-api's own logs: the pod's (seven days) and
   Loki's (30 days). Nothing in the deployment was changed, and
   `blood-vmm` was not onboarded, so it is still a live test case.
3. For each repository whose pushes were skipped, ask GitHub whether it
   has a root `.docz.yaml` now and when that file was first committed.
4. Run the integration test that covers re-enqueueing over an archived
   task, which the issue describes from reading only.
5. Call `Client.Fetch` against a fake GitHub that answers 409, to see
   whether the error can be recognised by type.

No code was changed. Private repositories are counted here, not named.

<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

| Component | Version / Value |
| --------- | --------------- |
| Code read | `main` at `3f67fa3` |
| Deployment | docz-api 2.8.1, up 74 days; `AUTH_PROVIDERS=keycloak` |
| Pod logs | 2026-12-17 14:16 to 2026-12-24 UTC |
| Loki logs | from 2026-11-24 UTC; nothing older is kept |
| Ingest queue | `maxRetry` 5, about ten minutes from first to last attempt |

<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

### 1. The issue's cause is correct

The logs match the issue's timeline. A repository gets its `repos` row
in one place, `ReconcileRepo`, at the end of a successful ingest. Until
then `handlePush` gets `pgx.ErrNoRows`, logs
`push for unknown repo; skipping until onboarded`, and returns before it
looks at the branch or the changed files. Its comment says "the onboard
ingest will catch HEAD", which is only true while that job still has
retries left.

An ingest is enqueued in four places: `installation` created,
`installation_repositories` added, a push to a repository already in
`repos`, and the `-onboard` flag. For a repository whose first ingest
failed for good, only the flag is left, or removing the repository from
the App and adding it again.

### 2. A repository that adds docz later is stranded the same way

The issue lists this as related and not tested. It happens:

- `Client.Fetch` returns a plain error, `<repo> has no .docz.yaml at
  HEAD`, when the manifest is missing. It is retried five times and then
  archived, exactly as the 409 is. On 2026-12-02 a repository with no
  manifest did this in the running deployment.
- One private repository, created in 2025, committed its first
  `.docz.yaml` on 2026-12-20 at 17:13 UTC. Its next push was skipped at
  17:20, as were the nine after it.

So the trigger is not "empty". It is **no `.docz.yaml` within about ten
minutes of the App first seeing the repository**.

### 3. Almost every skipped push is from a repository that uses docz

The issue counted 287 skipped pushes in seven days and was wary of the
load from repositories without docz. The pod's logs hold 291, from 24
repositories:

| Has a root `.docz.yaml` today | Repositories |
| --- | --- |
| Yes | 22 |
| No (test fixtures) | 2 |

All 291 are for repositories with no row, so **22 docz repositories are
missing from this registry**, against 7 it lists to a signed-in client.
Eight of the 22 are private, and seven of
those have no `access:` block (question 1).

- 17 of the 22 committed their manifest before this deployment existed.
  GitHub does not resend installation events, so a new database starts
  with none of the repositories already installed. That is the likely
  reason for these 17, but it is not proven: their first contact is
  older than the logs.
- The other five committed it after. `blood-vmm` and the repository in
  finding 2 are two of them.

This makes the line's level misleading too. It is logged at Info as a
routine skip, and it has been reporting missing repositories all along.

### 4. The load from ingesting on push would be small

- Of 119 of these pushes that GitHub's events API still returned, 30
  were to the default branch. At that rate 291 pushes a week is about 73
  that matter, or ten a day.
- `Fetch` on a repository without a manifest makes three API requests
  (repository, ref, tree) and stops. An installation's limit is at least
  5,000 an hour.
- The five-second debounce and the per-repository task id already fold a
  burst of pushes into one job.

What would be noisy is the failure path: today a missing manifest costs
six attempts, six ERROR lines, and a `Retry exhausted` warning. Enqueueing
on push without changing that would repeat all of it on every push.

### 5. The archived task does not block a new one

The issue's reading of `resolveTaskIDConflict` is right.
`TestReingestAfterArchivedRun` passes against a real Redis, and it has
happened in production: on 2026-12-11 `donaldgifford/lore` was re-added
an hour after its first ingest ran out, and the log reads
`cleared a finished ingest task and re-enqueued`,
`cleared_state=archived`.

### 6. Retries sometimes save an empty repository, by luck

`lore` was empty both times it was added. The first time, all six
attempts failed. The second time went:

| 2026-12-11 UTC | Event |
| --- | --- |
| 16:46:40 | Enqueued, `repo_added` |
| 16:46:46 | First attempt fails |
| 16:46:54 | Push arrives and is skipped as unknown |
| 16:47:27 | Second attempt succeeds |

It is in the registry because the push landed between two retries. So
retries cannot be dropped for the 409 on their own: that would strand
the common "create, then push" sequence. They can go once the push
itself enqueues.

One gap would remain, and `EnqueueIngest` already documents it: a
trigger that arrives while the job is active is dropped. Attempts on an
empty repository took about a second, so it is narrow.

### 7. Both expected states can be recognised

The 409 survives `Fetch`'s wrapping: `errors.As` finds a
`*github.ErrorResponse` with status 409. The missing manifest has no
type, only a message, and needs a sentinel. The worker treats every
ingest error alike apart from a malformed payload, so it needs to be
told that these two are not failures.

### 8. The design covered this and the implementation dropped it

DESIGN-0008 ("Onboarding") says docz-api checks each repository for a
`.docz.yaml`, and that one without it "is recorded but marked
unconfigured (no docz manifest) and skipped". The build history for
Phase 5 records the departure: detection was "left to the ingest
worker", with "no pre-check / `configured` flag". Nothing replaced what
the record was for, which is knowing the repository when a push comes.
The skip is also pinned by a test, the "unknown repo" case of
`TestServeHTTPPushSkips`.

### 9. A push must also make sure of the installation row

`repos.installation_id` is a foreign key, and only the installation
events and `-onboard` write `installations`. On a new database a push
can be the first event for an installation, so enqueueing alone would
fail at the reconcile. `handleInstallationRepos` already upserts the row
defensively for this reason. A push payload carries the installation's
id but not its account, so the account comes from the repository's
owner, as `-onboard` takes it from the name.

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Yes, the issue's cause is right, and the fault is wider than
its title.

1. **Cause:** confirmed in the code and the logs.
2. **Scope:** any repository without a `.docz.yaml` within about ten
   minutes of first contact, empty or not. A new database probably has
   the same effect on every repository already installed.
3. **Size:** 22 docz repositories are missing from the running registry.
   The hypothesis that the skipped pushes are mostly noise is refuted:
   22 of the 24 repositories behind them use docz.
4. **Fix:** let a push to the default branch ingest an unknown
   repository, and treat "empty" and "no manifest" as normal outcomes
   rather than failures. Neither half works well alone (findings 4
   and 6).

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

One `patch` pull request, small enough to need no design document:

1. **`internal/webhook`**: for an unknown repository, a push to the
   default branch upserts the installation and enqueues an ingest, with
   a reason of its own (`push_unknown`) so logs and metrics tell it
   apart. A push to any other branch is skipped at Debug.
2. **`internal/ingest` and `internal/githubapp`**: two sentinels, for an
   empty repository and for a missing manifest.
3. **`internal/queue`**: the worker logs either one once at Info, counts
   it as `skipped`, and finishes the job without a retry. A broken
   `.docz.yaml` is still an error and still retried.
4. **Tests**: replace the "unknown repo" skip case, and add an
   integration test for the whole sequence: added while empty, then a
   push with a manifest, then listed.
5. **Check it live** on `blood-vmm`: after deploying, one push to its
   `main` should bring it in.

The repositories already missing come in at their next push to the
default branch. One that is never pushed to again stays out, which
question 3 covers.

**Answer question 1 before this ships.** The fix makes 22 repositories
eligible at once, and seven private ones would be readable by every
signed-in reader.

Not part of this: a repository that is already registered and then
deletes its `.docz.yaml` keeps serving its last ingest. Step 3 should
log that case at Warn, so making the skip quiet does not hide it.

<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. Should every installed repository with a manifest be registered?

A registered repository is visible to whoever holds one of its
`access.scopes`. With no `access:` block that is `public:read`, which
every signed-in reader holds, **whether or not the repository is private
on GitHub**. Seven of the eight private repositories found here have no
such block. Under `AUTH_PROVIDERS=none` every registered repository is
visible to anyone who can reach the server.

- **a. Yes. Installing the App and committing a `.docz.yaml` is the
  opt-in.** *(recommendation)* It is what DESIGN-0008 says and what
  already happens to a repository added with its manifest in place. Add
  an `access:` block first to any private repository that should not be
  readable by everyone who can sign in.
- b. No. Keep an explicit list or a setting, and only ingest a
  repository on it. Choose this if some of the 22 were left out on
  purpose.
- c. Yes for public repositories; a private one also needs an `access:`
  block. Safer by default, but a new rule that would also have to apply
  to a private repository added with its manifest in place.

### 2. Which pushes from an unknown repository enqueue an ingest?

- **a. Any push to the default branch.** *(recommendation)* It also
  recovers the repositories already missing, on their next push, for
  about ten cheap jobs a day here.
- b. Only a push that changes `.docz.yaml`. Fewer jobs, but it recovers
  none of the 22, `blood-vmm` included, until someone edits that file.
- c. Any default-branch push, after a pre-check for `.docz.yaml` in the
  webhook handler. This puts a GitHub call in a handler that makes none
  today, to save two requests in the worker.

### 3. How do repositories that are never pushed to again come in?

- **a. Leave them to `-onboard`, and see what is still missing after the
  fix has run for a week.** *(recommendation)*
- b. Add a command that lists each installation's repositories and
  enqueues them all. It also fills a new database in one step, and is
  the natural follow-up if a. leaves gaps.
- c. Do the same on a schedule inside the server. It would also cover
  missed webhooks, at the cost of a second path to keep correct.

### 4. How should an empty repository's first ingest end?

- **a. Finish quietly with no retry, as for a missing manifest.**
  *(recommendation)* The first push brings it in. A push that arrives
  during the one-second attempt is lost until the next one.
- b. Keep the retries for the 409 only, logged at Info. It closes that
  gap for a repository created and pushed to in one go, and costs five
  more requests per empty repository.

### 5. Should an unconfigured repository be recorded, as designed?

- **a. No. Amend DESIGN-0008 to match.** *(recommendation)* With
  question 2 answered a., the row would only save a lookup, and it needs
  a migration and a filter in every reader of `repos`.
- b. Yes, with a `configured` flag. It would let the site show installed
  repositories that have no docz yet, if that is wanted.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [Issue #262](https://github.com/donaldgifford/docz/issues/262)
- [DESIGN-0008](../design/0008-docz-api-cross-repo-docz-registry-and-ingestion-service.md),
  "GitHub App setup and onboarding"
- [docz-api's build history](../archive/api/build-history.md), Phase 5
- [`internal/queue/CLAUDE.md`](../../internal/queue/CLAUDE.md), for docz-api's own INV-0007 and IMPL-0006,
  which made an archived task re-enqueue
- Code: [`internal/webhook/events.go`](../../internal/webhook/events.go)
  (`handlePush`),
  `internal/queue/client.go` (`resolveTaskIDConflict`),
  `internal/queue/worker.go` (`handleIngest`),
  `internal/githubapp/client.go` (`Fetch`, `resolveHead`)

<!--docz:references:end-->
