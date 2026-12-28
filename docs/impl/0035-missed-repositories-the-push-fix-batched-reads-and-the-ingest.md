---
id: IMPL-0035
title: "Missed repositories: the push fix, batched reads, and the ingest page"
status: Completed
author: Donald Gifford
created: 2026-12-24
---

<!-- markdownlint-disable-file MD024 MD025 MD041 -->

# IMPL-0035: Missed repositories: the push fix, batched reads, and the ingest page

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Objective](#objective)
- [Scope](#scope)
  - [In Scope](#in-scope)
  - [Out of Scope](#out-of-scope)
- [Implementation Phases](#implementation-phases)
  - [Phase 1: The push fix](#phase-1-the-push-fix)
    - [Tasks](#tasks)
    - [Success Criteria](#success-criteria)
  - [Phase 2: Batched reads](#phase-2-batched-reads)
    - [Tasks](#tasks-1)
    - [Success Criteria](#success-criteria-1)
    - [Phase 2 results](#phase-2-results)
  - [Phase 3: Config rules](#phase-3-config-rules)
    - [Tasks](#tasks-2)
    - [Success Criteria](#success-criteria-2)
    - [Phase 3 results](#phase-3-results)
  - [Phase 4: Recorded outcomes, and hiding](#phase-4-recorded-outcomes-and-hiding)
    - [Tasks](#tasks-3)
    - [Success Criteria](#success-criteria-3)
  - [Phase 5: The check](#phase-5-the-check)
    - [Tasks](#tasks-4)
    - [Success Criteria](#success-criteria-4)
  - [Phase 6: Admin scope and API](#phase-6-admin-scope-and-api)
    - [Tasks](#tasks-5)
    - [Success Criteria](#success-criteria-5)
  - [Phase 7: The page](#phase-7-the-page)
    - [Tasks](#tasks-6)
    - [Success Criteria](#success-criteria-6)
  - [Phase 8: Chart, runbooks, beta, and release](#phase-8-chart-runbooks-beta-and-release)
    - [Tasks](#tasks-7)
    - [Success Criteria](#success-criteria-7)
    - [Phase 8 results](#phase-8-results)
- [Follow-up: a schema for .docz.yaml](#follow-up-a-schema-for-doczyaml)
- [File Changes](#file-changes)
- [Testing Plan](#testing-plan)
- [Dependencies](#dependencies)
- [Open Questions](#open-questions)
  - [1. How are the phases split into pull requests?](#1-how-are-the-phases-split-into-pull-requests)
  - [2. Is there a beta before the minor?](#2-is-there-a-beta-before-the-minor)
  - [3. When is the .docz.yaml schema designed?](#3-when-is-the-doczyaml-schema-designed)
  - [4. Does an empty access: block count?](#4-does-an-empty-access-block-count)
  - [5. What goes in the access: block of the three private repositories already served?](#5-what-goes-in-the-access-block-of-the-three-private-repositories-already-served)
  - [6. How many worker slots are there during "Ingest all"?](#6-how-many-worker-slots-are-there-during-ingest-all)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:objective:start-->
## Objective

Stop docz-api from losing repositories, and give an admin a page that
finds the ones it already lost, says why, and ingests them.

**Implements:**
[INV-0041](../investigation/0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md)
(part 1 of its recommendation) and
[DESIGN-0031](../design/0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md)

<!--docz:objective:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- The push fix: a push that adds or changes `.docz.yaml` brings in a
  repository docz-api does not know.
- Batched GraphQL reads for every ingest.
- Required config blocks, and an `access:` block for private
  repositories.
- The outcome of every ingest recorded, and hiding instead of deleting.
- The on-demand check, the admin API, and `/admin/repos` in docz-site.
- The `docz:admin` scope, and token checks without MCP.
- The chart, the runbooks, a beta on the homelab, and the release.

<!--docz:in-scope:end-->

<!--docz:out-of-scope:start-->
### Out of Scope

- Any check that runs by itself.
- A versioned schema for `.docz.yaml`. It is the fast follow at the end
  of this document.
- Admin tools in MCP, and any write to GitHub.
- Reacting at once when a public repository becomes private. The rule
  applies at its next ingest.
- `docz-api -onboard`, which stays as it is.

<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

## Implementation Phases

Each phase builds on the previous one. A phase is complete when all its
tasks are checked off and its success criteria are met.

| Phase | Delivers | Release |
| --- | --- | --- |
| 1 | The push fix | `patch` |
| 2 | Batched reads | `patch` |
| 3 | Config rules | with 8 |
| 4 | Recorded outcomes, hiding | with 8 |
| 5 | The check | with 8 |
| 6 | Admin scope and API | with 8 |
| 7 | The page | with 8 |
| 8 | Chart, runbooks, beta, release | `minor` |

Phases 1 and 2 are useful alone and change nothing a reader sees. Phases
3 to 8 change behaviour and are one pull request, with a commit or more
per phase (question 1).

Rules for every phase:

- `just ci` passes, and `CHANGELOG.md` is regenerated in the last commit.
- A pull request that cuts a release bumps `charts/docz/Chart.yaml` in the
  same pull request, with `appVersion` set to the version the merge tags.
- What is learned goes in the `CLAUDE.md` of the area it is about.

---

<!--docz:phase:start-->
### Phase 1: The push fix

INV-0041's patch. It closes the race and adds the two errors later phases
sort outcomes by.

<!--docz:tasks:start-->
#### Tasks

- [x] `internal/ingest/fetcher.go`: add `ErrNoManifest` and
  `ErrEmptyRepository`, beside the interface that returns them. They are
  the values of `internal/queue/errors.go`: `ingest` imports `queue`, so
  the worker could not have imported them from here.
- [x] `internal/githubapp/client.go`: `Fetch` wraps `ErrNoManifest` when
  the tree has no `.docz.yaml`. `resolveHead` wraps `ErrEmptyRepository`
  when `GetRef` or `GetTree` answers 409, keeping GitHub's error in the
  chain.
- [x] `internal/webhook/events.go`, `handlePush` for an unknown
  repository: skip at Debug unless the push is to the default branch and
  a commit in it adds or changes the root `.docz.yaml`. Otherwise upsert
  the installation, with the repository's owner as the account, and
  enqueue with the reason `push_unknown`.
- [x] Do not let that upsert overwrite a real account name and type with
  the ones taken from the push: insert only when the row is missing.
- [x] `internal/queue/worker.go`: `ErrNoManifest` returns no error, logs
  once at Info, and counts as `skipped`. For a repository that is already
  registered it logs at Warn, because docz still serves the last ingest.
- [x] `ErrEmptyRepository` keeps its five retries. Each attempt logs at
  Info. The last one, found with asynq's retry count, returns no error
  and counts as `skipped`, so asynq archives nothing and warns of nothing.
  The attempts before it are not counted: as `failure` they would set off
  the chart's alert.
- [x] `internal/queue/logger.go`: `logIngestFailure` uses Info for
  `ErrEmptyRepository`.
- [x] `internal/telemetry`: the `skipped` status on
  `docz_api_ingest_jobs_total`. The chart's alert counts `failure` only,
  so it needs no change.
- [x] `webhook_test.go`: split the "unknown repo" case. Skipped: another
  branch, a tag, a push without `.docz.yaml`, one that deletes it, and a
  `.docz.yaml` in a subdirectory. Enqueued: added, and modified.
- [x] Unit tests for both errors against a fake GitHub, and for each
  worker outcome on a first and on a last attempt.
- [x] `internal/e2e`: added while empty, retries used up, then a push
  with a manifest, then listed. Real Postgres and Redis.
- [x] `docs/design/0008-*.md`, "Onboarding": say that a repository
  without a manifest is not recorded, and link INV-0041.
- [x] Bump the chart and open the pull request, labelled `patch`.
- [x] Merge it and deploy to the homelab.
- [x] Set INV-0041 to Concluded.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The end-to-end test fails on `main` before the change and passes after.
- On the homelab, a new empty repository that gets a `.docz.yaml` more
  than ten minutes later is listed with no manual step.
- That sequence writes no ERROR line and leaves no archived task.
- Pushes from `blood-vmm` that do not touch `.docz.yaml` are still
  skipped. It stays missing for Phase 8.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 2: Batched reads

One reader that gets many files in a request, used by the ingest now and
by the check in Phase 5. What is stored must not change by a byte.

<!--docz:tasks:start-->
#### Tasks

- [ ] Confirm that the App's own installation token can read a private
  repository's file with GraphQL. **Deferred - human required:** the App's
  key is only on the homelab. Nothing depends on the answer any more: a
  batch that fails for any reason is read over REST instead. After the
  deploy, no `batched read failed` line in the logs confirms it. Moved to
  [#269](https://github.com/donaldgifford/docz/issues/269).
- [x] `internal/githubapp/graphql.go`: one `POST` through the go-github
  client, so the token, the base address, and errors are handled as they
  are today. Send variables, never text built into the query.
- [x] Derive the address from the API base: `/graphql` on github.com,
  and `/api/graphql` where the REST base ends in `/api/v3`.
- [x] Decode answers that hold both data and errors. An error with a path
  belongs to that file or repository. One without fails the batch, whose
  files are then read over REST.
- [x] Turn GraphQL's rate-limit error, and its 403 and 429 answers, into
  one typed error carrying the reset time.
- [x] `readBlobs`: ask for each file by its git SHA from the tree, not by
  its path, so a push during an ingest cannot mix two versions.
- [x] Fill a batch up to 50 files or 2 MB, by the sizes in the tree. A
  file larger than 2 MB goes straight to REST.
- [x] Hash each text as a git blob and compare it with the SHA. On a
  mismatch, a null text, a binary, or a cut-short file, use the existing
  `fetchBlob`.
- [x] `Fetch`: read `.docz.yaml` first as now, then the changelog, the
  landing page, the documents, and the additional docs together.
- [x] Log at Debug how many files came from GraphQL and how many fell back.
- [x] Unit tests: an empty list, 50 and 51 files, the size limit, a
  partial answer, a missing blob, each reason to fall back, and the rate
  limit.
- [x] A test that both readers give the same `RepoSnapshot` for files
  with a BOM, CRLF, invalid UTF-8, a NUL, no last newline, and no content.
- [x] Dry-run this repository through both readers and compare every
  hash. Record the two times under "Phase 2 results".
- [x] Bump the chart and open the pull request, labelled `patch`.
- [x] Merge it and deploy to the homelab.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- Re-ingesting every registered repository on the homelab reports
  `docs_upserted` 0 and `docs_deleted` 0.
- An ingest of this repository takes at most a quarter of its REST time.
- A GraphQL failure for one file never fails an ingest that REST could
  finish.
- `go.mod` has no new dependency.

<!--docz:criteria:end-->

#### Phase 2 results

This repository on 2026-12-24, 229 files, read with a personal token:

| Reader | Time |
| --- | --- |
| GraphQL batches | 3.6 s |
| REST, one at a time | 47.3 s |

Every file's hash matched its git SHA, and the two snapshots were the
same byte for byte. The re-ingest of the homelab's repositories waits for
the deploy.

<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 3: Config rules

What a `.docz.yaml` must have before docz-api ingests it, in one function
the ingest and the check both call.

<!--docz:tasks:start-->
#### Tasks

- [x] `internal/ingest/config.go`: `CheckConfig(raw, private)` returns
  the config, its warnings, and an error. `Run` calls it in place of
  `loadConfig` and `Validate`.
- [x] Find the blocks a file really has by decoding it to a map, before
  defaults are applied.
- [x] `ConfigError`, with a code (`config_unparseable`, `config_invalid`,
  `config_incomplete`, `access_missing`), a message for people, and the
  original error wrapped. The type is declared in
  `internal/queue/errors.go`, because the worker reads its code and
  `internal/ingest` imports that package.
- [x] Require `docs_dir` and `types` for every repository, and `access`
  with at least one scope for a private one. `access: {}` and an empty
  `scopes:` do not count. The message shows the lines to add.
- [x] `RepoHead.Private`, set by `resolveHead` from the answer it
  already gets. It is on the new `RepoHead` and not on `RepoSnapshot`,
  since the config is judged before there is a snapshot.
- [x] Split `RepoFetcher.Fetch` in two, the config and then the files, so
  that `Run` judges the config before any document is fetched. A refused
  config then costs four requests and not a whole repository.
- [x] `internal/queue/worker.go`: a `ConfigError` returns
  `asynq.SkipRetry` and logs its code.
- [x] `docz_yaml.tmpl`: the `access:` block's comment says a private
  repository needs one and what `public:read` means. The block itself was
  already there and active, which this plan had wrong, and stays so. Regenerate the
  goldens that hold the file, except the parity ones, which are never
  re-captured: a difference there is recorded as a permitted one.
- [x] Unit tests: a table of configs, private and public, with the code
  each gives, including an empty `types:`, `access: {}`, and duplicate
  keys.
- [x] Check every fixture in `test/` and `internal/` that an ingest reads,
  and give a private one an `access:` block.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `CheckConfig` is the only place in `internal/` that decides whether a
  config can be ingested.
- A refused config is tried once, not six times.
- Run over the 76 configs counted for DESIGN-0031, by hand and with
  nothing private written down: 0 public ones refused, and 26 private
  ones refused, each with `access_missing`.
- `docz init` in an empty directory still gives a config that validates.

#### Phase 3 results

Measured on 2026-12-24 over the 76 configs, with nothing private kept:
all 49 public ones pass, and of the 27 private ones 26 are refused, each
with `access_missing`. That matches what DESIGN-0031 counted. A new
`docz init` validates, and no golden held the template's comment.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 4: Recorded outcomes, and hiding

The tables, the outcome of every ingest, and an end to deleting content
because of a webhook.

<!--docz:tasks:start-->
#### Tasks

- [x] Migration `add_repo_ingests`: `repo_ingests`, `repo_checks` with
  its partial unique index, and `repos.hidden_at`, as in DESIGN-0031's
  data model. The down migration deletes hidden repositories first.
- [x] `internal/store/queries/ingests.sql`, then `sqlc generate`. The
  list joins `repos` and `repo_ingests` both ways, so a registered
  repository with no row reads as `ingested`.
- [x] `internal/queue`: an `OutcomeRecorder` interface the worker calls
  with `running`, then the result. An error from it is logged at Warn and
  goes no further. Between two attempts the row reads `queued`, with the
  reason the last one failed.
- [x] `internal/queue/outcome.go`: turn an error into a state, a reason,
  and a message. Only a config error's text is shown as it is. Cut
  messages at 2 KB on a character boundary.
- [x] Write no row for `ErrNoManifest` or `ErrEmptyRepository` unless the
  repository is registered, where the first is `config_missing`.
- [x] `ReconcileRepo` clears `hidden_at`.
- [x] `internal/webhook`: `removed` and `deleted` set `hidden_at` and
  record `not_visible` with the reason `removed`. Stop deleting the
  installation row and purging the index.
- [x] A repository that was never ingested has nothing to keep: the same
  events drop its `repo_ingests` row.
- [x] Leave hidden repositories out of `ListRepos` and
  `ListRepoIDsForScopes`.
- [x] `resolveRepo` in `internal/httpapi` and `repo` in `internal/mcp`:
  answer "not found" for a hidden repository themselves. The allowed list
  is cached for `AUTHZ_CACHE_TTL`, and hiding must not wait for it.
- [x] Drop hidden repositories from search results the same way, by
  asking the store for the hidden ids when a search runs.
- [x] Stop the Confluence export for a hidden repository.
- [x] Unit tests: every error to its reason, and that no `internal`
  message holds the original text.
- [x] Integration tests: hidden, then every read endpoint, search, and
  every MCP tool return nothing, with a warm cache; added again, ingested,
  and all of them return it.
- [x] Rewrite the webhook and store tests for removal, which expect a
  delete.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The leak test covers every route in `api/openapi.yaml` that names a
  repository, by walking the document, so a new route cannot be missed.
- No code path deletes a `repos` row except the admin Remove of Phase 6.
- Failing to write an outcome does not change an ingest's result.
- The migration goes up, down, and up again on a database with data.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 5: The check

`internal/repocheck` and its job. There is no way to start it yet except
from a test.

<!--docz:tasks:start-->
#### Tasks

- [x] `internal/githubapp/app.go`: an App-level client made the way
  `SelfCheck` makes one, with `ListInstallations`, and per installation
  `ListRepositories`. Both follow every page.
- [x] A listing is complete only when every page was read and the count
  equals GitHub's `total_count`.
- [x] `ReadConfigs`: the root `.docz.yaml` of up to 50 repositories in
  one request, from Phase 2's reader, four requests at a time.
- [x] `internal/repocheck/check.go`: list, compare without regard to
  case, read, judge with `CheckConfig`, record. The GitHub and store
  sides are narrow interfaces, for fakes.
- [x] Never read the config of a registered repository, and never
  enqueue an ingest.
- [x] Do not write over a row that is queued, running, or retrying,
  unless it is over an hour old, nor over one written since the check
  began, and do not write one for a repository registered since then. One SQL statement each, not a read
  and then a write.
- [x] `failed` stays `failed` while the config's SHA is the same, so a
  check does not erase a reason.
- [x] Drop the row of an unregistered repository whose config is gone or
  that is no longer visible, only for complete listings.
- [x] `internal/repocheck/gone.go`: the two looks. A look needs a
  complete listing, an App that is not suspended, and a 404 for the
  repository itself. The first sets `missing_since`; one at least ten
  minutes later sets `hidden_at`. Anything else is not a look. Being seen
  clears `missing_since`. A hidden repository that is seen again reads
  `not_ingested` with the reason `visible_again`, which DESIGN-0031 did not
  have: only an ingest shows it, and a check starts none.
- [x] A repository that answers under another name gives that name in
  the message.
- [x] `internal/queue/check.go`: `check:repos`, fixed task id, queue
  `check` with weight 1, ten-minute timeout, no retries, in the pattern of
  `export.go`.
- [x] Update the check's counts as it goes, at most once a second.
- [x] End it `succeeded`, `partial`, or `failed` as in DESIGN-0031's
  table. Mark one with no end after 15 minutes `failed`, "interrupted".
  Keep the newest 20.
- [x] The two check metrics, and one Info line at the end.
- [x] Unit tests for every row of the failure table, and for gone:
  one look, two too close, two far enough apart, a timeout, a 403, a 5xx,
  a short listing, a suspended App, a rename, seen again.
- [x] Integration tests: two checks at once make one; an ingest that
  finishes during a check keeps its row.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- With a fake GitHub of 400 repositories, 80 with a config, a check
  records exactly the untracked ones and makes at most 20 requests.
- No test that breaks one listing, one batch, or one repository loses a
  row or hides anything.
- Nothing in `cmd/docz-api` starts a check at boot or on a timer.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 6: Admin scope and API

Who may use it, and the five endpoints.

<!--docz:tasks:start-->
#### Tasks

- [x] `internal/authorize`: the constant `ScopeAdmin`, `docz:admin`. It
  stays out of `pkg/`, whose scope grammar is unchanged. (The literal is
  in `internal/auth`, since `config`, `session`, and `oauth` need it and
  cannot import `authorize`.)
- [x] `ParseScopeMap` accepts that one literal. `docz:write`,
  `team:admin`, and `docz:admin` in a repository's `access.scopes` are
  still refused.
- [x] `internal/oauth`: leave it out of the scopes given to
  `NewMetadata`, which is also what limits consent. Drop it again when a
  token is issued or refreshed.
- [x] `internal/session`: the anonymous session holds `docz:admin`.
- [x] `buildTokenAuth`: build the verifier when MCP is enabled or a
  trusted issuer is set. With MCP off, leave out docz-api's own key and
  the pointer to the metadata document, which is not served.
- [x] `validateMCP`: a trusted issuer needs a valid `OAUTH_ISSUER`, with
  MCP on or off, since it gives the audience.
- [x] A token issued by docz-api never passes the admin gate, whatever
  scope it claims.
- [x] `internal/adminapi`: the gate, `http.CrossOriginProtection`, and the
  handlers, mounted through `Handler.Mount`'s extra routes.
- [x] `GET /admin/repos`; `POST /admin/repos/check`, which returns the
  running check if there is one; `POST /admin/repos/ingest` for
  `not_ingested` only; `POST` and `DELETE` for one repository.
- [x] Mark a repository `queued` before enqueueing, and put the old state
  back if that fails.
- [x] `DELETE` answers 409 unless the state is `not_visible`, decided in
  the same transaction that deletes, then purges the search index.
- [x] Every change logs the caller, the action, and the repository.
- [x] `api/openapi.yaml` 1.9.0: the `admin` tag, the five operations with
  their 401, 403, 404, and 409, and closed schemas with enums for states
  and reasons. Then `just ui gen-api`.
- [x] The caller table in DESIGN-0031 section 7 as a test, row by row,
  with MCP on and off and with each kind of token.
- [x] A test that `scopes_supported`, a consent, a token, and a refreshed
  token never hold `docz:admin`, for a person who does.
- [x] A test that walks the spec's `admin` operations and expects 403 for
  a reader on each.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The OpenAPI contract test covers all five operations.
- The MCP server's list of tools is unchanged.
- With no `docz:admin` in the map and a login, nobody passes the gate.
- With only a trusted issuer set and MCP off, `curl` with its token
  starts a check, and `/mcp` and `/.well-known/*` still answer 404.
- End to end, with a fake GitHub: added while empty, checked, listed as
  `not_ingested`, ingested through the API, and listed to a reader.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 7: The page

`/admin/repos` in docz-site, on the generated client.

<!--docz:tasks:start-->
#### Tasks

- [x] `ui/src/lib/session.ts`: `isAdmin`, true for a session holding the
  scope. `classifySession` drops the session when there is no login, so
  carry its scopes through.
- [x] `ForbiddenError` in `ui/src/api/fetcher.ts` for a 403, not retried,
  and a panel for it that does not send anyone to the login page.
- [x] The route `admin/repos` in `router.tsx`, its own chunk. `admin` is
  now a reserved word: say so there and in `ui/CLAUDE.md`.
- [x] The sidebar entry "Ingest status", drawn only for an admin.
- [x] `ui/src/routes/admin-repos.tsx`: the summary, the two filters, and
  the table, from the design system's parts. The filter is in the URL.
- [x] A row's details: the whole message, the warnings, and a link to
  `.docz.yaml` on GitHub. Show messages as text, never as markup.
- [x] Buttons by state: Ingest, Retry, Re-ingest, Remove. Disabled while
  queued or running.
- [x] Dialogs for "Ingest all" and Remove. Remove names the repository
  and how many documents go.
- [x] Ask again every two seconds while a check or an ingest is running,
  stop when none is, and stop while the tab is hidden.
- [x] Announce the end of a check to screen readers, and keep focus where
  it was when the table refreshes.
- [x] Below 768px, a card for each repository in place of the table.
- [x] Mock data for all seven states, no check yet, a running check, a
  partial one, and a failed one.
- [x] Unit tests for each of those, the filters, the dialogs, a 409 on
  Remove, and a direct visit without the scope.
- [x] Add the page to the axe sweep, light and dark, and one Playwright
  flow: check, ingest one, see it leave "Needs attention".

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- A reader who is not an admin sees no entry and downloads no admin code
  unless they type the address.
- Every state can be told apart without colour.
- The whole flow works from the keyboard.
- `just ui ci` passes, and the first load's size does not grow by more
  than the sidebar entry.
  - Measured: 172.5 KB before and 173.2 KB after, gzipped, of a budget of
    177.6. About 0.3 KB of it is the generated client, one module that
    every page shares and so the only admin code a reader downloads.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 8: Chart, runbooks, beta, and release

Everything needed to run it, tried on the homelab before the release.

<!--docz:tasks:start-->
#### Tasks

- [x] Chart: `AUTHZ_SCOPE_MAP` whenever `api.authz.scopeMap` is set, and
  `OAUTH_ISSUER` and `OAUTH_TRUSTED_ISSUERS` whenever trusted issuers are.
  The signing key and the site URL stay tied to MCP.
- [x] Chart tests for MCP on and off, with and without each. Regenerate
  its README with `just chart docs`.
- [x] `values.yaml` and both READMEs: with `AUTH_PROVIDERS=none`, anyone
  who can reach the server is an admin, and what that lets them do.
- [x] A new runbook, "Find and ingest missed repositories": granting the
  scope, the page, the same with `curl`, and what each reason means.
- [x] Runbook 0002 and `deploy/api/README.md`: point to it, and keep
  `-onboard` for when nobody can sign in.
- [x] `CLAUDE.md` for `internal/queue`, `internal/oauth`, and `ui`, and a
  new one for `internal/repocheck`.
- [x] Release notes for the three changes in behaviour: a private
  repository needs `access:`, a removed one is hidden and not deleted, and
  everyone is an admin without a login. They are in the pull request.
- [x] Add an `access:` block to the three private repositories the
  homelab serves, with `scopes: [public:read]`, in a pull request to each
  for review. Opened on 2026-12-24; merging them is yours.
- [x] Cut a beta, with the chart's version and `appVersion` set to it:
  `v2.9.0-beta.1`, chart `1.7.0-beta.1`, on 2026-12-26.
- [x] On the homelab: grant the scope, sign in again, and run a check.
  Compare its counts with INV-0041's.
- [x] Press Ingest on `blood-vmm` and see it in the directory.
- [x] Press "Ingest all", and note how long it takes and whether anything
  failed.
- [ ] Take a test repository away from the App. See it hidden at once,
  listed on the page, and back after it is added again. Then take it away
  once more and press Remove. **Not run:** the App is installed on all
  repositories, so none can be taken away. Moved to
  [#269](https://github.com/donaldgifford/docz/issues/269).
- [x] Record the results below, fix what they show, and set the final
  versions.
- [ ] Merge with the label `minor`, and check the images, the chart, and
  the release notes. The merge of this document is that merge, so this
  box cannot be ticked in it.
- [x] Open the issue for the `.docz.yaml` schema, with what the check
  found on the homelab: [#272](https://github.com/donaldgifford/docz/issues/272). Its design document
  is made there.
- [x] Set DESIGN-0031 to Implemented and this document to Completed, and
  close #262 with the merge.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- Every docz repository the App can see is ingested, or is on the page
  with a reason that says how to fix it.
- `blood-vmm` was brought in with one click and no `kubectl`.
- The three private repositories still update.
- An upgrade from the version before with unchanged values starts, and
  serves the same repositories.
- A default chart install pulls images of the released version.

<!--docz:criteria:end-->

#### Phase 8 results

`v2.9.0-beta.1` on the homelab, 2026-12-26 to 2026-12-28. The upgrade
applied its migration and neither workload restarted.

| | Result |
| --- | --- |
| The check | 217 visible, 7 already ingested, 68 more with a docz config, 0 errors, in 6.2 s. The same as INV-0041's counts |
| Of the 68 | 46 ready to ingest, 22 private with no `access:` block |
| `blood-vmm` | One click, 10 documents, 9 s |
| "Ingest all" | 45 of 45 in 1 min 43 s, 669 documents, no failure and no retry |
| A push to a private repository already served | Ingested 16 s after the merge |

**Not run against GitHub:** taking a repository away from the App, adding
it back, and Remove. The integration suite covers all three with a fake
one (`TestE2EHiddenRepository`, `TestAdminMissedRepository`).

What is left has its own issues:

- [#269](https://github.com/donaldgifford/docz/issues/269): the steps above, against real GitHub
- [#270](https://github.com/donaldgifford/docz/issues/270): an `access:` block for the 22 private
  repositories
- [#271](https://github.com/donaldgifford/docz/issues/271): what docz should do with an archived or
  removed repository. Archiving one does not take it out of docz
- [#272](https://github.com/donaldgifford/docz/issues/272): the schema for `.docz.yaml`

What it showed, and what was done:

- "45 repositories are queued" stayed on the page after they had all
  finished. It now goes when nothing is on its way.
- A Keycloak user with no verified email was shown as a UUID. docz-api now
  keeps the OIDC username to show it, as `name` in the session. It is
  never used for access, since some issuers let a person change it.
- An ingested repository with 0 documents gave no hint why. The page now
  says that the folders of its doc types hold none.
- The runbook did not say that a `login` key in the scope map works for
  GitHub only, or when a repository is `visible_again`. It does now.
- For the schema follow-up: `plan` and `strategy` are the types that
  configs still declare and docz does not know, each reported as a
  possible typo.

<!--docz:phase:end-->

---

## Follow-up: a schema for .docz.yaml

Tracked in [#272](https://github.com/donaldgifford/docz/issues/272). A fast follow, started as soon as the `minor` is out. It gets its own
design and plan, and is not needed for this one to be complete.

**Why.** `.docz.yaml` has no version and no schema. A missing block is
filled in without a word, so neither the CLI nor docz-api can tell an old
config from a short one, and a release that changes the format cannot warn
anyone. Phase 3's list of required blocks stands in for it until then.

**What the design has to settle:**

- How a config says which version it is, and what one with no version
  means. Every config today has none.
- One schema that the CLI, docz-api, and docz-site all check, so that
  they agree.
- What is a warning and what is an error, and how long a block or a type
  that was removed, such as `plan`, only warns.
- How a config is brought up to date: a command, or a message that shows
  the change.

**What it replaces here:** the required blocks in `CheckConfig`. The
reasons on the page stay as they are.

**What it starts from:** the errors and warnings the check records on the
homelab in Phase 8.

---

<!--docz:file-changes:start-->
## File Changes

| File | Action | Phase | Description |
| ---- | ------ | ----- | ----------- |
| `internal/webhook/events.go` | Modify | 1, 4 | The push rule; hide instead of delete |
| `internal/ingest/fetcher.go`, `service.go` | Modify | 1, 3 | Sentinel errors, `Private`, config judged first |
| `internal/ingest/config.go` | Create | 3 | `CheckConfig`, `ConfigError`, required blocks |
| `internal/githubapp/client.go` | Modify | 1, 2, 3 | Typed errors; batched reads |
| `internal/githubapp/graphql.go` | Create | 2 | The batched reader |
| `internal/githubapp/app.go` | Create | 5 | Installations and their repositories |
| `internal/queue/worker.go`, `logger.go` | Modify | 1, 3, 4, 5 | Quiet outcomes, final config errors, recording |
| `internal/queue/outcome.go`, `check.go` | Create | 4, 5 | Errors to reasons; the check job |
| `internal/store/migrations/*_add_repo_ingests.sql` | Create | 4 | Two tables and `repos.hidden_at` |
| `internal/store/queries/ingests.sql` | Create | 4, 5 | Queries for both tables |
| `internal/store/queries/repos.sql`, `oauth.sql` | Modify | 4 | Leave out hidden repositories |
| `internal/httpapi/handler.go`, `search.go` | Modify | 4 | Hide at once, whatever is cached |
| `internal/mcp/tools.go` | Modify | 4 | The same for MCP |
| `internal/repocheck/` | Create | 5 | The check |
| `internal/adminapi/` | Create | 6 | The gate and the five endpoints |
| `internal/authorize/scopes.go`, `internal/session/middleware.go` | Modify | 6 | `docz:admin`, and who holds it |
| `internal/config/mcp.go`, `validate.go` | Modify | 6 | The scope map and issuer rules |
| `internal/oauth/server.go`, `token.go` | Modify | 6 | Never grant `docz:admin` |
| `cmd/docz-api/main.go`, `authn.go`, `runner.go` | Modify | 3 to 6 | Wiring |
| `api/openapi.yaml` | Modify | 6 | 1.9.0 |
| `pkg/doczcore/doctemplate/templates/docz_yaml.tmpl` | Modify | 3 | The `access:` block's comment |
| `ui/src/routes/admin-repos.tsx` | Create | 7 | The page |
| `ui/src/app/router.tsx`, `AppShell.tsx` | Modify | 7 | The route and the sidebar entry |
| `ui/src/lib/session.ts`, `ui/src/api/fetcher.ts` | Modify | 7 | `isAdmin`, `ForbiddenError` |
| `charts/docz/` | Modify | 1, 2, 8 | Versions; the environment without MCP |
| `docs/runbook/` | Create, modify | 8 | The new runbook; 0002 points to it |

<!--docz:file-changes:end-->

<!--docz:testing:start-->
## Testing Plan

Each phase lists its own tests. These hold across all of them:

- [x] The full sequence from INV-0041, end to end, stays in CI.
- [x] The leak test runs in every phase from 4 on.
- [x] No test reaches GitHub. Fakes answer for REST and GraphQL.
- [x] No fixture, log, or document names a private repository.
- [x] The parity goldens are not re-captured, and the CLI's JSON contract
  does not change.

<!--docz:testing:end-->

<!--docz:dependencies:start-->
## Dependencies

- Pull request #263, with INV-0041, DESIGN-0031, and this plan, merged.
- Phase 5 needs Phases 2, 3, and 4. Phase 7 needs Phase 6. Phases 1 and 2
  do not depend on each other.
- The GitHub App needs no new permission. GraphQL reads repository
  contents with the permission it has; Phase 2 confirms that with the
  App's own token before anything is built on it.
- The homelab, for Phases 1, 2, and 8.
- No new Go module and no new npm package.

<!--docz:dependencies:end-->

<!--docz:open-questions:start-->
## Open Questions

All settled on 2026-12-24.

### 1. How are the phases split into pull requests?

- **a. Phases 1 and 2 are a `patch` each. Phases 3 to 8 are one pull
  request, a commit or more per phase, labelled `minor`.**
  *(recommendation)* The race is fixed now, and no release can go out
  with half of the change in behaviour. It is a large pull request to
  review.
- b. One pull request per phase, with 3 to 7 labelled `dont-release`.
  Smaller reviews, but any other release cut meanwhile ships what is on
  `main`: the `access:` rule, without the page that explains it.
- c. Everything in one `minor`, Phases 1 and 2 included. One release, and
  repositories go on being lost until it ships.

> **Resolved 2026-12-24: (a).**

### 2. Is there a beta before the `minor`?

- **a. Yes, a beta on the homelab.** *(recommendation)* The check, the
  hiding, and the App's own token can only be tried against real GitHub,
  and this release changes what happens when a repository is removed.
- b. No. Release the `minor` and fix what the homelab shows with a
  `patch`.

> **Resolved 2026-12-24: (a).**

### 3. When is the `.docz.yaml` schema designed?

- **a. Its own design, after this release.** *(recommendation)* It
  changes the library, the CLI, and every config. The list in Phase 3 is
  small and easy to replace, and by then the page will show which config
  errors really happen.
- b. Its own design now, built before Phase 3, so that Phase 3 uses it
  and no list is written. The page waits for it.
- c. A ninth phase here.

> **Resolved 2026-12-24: (a).** A fast follow: see
> [Follow-up](#follow-up-a-schema-for-doczyaml).

### 4. Does an empty `access:` block count?

`access: {}` and `access: {scopes: []}` are valid today and mean
`public:read`. DESIGN-0031 says any block will do.

- **a. No. A private repository must name at least one scope.**
  *(recommendation)* The rule is that someone chose who can read it, and
  an empty block does not say. `scopes: [public:read]` is one line.
- b. Yes, as the design says. The block is there, so someone thought
  of it.

> **Resolved 2026-12-24: (a).** DESIGN-0031 is updated to match.

### 5. What goes in the `access:` block of the three private repositories already served?

Everyone who can sign in to the homelab can read them today.

- **a. `public:read`, in a pull request to each that you review.**
  *(recommendation)* It changes nothing for anyone, and makes the choice
  visible. You can narrow it later.
- b. A narrower scope that you name, granted to a group in the scope map.
- c. You do it yourself, before the beta.

> **Resolved 2026-12-24: (a).**

### 6. How many worker slots are there during "Ingest all"?

There are two, shared by ingests, exports, and checks.

- **a. Leave it at two.** *(recommendation)* Phase 2 makes each ingest
  much faster, and Phase 8 measures it.
- b. Raise it to four. Faster, with twice the memory and database
  connections in use.
- c. Make it a setting, two by default.

> **Resolved 2026-12-24: (a).**

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [INV-0041](../investigation/0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md)
- [DESIGN-0031](../design/0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md)
- [DESIGN-0008](../design/0008-docz-api-cross-repo-docz-registry-and-ingestion-service.md),
  onboarding as first designed
- [DESIGN-0023](../design/0023-a-read-only-mcp-server-in-docz-api-oauth-21-tokens-tools-and.md),
  scopes and tokens
- [Issue #262](https://github.com/donaldgifford/docz/issues/262)
- [`internal/queue/CLAUDE.md`](../../internal/queue/CLAUDE.md) and
  [`internal/oauth/CLAUDE.md`](../../internal/oauth/CLAUDE.md)

<!--docz:references:end-->
