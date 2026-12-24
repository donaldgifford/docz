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
  - [10. 68 docz repositories are missing, and a check finds them in seconds](#10-68-docz-repositories-are-missing-and-a-check-finds-them-in-seconds)
  - [11. None of the 68 is held back by its config](#11-none-of-the-68-is-held-back-by-its-config)
  - [12. Nothing in docz-api records why a repository is missing](#12-nothing-in-docz-api-records-why-a-repository-is-missing)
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
4. What gets these repositories in, and lets an operator see which are
   missing and why, without running `-onboard` for each one?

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

6. Do by hand what an on-demand check would do: list the account's
   repositories, take away those docz-api lists, and ask each of the
   rest for a root `.docz.yaml`.
7. Run the real ingest (`ingest.Service.Run`, against GitHub, with a
   store and an index that write nothing) on every repository step 6
   found, to see which would fail and why.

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
| Account check | 2026-12-24, with a personal token, not the App's |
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
missing from this registry**. They are only the ones that were pushed to
that week; finding 10 has the full count.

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

### 10. 68 docz repositories are missing, and a check finds them in seconds

| Step | Count | Time |
| --- | --- | --- |
| Repositories the account can see | 217 | 2.1 s |
| Of those, listed by docz-api | 7 | |
| With a root `.docz.yaml` | 75 | 9.6 s |
| **With one, and missing from docz-api** | **68** | |

The second step is one request per repository, eight at a time. Of the
75, 26 are private, four are archived, and none is a fork. A repository
with no `.docz.yaml` and an empty repository both answer 404, so one
request settles either case.

The seven are what docz-api shows a signed-in client, and that list
leaves out repositories the client may not read. It does not affect the
68: all of them resolve to `public:read`, so they would be listed if
they were registered.

The count was made with a personal token. The App sees only the
repositories it is installed on, which may be fewer.

### 11. None of the 68 is held back by its config

An older `.docz.yaml` that lacks a block docz-api needs was a likely
second cause. It is not one today. The real ingest ran against all 68:

| Result | Repositories |
| --- | --- |
| Would ingest | 68 |
| Would fail | 0 |
| Would ingest with a warning | 48 |

- `config.ParseBytes` fills every absent block with its default, so
  **no block is required**. The file has no schema version either, so
  docz-api cannot tell an old config from a short one.
- The warning is the same for all 48: the config still declares `plan`,
  a built-in type until v2, so it is read as a custom type.
- What does stop an ingest is YAML that does not parse, or a value
  `Validate` rejects: an empty `docs_dir`, an enabled type with no
  statuses, two types claiming one alias, or a bad `access`, `api`,
  `changelog`, or `sync` block.

So all 68 need nothing but an ingest under today's rules. (DESIGN-0031
adds one: a private repository must have an `access:` block, and most do
not.) Together they hold 922 documents
and took 330 seconds one after another, or about three minutes for the
worker, which runs two at a time.

A config error can still happen, and today it is only in the logs. The
error, or the warning, belongs somewhere an operator will look.

### 12. Nothing in docz-api records why a repository is missing

`repos` holds only successful ingests. A failure is in the task's record
in Redis until it is cleared, and in the logs until they expire. A
repository whose event was missed has no trace beyond the skipped-push
line. Answering "what is missing, and why" took the pod's logs, Loki,
GitHub's API, and a throwaway script.

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Yes, the issue's cause is right, and the fault is wider than
its title.

1. **Cause:** confirmed in the code and the logs.
2. **Scope:** any repository without a `.docz.yaml` within about ten
   minutes of first contact, empty or not. A new database probably has
   the same effect on every repository already installed.
3. **Size:** 68 of the account's 75 docz repositories are missing. The
   hypothesis that the skipped pushes are mostly noise is refuted: 22 of
   the 24 repositories behind them use docz.
4. **State of the 68:** all would ingest today without an error. An old
   config is not what keeps any of them out.
5. **Fix:** two parts. A push that adds a `.docz.yaml` should ingest an
   unknown repository, which closes the race. What was already missed
   needs a check an operator runs when they want to, which lists the
   docz repositories docz-api does not have, says why, and ingests them
   on request.

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

**1. Close the race, as a `patch`, first.**

- `internal/webhook`: for an unknown repository, a push to the default
  branch that adds or changes `.docz.yaml` upserts the installation and
  enqueues an ingest with its own reason, `push_unknown`. Any other push
  from an unknown repository is still skipped.
- `internal/githubapp`: two sentinel errors, for an empty repository and
  for a missing manifest.
- `internal/queue`: a missing manifest is logged once at Info, counted as
  `skipped`, and finished without a retry. An empty repository keeps its
  five retries, about ten minutes, each logged at Info and not as an
  error; the last one is counted as `skipped` too.
- Tests: split the "unknown repo" skip case in two, and add an
  integration test for the whole sequence: added while empty, then a
  push with a manifest, then listed.

**2. Build the check and its page.**
[DESIGN-0031](../design/0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md)
has the detail. In short:

- An admin presses a button or calls the API. docz-api compares the
  repositories the App can see with the ones in its database, and asks
  only the difference for a `.docz.yaml`.
- Those that have one are recorded with a reason. Those that do not are
  counted and forgotten.
- The page shows every docz repository with its ingest status, and a
  button to ingest or re-ingest it.
- Nothing runs on a schedule, and nothing is ingested without a click.

Part 1 does not bring back the 68, because their configs are already
committed. Part 2 does.

**Leave `blood-vmm` as it is** until part 2 is deployed. It is the live
test: the check should list it and one click should ingest it.

Not part of either: a registered repository that deletes its
`.docz.yaml` keeps serving its last ingest. Part 1 should log that case
at Warn, so making the skip quiet does not hide it.

<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

All five were settled on 2026-12-24. The questions about the page are in
DESIGN-0031.

### 1. Should every installed repository with a manifest be registered?

- a. Yes, automatically. Installing the App and committing a
  `.docz.yaml` is the opt-in.
- b. No. Keep an explicit list and only ingest a repository on it.
- c. List every one that is missing, and let an admin ingest it.

> **Resolved 2026-12-24: (c).** Every repository with a docz config is
> tracked, private or not. New ones still register themselves; the ones
> that were missed wait for a click.

### 2. Which pushes from an unknown repository enqueue an ingest?

- **a. A default-branch push that adds or changes `.docz.yaml`.**
  *(recommendation)* It closes the race at its source, costs nothing for
  a repository without docz, and leaves the ones already missed to the
  check.
- b. Any push to the default branch. Also brings the 68 back one at a
  time as they are pushed to, for about ten cheap jobs a day here, but
  without anyone choosing it.
- c. None. Leave every missed repository to the check. The race stays,
  and someone has to know to press the button.

> **Resolved 2026-12-24: (a).**

### 3. How do repositories that are never pushed to again come in?

- a. Leave them to `-onboard`.
- b. A check an admin runs on demand, from the site or the API.
- c. The same on a schedule inside the server.

> **Resolved 2026-12-24: (b).** Never on a schedule.

### 4. How should an empty repository's first ingest end?

- **a. Finish quietly with no retry, as for a missing manifest.**
  *(recommendation)* The first push that carries a `.docz.yaml` brings it
  in. A push that lands during the one-second attempt is lost, and the
  check finds it.
- b. Keep the retries for the 409 only, logged at Info. It closes that
  gap for a repository created and pushed to in one go, and costs five
  more requests per empty repository.

> **Resolved 2026-12-24: (b).** An empty repository keeps its retries, at
> Info. A missing manifest still finishes at once.

### 5. Should an unconfigured repository be recorded, as designed?

- a. No. Amend DESIGN-0008 to match.
- b. Yes, with a `configured` flag.

> **Resolved 2026-12-24: (a).** Only repositories with a docz config are
> recorded. The rest are counted when a check runs, and not stored.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [Issue #262](https://github.com/donaldgifford/docz/issues/262)
- [DESIGN-0031](../design/0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md),
  the check and its page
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
