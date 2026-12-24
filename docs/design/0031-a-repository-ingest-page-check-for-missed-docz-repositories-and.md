---
id: DESIGN-0031
title: "A repository ingest page: check for missed docz repositories and re-ingest them"
status: Draft
author: Donald Gifford
created: 2026-12-24
---

<!-- markdownlint-disable-file MD025 MD041 -->

# DESIGN-0031: A repository ingest page: check for missed docz repositories and re-ingest them

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Overview](#overview)
- [Goals and Non-Goals](#goals-and-non-goals)
  - [Goals](#goals)
  - [Non-Goals](#non-goals)
- [Background](#background)
- [Detailed Design](#detailed-design)
  - [1. The pieces](#1-the-pieces)
  - [2. The check](#2-the-check)
  - [3. States and reasons](#3-states-and-reasons)
  - [4. Recording every ingest](#4-recording-every-ingest)
  - [5. Ingesting from the page](#5-ingesting-from-the-page)
  - [6. Who is an admin](#6-who-is-an-admin)
  - [7. The page](#7-the-page)
  - [8. Logs and metrics](#8-logs-and-metrics)
- [API / Interface Changes](#api--interface-changes)
  - [HTTP](#http)
  - [Configuration](#configuration)
  - [Command line](#command-line)
  - [Library](#library)
- [Data Model](#data-model)
- [Testing Strategy](#testing-strategy)
- [Migration / Rollout Plan](#migration--rollout-plan)
- [Open Questions](#open-questions)
  - [1. How is an admin named?](#1-how-is-an-admin-named)
  - [2. What happens under AUTH_PROVIDERS=none?](#2-what-happens-under-auth_providersnone)
  - [3. Which API callers may use the admin endpoints?](#3-which-api-callers-may-use-the-admin-endpoints)
  - [4. What about a private repository with no access: block?](#4-what-about-a-private-repository-with-no-access-block)
  - [5. Should an old config with missing blocks be an error?](#5-should-an-old-config-with-missing-blocks-be-an-error)
  - [6. Is there an "Ingest all" button?](#6-is-there-an-ingest-all-button)
  - [7. Are archived repositories included?](#7-are-archived-repositories-included)
  - [8. How does the check read the configs?](#8-how-does-the-check-read-the-configs)
  - [9. What happens to a registered repository the App can no longer see?](#9-what-happens-to-a-registered-repository-the-app-can-no-longer-see)
  - [10. What happens to -onboard?](#10-what-happens-to--onboard)
  - [11. Should a check also look again at registered repositories?](#11-should-a-check-also-look-again-at-registered-repositories)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:overview:start-->
## Overview

An admin page in docz-site, and the docz-api endpoints under it, that
shows every repository with a docz config and whether it has been
ingested. A button runs a check: docz-api compares the repositories its
GitHub App can see with the ones in its database, looks for a
`.docz.yaml` in the difference, and records what it finds with a reason.
Another button ingests a repository, in place of
`kubectl exec … -onboard`.

INV-0041 found why this is needed: 68 of the account's 75 docz
repositories are missing from docz-api, and nothing in it says so.

<!--docz:overview:end-->

## Goals and Non-Goals

<!--docz:goals:start-->
### Goals

- Show every repository that has a docz config, private or not, with its
  ingest state and, when it is not ingested, the reason in words.
- Find the missing ones **on demand**, by a button or one API call.
- Ingest or re-ingest one repository, or every missing one, from the
  page or the API.
- Show a config problem as the error it is: what is wrong in the
  `.docz.yaml`, without reading a log.
- Record why an ingest failed, for registered repositories too.

<!--docz:goals:end-->

<!--docz:non-goals:start-->
### Non-Goals

- **No scan that runs by itself.** Nothing on a schedule, at boot, or
  after a webhook. No admin action, no check.
- **No list of every repository the App can see.** One without a docz
  config is counted during a check and not stored.
- No ingest without a click. A check records; it does not ingest.
- No write to GitHub, and no change to any document. The new endpoints
  change docz-api's own database and queue, and nothing else.
- No MCP tools for any of this. The MCP server stays read-only.
- No editing of a repository's config, access, or visibility here.
- The push race itself. INV-0041's `patch` closes it and ships first.

<!--docz:non-goals:end-->

<!--docz:background:start-->
## Background

A repository enters docz-api when the GitHub App reports it as added,
and that event is sent once. If there is no `.docz.yaml` within about
ten minutes, or the event came before the database existed, the
repository is never seen again: later pushes are skipped as unknown.
The only way back is `docz-api -onboard <installation> <owner/name>`
inside the pod, once per repository, by someone who already knows which
ones are missing.

INV-0041 did the check by hand on 2026-12-24:

| Measure | Value |
| --- | --- |
| Repositories the account can see | 217 |
| With a `.docz.yaml` | 75 (26 private, 4 archived) |
| Missing from docz-api | 68 |
| Of the 68, would ingest today | 68 |
| Of the 68, would ingest with a warning | 48 |
| Time to list, then to look for the configs | 2.1 s, then 9.6 s |

Two of these shape the design:

- **The check is cheap.** It is about one request per untracked
  repository, a dozen seconds for this account, so it can run while
  someone waits.
- **An older config is not an error today.** docz fills any block a
  `.docz.yaml` leaves out with its default, so a config with missing
  blocks still ingests. The 48 warnings are all for the `plan` type,
  which v2 removed. The page has to show both cases: errors that stop an
  ingest and warnings that do not (question 5).

What the design builds on:

- The queue already runs a second kind of job beside ingest, the
  Confluence export, with its own queue and weight.
- `githubapp.SelfCheck` already makes an App-level client, which is what
  listing installations needs.
- `GET /api/v1/auth/session` already returns the caller's `scopes`, so
  the site can tell an admin without a new endpoint.
- docz-api can run more than one replica, so a check's state is kept in
  Postgres and never in memory.

<!--docz:background:end-->

<!--docz:detailed-design:start-->
## Detailed Design

### 1. The pieces

```mermaid
flowchart LR
  subgraph site [docz-site]
    P["/admin/repos"]
  end
  subgraph api [docz-api]
    G{{admin gate}}
    H[internal/adminapi]
    Q[(Redis queue)]
    W[worker]
    K[internal/repocheck]
    I[internal/ingest]
  end
  D[(Postgres)]
  GH[GitHub API]
  P -->|session cookie| G
  C[curl, a script] -->|bearer token| G
  G --> H
  H -->|read rows| D
  H -->|enqueue check or ingest| Q
  Q --> W
  W -->|check:repos| K
  W -->|ingest:repo| I
  K -->|list installations, repositories, configs| GH
  I -->|fetch config and docs| GH
  K -->|repo_checks, repo_ingests| D
  I -->|repos| D
  W -->|ingest outcome| D
```

| Package | Change |
| --- | --- |
| `internal/adminapi` | New. The admin handlers and the gate. |
| `internal/repocheck` | New. The check: list, compare, probe, record. |
| `internal/githubapp` | List installations and their repositories; read one file; two sentinel errors (from the `patch`). |
| `internal/ingest` | `CheckConfig`, the config half of `Run`, exported so the check judges a config by the same code. |
| `internal/queue` | A `check:repos` job, and the outcome of each ingest recorded. |
| `internal/store` | Two tables and their queries. |
| `internal/config`, `internal/oauth` | The admin scope. |
| `ui/` | The page, its sidebar entry, and the generated client. |

### 2. The check

One check runs at a time, across every replica.

```mermaid
sequenceDiagram
  autonumber
  participant A as Admin
  participant S as docz-api
  participant D as Postgres
  participant W as Worker
  participant G as GitHub
  A->>S: POST /api/v1/admin/repos/check
  S->>D: insert repo_checks, unless one is unfinished
  S->>W: enqueue check:repos
  S-->>A: 202 with the check
  W->>G: list installations (App JWT)
  loop each installation that is not suspended
    W->>G: list its repositories
    W->>D: upsert the installation
  end
  W->>D: read the registered repositories
  Note over W: untracked = visible - registered
  loop each untracked repository, eight at a time
    W->>G: GET contents/.docz.yaml
    alt 404
      Note over W: no config, count it
    else found
      Note over W: parse and validate, no ingest
      W->>D: upsert repo_ingests with a state and a reason
    end
  end
  W->>D: drop rows whose config is gone, finish the check
  loop every 2 s while it runs
    A->>S: GET /api/v1/admin/repos
    S-->>A: rows and the check's progress
  end
```

What it does at each point:

- **Registered repositories are not probed.** The database already holds
  their state, and the worker keeps it up to date (section 4).
- **The config is read from the default branch**, with GitHub's contents
  API. An empty repository answers 404 like one with no config, so
  neither needs its own case.
- **It is judged by the ingest's own code.** `ingest.CheckConfig` is the
  `ParseBytes` and `Validate` steps moved out of `Run`, returning the
  warnings and the error. The check cannot pass a config the ingest
  would reject.
- **It does not open the documents.** A config can be valid and the
  ingest still fail; that shows up as `failed` when it is tried.
- **It never overwrites work in progress.** A row that is queued,
  running, or retrying is left alone unless it has not changed for an
  hour. A repository that was registered while the check ran is skipped.
- **It drops only what it is sure of.** A row for an unregistered
  repository is deleted when its config is gone, or when the App no
  longer sees it. Nothing is dropped for an installation whose listing
  failed.
- **The reverse difference is shown, not acted on.** A registered
  repository the App can no longer see (renamed, or removed while a
  webhook was lost) gets `visible: false` (question 9).

How it fails:

| Problem | Result |
| --- | --- |
| One repository's probe fails | Counted in `errors`; that repository keeps its old row, if any. The check goes on. |
| One installation cannot be listed | Named in `message`; the others go on, and the check ends `partial`. |
| Listing installations fails | The check ends `failed` with the reason. |
| GitHub's rate limit is reached | The check stops, ends `partial`, and says when the limit resets. |
| The pod dies | The row stays unfinished. After 15 minutes the next `POST` marks it `failed`, "interrupted", and starts a new one. |

The job has a ten-minute timeout and no retry: whoever pressed the
button can press it again. It gets its own queue, `check`, with weight 1
beside `ingest` (2) and `export` (1). Both of the worker's slots are
shared, so a running check leaves one slot for ingests.

**Cost.** One request for the installations, one per 100 repositories,
and one per untracked repository: about 215 for this account, of at
least 5,000 an hour per installation. An organization with 3,000
repositories would take about 3,000 requests and a little over two
minutes (question 8).

### 3. States and reasons

A repository on the page is in one of six states:

```mermaid
stateDiagram-v2
  direction LR
  [*] --> not_ingested: check finds a valid config
  [*] --> invalid_config: check finds a broken one
  [*] --> queued: webhook
  not_ingested --> queued: Ingest
  invalid_config --> queued: Ingest, or a push that fixes it
  invalid_config --> not_ingested: next check, config fixed
  queued --> running
  running --> ingested: success
  running --> queued: failed, retries left
  running --> failed: out of retries
  running --> invalid_config: config rejected
  failed --> queued: Ingest
  ingested --> queued: push, or Re-ingest
```

The state says what happened last. Whether docz-api serves the
repository is separate: a registered repository whose latest ingest
failed is `failed` **and** `registered: true`, and still serves its
previous content. The page says both.

Each state that needs attention carries a `reason` code and a `message`
for people:

| Reason | State | What the page says |
| --- | --- | --- |
| `never_ingested` | `not_ingested` | Has a valid docz config, and docz-api has never ingested it. It was probably added to the GitHub App before it had one. Ingest it to bring it in. |
| `config_unparseable` | `invalid_config` | `.docz.yaml` is not valid YAML, then the parser's error with its line. |
| `config_invalid` | `invalid_config` | `.docz.yaml` has a value docz does not accept, then the first problem `Validate` finds. It stops at one, so fixing it can uncover another. |
| `config_missing` | `failed` | Registered, but its `.docz.yaml` is gone. docz still serves the last ingest. |
| `github_denied` | `failed` | GitHub refused the request (401, 403, or 404), with the status. |
| `github_unavailable` | `failed` | GitHub did not answer, or answered with a 5xx or a rate limit. |
| `repo_too_large` | `failed` | GitHub cut the file listing short, so the ingest stopped. |
| `internal` | `failed` | docz-api's own fault. The page gives the time to look up in the logs, and not the error. |

- The first reason is worded as "probably" on purpose. The check sees
  that an ingest never happened, not which event was missed.
- **Warnings are not a state.** They are a list on the row, shown
  whatever the state is, such as `config declares non-built-in type
  "plan" (typo?)`.
- Messages from the config are shown as they are. An `internal` error is
  not, since it can hold a query or an address. All are cut at 2 KB.

### 4. Recording every ingest

`handleIngest` writes the row as it goes, for every ingest whatever
started it: `running` at the start, then the result. That is what makes
a failed re-ingest of a registered repository visible, not only a
missing one.

- **A config error is final.** The worker returns `asynq.SkipRetry` for
  `config_unparseable` and `config_invalid`, since the same file fails
  the same way. Today it is retried five times. The push that fixes the
  file starts a new ingest.
- **An empty repository or a missing manifest writes no row**, unless
  the repository is registered. That keeps "only repositories with a
  docz config" true.
- **Failing to write the row never fails the ingest.** It is logged at
  Warn. The table is a report, and nothing decides anything from it.
- Removing a repository from the App deletes its row in
  `offboardRepos`, and uninstalling the App deletes them all by cascade.

### 5. Ingesting from the page

`POST /api/v1/admin/repos/{owner}/{name}/ingest` finds the repository in
`repo_ingests` or `repos`, marks it `queued`, and enqueues the same job a
push does, with the reason `manual`. It answers 404 for a repository in
neither table: the check is how one gets in.

The queue's existing rules apply. A second click while one is waiting
joins it, and an archived task is cleared and replaced. One documented
gap stays: a click that lands while an ingest of the same repository is
running is dropped, so the button is disabled in that state.

"Ingest all" enqueues every repository in `not_ingested`, and only
those. The 68 found by INV-0041 would take about three minutes, two at a
time.

### 6. Who is an admin

A new scope, `docz:admin`, granted through the map that already grants
scopes:

```yaml
api:
  authz:
    scopeMap:
      "keycloak:group:docz-admins": [docz:admin]
      "github:login:octocat": [docz:admin]
```

- **Nobody is an admin by default.** Without a grant the endpoints
  refuse everyone, and the page is not linked.
- `ParseScopeMap` accepts exactly this one scope beside the `read` ones.
  It is a literal, not a general `admin` action. A `.docz.yaml` still
  cannot name it in `access.scopes`.
- **docz-api never puts it in a token it issues.** Every scope in the
  map is offered to MCP clients today, through `scopes_supported` and
  the consent page. `docz:admin` is left out of both, so approving an
  MCP client can never hand it the admin role.
- A token from a trusted external issuer, such as Keycloak, that carries
  `docz:admin` is accepted, because that issuer decided to grant it
  (question 3).
- An admin sees the name, state, and config errors of **every** docz
  repository here, including ones their read scopes hide. They still
  cannot open its documents.

| Caller | Admin endpoints |
| --- | --- |
| Not signed in | 401 |
| Signed in, no `docz:admin` | 403 |
| Signed in with `docz:admin` | 200 or 202 |
| Token issued by docz-api | 403, always |
| Token from an external issuer with `docz:admin` | 200 or 202 |
| `AUTH_PROVIDERS=none` | 404, not mounted (question 2) |

The two kinds of `POST` are the first in docz-api that start work from a
cookie session, so the admin routes also use Go's
`http.CrossOriginProtection`, which rejects a cross-site browser request
beyond what the cookie's `SameSite=Lax` already does. Every accepted
`POST` logs the caller, the action, and the repository at Info.

### 7. The page

`/admin/repos`, with an "Ingest status" entry in the sidebar for admins
only. `admin` becomes a reserved word beside `login` and `oauth`, so a
GitHub owner with that name would not be reachable in the site.

```text
Ingest status                                       [ Check for missed ]
Last check 2 min ago by octocat: 217 visible, 75 with a docz config,
68 missing, 0 errors.

[ Needs attention 69 ] [ All 75 ]                  [ Ingest all ready 67 ]

Repository        State           Why                          Action
----------------  --------------  ---------------------------  ----------
acme/widgets      Not ingested    Valid config, never          [ Ingest ]
  private                         ingested.
                                  ! 1 warning
                                  ! Readable by everyone who
                                    can sign in
acme/legacy       Invalid config  type "adr" has no statuses   [ Retry ]
                                  defined
acme/site         Failed          GitHub did not answer.       [ Retry ]
                                  Serving content from 3 Dec
acme/docs         Ingested        12 docs, 4 min ago           [ Re-ingest ]
```

- **Needs attention** is the default filter: `not_ingested`,
  `invalid_config`, `failed`, and any registered repository that is no
  longer visible. **All** adds the ingested ones.
- A row expands to the full message, the warnings, and a link to the
  `.docz.yaml` on GitHub.
- **Readable by everyone who can sign in** appears on a private
  repository whose config resolves to `public:read`, before it is
  ingested. It is a notice and does not block (question 4).
- Before "Ingest all", a dialog gives the count and how many of them
  carry that notice.
- The page polls every two seconds while a check or an ingest is in
  progress, and stops when none is.
- Before any check has run, it lists the registered repositories and
  says a check has not been run yet. It does not run one.
- State is written in words as well as colour, and the route joins the
  accessibility sweep.

### 8. Logs and metrics

- `docz_api_repo_checks_total{status}` and
  `docz_api_repo_check_duration_seconds`.
- The ingest metric gains the reason `manual`. The `patch` adds the
  status `skipped`.
- One Info line when a check finishes, with every count. One Warn line
  per probe that failed. No line for a repository without a config.
- No gauge for missing repositories. It would only be right just after a
  check, and wrong for as long as nobody pressed the button.

<!--docz:detailed-design:end-->

<!--docz:api-changes:start-->
## API / Interface Changes

### HTTP

`api/openapi.yaml` goes from 1.8.0 to 1.9.0 with an `admin` tag. Nothing
that exists changes.

| Method and path | Does | Success |
| --- | --- | --- |
| `GET /api/v1/admin/repos` | Every tracked repository and the latest check | 200 |
| `POST /api/v1/admin/repos/check` | Starts a check, or returns the one that is running | 202 |
| `POST /api/v1/admin/repos/ingest` | Ingests every repository in `not_ingested` | 202 |
| `POST /api/v1/admin/repos/{owner}/{name}/ingest` | Ingests one | 202 |

The list is not paged: it holds docz repositories only, and is one query
over two tables.

```json
{
  "check": {
    "id": 12,
    "status": "succeeded",
    "requested_by": "octocat",
    "started_at": "2026-12-24T18:02:11Z",
    "finished_at": "2026-12-24T18:02:23Z",
    "message": "",
    "counts": {
      "visible": 217,
      "registered": 7,
      "probed": 210,
      "with_config": 68,
      "errors": 0
    }
  },
  "repos": [
    {
      "owner": "acme",
      "name": "legacy",
      "state": "invalid_config",
      "registered": false,
      "visible": true,
      "private": true,
      "archived": false,
      "reason": "config_invalid",
      "message": "type \"adr\" has no statuses defined",
      "warnings": [],
      "public_read": true,
      "doc_count": 0,
      "last_ingested_at": null,
      "last_attempt_at": null,
      "checked_at": "2026-12-24T18:02:20Z"
    }
  ]
}
```

- `check` is null until the first one. While one runs, its `status` is
  `running` and its counts go up.
- A single ingest returns its repository's row. "Ingest all" returns
  `{"queued": 67}`.

From a shell, with a token from the external issuer:

```bash
curl -X POST -H "Authorization: Bearer $TOKEN" \
  https://docz.example.com/api/v1/admin/repos/check
```

Bearer tokens are only verified while MCP is enabled, so with it off the
API takes a session cookie and nothing else (question 3).

### Configuration

- `AUTHZ_SCOPE_MAP` accepts `docz:admin`. There are no new variables.
- The chart renders `AUTHZ_SCOPE_MAP` whenever `api.authz.scopeMap` is
  set. Today it does so only while MCP is enabled.
- The GitHub App needs no new permission: reading contents and metadata
  covers both listings and the probe.

### Command line

`docz-api -onboard` stays. It is the way in when there is no login
(question 10).

### Library

No change under `pkg/`.

<!--docz:api-changes:end-->

<!--docz:data-model:start-->
## Data Model

One migration, two tables. `repos` is not changed, and every existing
query keeps reading only `repos`, so a repository that is tracked but not
ingested cannot appear in the directory, in search, or in MCP.

```mermaid
erDiagram
  installations ||--o{ repos : has
  installations ||--o{ repo_ingests : has
  repos |o..o| repo_ingests : "same owner and name"
  repo_ingests {
    text owner PK
    text name PK
    bigint installation_id FK
    text state
    text reason
    text message
    jsonb warnings
    boolean private
    boolean archived
    boolean visible
    boolean public_read
    text config_sha
    text requested_by
    timestamptz checked_at
    timestamptz last_attempt_at
    timestamptz updated_at
  }
  repo_checks {
    bigserial id PK
    text status
    text message
    text requested_by
    integer visible
    integer registered
    integer probed
    integer with_config
    integer errors
    timestamptz started_at
    timestamptz finished_at
  }
```

**`repo_ingests`** is the latest known state of each repository with a
docz config.

- There is no foreign key to `repos`, because most of its rows are there
  precisely because no `repos` row exists. The two join on owner and
  name.
- `private`, `archived`, and `visible` are as GitHub answered at the last
  check, and null before one.
- A registered repository with no row yet is listed as `ingested` with
  its `last_synced_at`. So the migration fills nothing in, and the page
  is right from the first minute.

**`repo_checks`** is one row per check. A partial unique index over rows
with no `finished_at` makes a second check impossible, whichever replica
is asked. The newest 20 are kept.

Dropping both tables loses nothing that a check and the next ingests do
not rebuild, which is also the down migration.

<!--docz:data-model:end-->

<!--docz:testing:start-->
## Testing Strategy

| Level | Covers |
| --- | --- |
| Unit, `repocheck` | Against a fake GitHub: the difference, paging, 404 for empty and for no config, a suspended installation, a listing that fails part way and drops nothing, the rate limit, and that a registered repository is never probed. |
| Unit, `ingest` | `CheckConfig` and `Run` agree on a table of valid, warning, unparseable, and invalid configs. |
| Unit, `queue` | Each reason from its error; config errors are not retried; a failed row write does not fail the ingest. |
| Unit, `config` and `oauth` | `docz:admin` is accepted in the map, refused in `access.scopes`, absent from `scopes_supported`, and never granted at consent. |
| Unit, `adminapi` | The caller table in section 6, row by row; a cross-site `POST` is refused. |
| Integration (Postgres, Redis) | Added while empty, checked, listed as `not_ingested`, ingested, listed as `ingested`; two checks at once give one; a check during an ingest leaves its row alone. |
| Leak test | With rows only in `repo_ingests`, every existing read endpoint, search, and MCP return nothing. |
| Contract | The new operations and schemas in the OpenAPI test. |
| UI | Every state, no check yet, a check in progress, the bulk dialog, no sidebar entry without the scope, 403 on a direct visit, and the axe sweep. |
| Chart | `AUTHZ_SCOPE_MAP` renders with MCP on and off. |

On the homelab: run a check, expect `blood-vmm` listed as
`not_ingested`, press Ingest, and see it in the directory. It has been
left missing for this.

<!--docz:testing:end-->

<!--docz:rollout:start-->
## Migration / Rollout Plan

1. **INV-0041's `patch`** ships first and alone. It closes the race and
   adds the two sentinel errors this design uses.
2. **The server**: migration, admin scope, check, endpoints, spec 1.9.0.
   Off for everyone until someone is granted `docz:admin`.
3. **The page**, in the same `minor` as the server, with the chart
   change.
4. **On the homelab**: grant the scope, sign out and in again, run a
   check, and read the list before ingesting anything. Look first at the
   repositories marked readable by everyone who can sign in.
5. Ingest `blood-vmm`, then the rest.
6. Update DESIGN-0008's onboarding section, which still says an
   unconfigured repository is recorded, and the runbook text for
   `-onboard`.

Going back to the previous version is safe: it ignores both tables. A
`docz:admin` entry must be removed from the scope map first, because an
older docz-api refuses to start on a scope it does not know.

<!--docz:rollout:end-->

<!--docz:open-questions:start-->
## Open Questions

For each, **a** is the recommendation.

### 1. How is an admin named?

- **a. The scope `docz:admin`, granted in `AUTHZ_SCOPE_MAP`.**
  *(recommendation)* Works with groups and logins from every provider,
  and the site already receives the caller's scopes.
- b. A separate setting, `ADMIN_PRINCIPALS`, with the same keys. Cannot
  be confused with the read scopes or offered to MCP clients, but is a
  second place to say who may do what.
- c. Everyone who can sign in. Simplest, and any reader could then see
  the names of all private docz repositories and start ingests.

### 2. What happens under `AUTH_PROVIDERS=none`?

- **a. The admin endpoints and page do not exist; `-onboard` does.**
  *(recommendation)* Otherwise anyone who can reach the server could
  start work and read the names of private repositories.
- b. Everyone is an admin, as everyone is a reader there. Handy for a
  local or first setup.
- c. Off, with a setting that turns it on.

### 3. Which API callers may use the admin endpoints?

- **a. A signed-in session, or a token from a trusted external issuer
  that carries `docz:admin`.** *(recommendation)* Scripts work wherever
  MCP and an external issuer are set up, as on the homelab.
- b. A signed-in session only. The smallest surface, and a script would
  have to borrow a browser's cookie.
- c. As a, and verify tokens with MCP off too. Useful for scripts on any
  deployment; it moves the token settings out from under `MCP_ENABLED`.

### 4. What about a private repository with no `access:` block?

Its config resolves to `public:read`, so once ingested everyone who can
sign in can read it.

- **a. Ingest it when asked, and show the notice first.**
  *(recommendation)* It is the same rule as for a repository that
  arrives by webhook, and private or not makes no difference to
  tracking.
- b. Leave it out of "Ingest all", so each one needs its own click.
- c. Treat it as `invalid_config` until it has an `access:` block. The
  safest, but a new rule that would have to apply to webhooks as well.

### 5. Should an old config with missing blocks be an error?

docz fills in defaults, so today it ingests, and none of the 68 fails.

- **a. No. An error is only what stops an ingest; anything else is a
  warning on the row.** *(recommendation)* The page then agrees with
  what the ingest does.
- b. Yes, when a block from a list docz-api keeps is missing. Pushes old
  repositories to update, and would refuse some of the 68 that ingest
  cleanly now.
- c. Add a schema version to `.docz.yaml` and judge by that. The clear
  long-term answer, and a change to the library and every config, so a
  design of its own.

### 6. Is there an "Ingest all" button?

- **a. Yes, for repositories in `not_ingested` only, after a dialog.**
  *(recommendation)* 68 single clicks is the job this page is meant to
  remove.
- b. No, one at a time.
- c. Checkboxes, and ingest what is selected. More control, more page.

### 7. Are archived repositories included?

Four of the 75 are archived.

- **a. Yes, with an "archived" label.** *(recommendation)* Their
  documents can still be worth reading, and nothing is ingested without
  a click.
- b. No, the check skips them.
- c. Listed, but left out of "Ingest all".

### 8. How does the check read the configs?

- **a. One REST request per untracked repository, eight at a time.**
  *(recommendation)* Simple, measured at under ten seconds for 217, and
  the code to call GitHub this way is there already.
- b. GraphQL, 50 or so repositories per request. About 60 requests for
  3,000 repositories instead of 3,000, with a second client and its own
  error handling. Worth it if docz-api is pointed at a large
  organization.
- c. GitHub's code search for the file name. One query, but its index
  lags and leaves some repositories out, which is the fault this page
  exists to find.

### 9. What happens to a registered repository the App can no longer see?

- **a. Show it as no longer visible, and change nothing.**
  *(recommendation)* A mistake in a listing must not delete content.
- b. Show it with a Remove button. Completes the page, and adds its
  first action that deletes something.
- c. Leave it out of this design.

### 10. What happens to `-onboard`?

- **a. Keep it as it is.** *(recommendation)* It works without a login,
  and is the way back in if the admin grant is wrong.
- b. Keep it, and add `-check` to run a check from the pod.
- c. Deprecate it once the page has shipped.

### 11. Should a check also look again at registered repositories?

- **a. No.** *(recommendation)* Every push that touches their documents
  or their config re-ingests them, and a failure is now recorded.
- b. Yes, compare each one's HEAD with the last ingest and mark the ones
  behind as stale. Finds lost push webhooks too, for one more request
  per registered repository.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [INV-0041](../investigation/0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md),
  the investigation behind this
- [Issue #262](https://github.com/donaldgifford/docz/issues/262)
- [DESIGN-0008](0008-docz-api-cross-repo-docz-registry-and-ingestion-service.md),
  onboarding as first designed
- [`internal/queue/CLAUDE.md`](../../internal/queue/CLAUDE.md), failure
  logging and clearing finished tasks
- [`internal/oauth/CLAUDE.md`](../../internal/oauth/CLAUDE.md), scopes,
  tokens, and the consent page
- GitHub REST: [list installations](https://docs.github.com/en/rest/apps/apps#list-installations-for-the-authenticated-app),
  [list an installation's repositories](https://docs.github.com/en/rest/apps/installations#list-repositories-accessible-to-the-app-installation),
  [get repository content](https://docs.github.com/en/rest/repos/contents#get-repository-content)
- Go's [`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection)

<!--docz:references:end-->
