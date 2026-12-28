---
id: RUNBOOK-0005
title: "Find and ingest missed repositories"
status: Draft
author: Donald Gifford
created: 2026-12-24
---

<!-- markdownlint-disable-file MD024 MD025 MD041 -->

# RUNBOOK-0005: Find and ingest missed repositories

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Last Verified](#last-verified)
- [Overview](#overview)
- [When to Use](#when-to-use)
- [Prerequisites](#prerequisites)
- [Procedures](#procedures)
  - [Procedure 1: Make someone an admin](#procedure-1-make-someone-an-admin)
    - [Steps](#steps)
    - [Verification](#verification)
    - [Rollback](#rollback)
  - [Procedure 2: Find and ingest them on the page](#procedure-2-find-and-ingest-them-on-the-page)
    - [Steps](#steps-1)
    - [Verification](#verification-1)
    - [Rollback](#rollback-1)
  - [Procedure 3: The same with curl](#procedure-3-the-same-with-curl)
    - [Steps](#steps-2)
    - [Verification](#verification-2)
    - [Rollback](#rollback-2)
  - [Procedure 4: Ingest one when nobody can sign in](#procedure-4-ingest-one-when-nobody-can-sign-in)
    - [Steps](#steps-3)
    - [Verification](#verification-3)
    - [Rollback](#rollback-3)
- [What each reason means](#what-each-reason-means)
- [Troubleshooting](#troubleshooting)
  - [Scenario: "You don't have access to this page"](#scenario-you-dont-have-access-to-this-page)
    - [Steps](#steps-4)
  - [Scenario: A repository is on neither list after a check](#scenario-a-repository-is-on-neither-list-after-a-check)
    - [Steps](#steps-5)
  - [Scenario: A repository stays "Queued"](#scenario-a-repository-stays-queued)
    - [Steps](#steps-6)
- [Escalation](#escalation)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:last-verified:start-->
## Last Verified

| Date | PR | Commit | Verified by |
| ---- | -- | ------ | ----------- |
|      |    |        |             |

**Notes:** Procedures 1 and 2 were run on a real cluster on 2026-12-26 and
2026-12-27 with `v2.9.0-beta.1`. Hiding a repository and Remove were not,
nor were Procedures 3 and 4. The integration suite covers hiding, Remove,
and the endpoints with a fake GitHub (`TestE2EHiddenRepository`,
`TestAdminMissedRepository`, `TestAdminCallers`).

<!--docz:last-verified:end-->

<!--docz:overview:start-->
## Overview

docz-api learns about a repository from GitHub's webhooks, so it can miss
one, most often a repository added to the GitHub App before it had a
`.docz.yaml` (INV-0041). docz-site's **Ingest status** page lists every
repository with a docz config, says whether it was ingested and why not,
and ingests it with one button. This runbook grants the scope that page
needs, finds the missed repositories, and says what each reason means.

Nothing looks for missed repositories by itself. A check runs when an
admin asks for one, and it ingests nothing it finds. It does queue an
ingest for a repository docz already serves that was made private or
public since, because who may read it has to be judged again.

**Service:** docz-api and docz-site (`charts/docz`)

**Owner:** @donaldgifford

<!--docz:overview:end-->

<!--docz:when:start-->
## When to Use

- A repository has a `.docz.yaml` and the GitHub App can see it, and it
  is not in docz-site
- Many repositories were added to the App at once, or docz-api was down
  while they were
- `DoczAPIIngestFailures` fired, and you want to see which repositories
  are behind it
- A repository left the GitHub App, and its documents should go for good

<!--docz:when:end-->

<!--docz:prerequisites:start-->
## Prerequisites

- docz 2.9.0 or later, both workloads from the same chart release
- For Procedure 1: access to the release's values, and `helm`
- For Procedure 2: a login that holds `docz:admin`
- For Procedure 3: `curl`, `jq`, and a token from a trusted issuer that
  carries `docz:admin`

<!--docz:prerequisites:end-->

## Procedures

<!--docz:procedure:start-->
### Procedure 1: Make someone an admin

Nobody is an admin until the scope map says so. With
`auth.providers: none` everyone is, and this procedure is not needed.

<!--docz:steps:start-->
#### Steps

1. Grant `docz:admin` in the release's values: to a group with Okta or
   Keycloak, or to a login with GitHub. An Okta or Keycloak username cannot
   be granted a scope.

   ```yaml
   api:
     authz:
       scopeMap:
         keycloak:group:docz-admins: ["docz:admin"]
         github:login:octocat: ["docz:admin"]
   ```

2. Upgrade the release.

   ```sh
   helm upgrade docz oci://ghcr.io/donaldgifford/charts/docz \
     --namespace docz --values values.yaml
   kubectl -n docz rollout status deploy/docz-api
   ```

3. Sign out of docz-site and in again. Scopes are given at login.

<!--docz:steps:end-->

<!--docz:verification:start-->
#### Verification

- The sidebar has an **Ingest status** entry under Browse
- `https://<site>/api/v1/auth/session`, opened in the same browser, lists
  `docz:admin` in `scopes`

<!--docz:verification:end-->

<!--docz:rollback:start-->
#### Rollback

1. Take the entry out of the scope map and upgrade. A session keeps the
   scope until it ends.
2. Before going back to a docz older than 2.9.0, take `docz:admin` out of
   the scope map, because an older docz-api refuses to start on it. Remove
   the repositories labelled `hidden` too, or it shows them again.

<!--docz:rollback:end-->
<!--docz:procedure:end-->

<!--docz:procedure:start-->
### Procedure 2: Find and ingest them on the page

<!--docz:steps:start-->
#### Steps

1. Open **Ingest status** (`/admin/repos`) and press **Check for missed**.
   A few hundred repositories take well under a minute, and the page
   follows along.

   **Expected:** a line such as "Last check now by octocat. The check
   finished: 217 visible to the GitHub App, 7 already ingested, 68 more
   with a docz config, 0 errors."

2. Read **Needs attention**. Each repository says why it is there, and
   **Details** has the whole message, the config's warnings, and a link to
   its `.docz.yaml`. [What each reason means](#what-each-reason-means) says
   what to do.
3. Look for "Readable by everyone who can sign in" on private
   repositories. Their `.docz.yaml` says `public:read`, which `docz init`
   writes. If that was not meant, name another scope there before going on.
4. Press **Ingest** on one repository, or **Ingest all ready** for all of
   them. It leaves out every repository whose config needs a fix.
5. For a repository in **Invalid config**, fix its `.docz.yaml` and push
   to the default branch. The push ingests it, with no visit to the page.

<!--docz:steps:end-->

<!--docz:verification:start-->
#### Verification

- Under **All**, the repository is **Ingested** with a document count
- docz-site's Repositories page lists it, for a reader who holds one of its
  scopes

<!--docz:verification:end-->

<!--docz:rollback:start-->
#### Rollback

1. An ingested repository leaves docz when it leaves the GitHub App: take
   it off the App's repository list, and it is hidden at once. To delete
   what docz holds, press **Remove** on it afterwards.

   An App installed on **All repositories** has no such list. Change the
   installation to "Only select repositories" on GitHub first. Archiving a
   repository does not take it off the App, and docz goes on serving it.

<!--docz:rollback:end-->
<!--docz:procedure:end-->

<!--docz:procedure:start-->
### Procedure 3: The same with curl

For a script, or while docz-site is down. With `auth.providers: none`,
leave the `Authorization` header out.

<!--docz:steps:start-->
#### Steps

1. Set the API's address and a token. The token comes from an issuer in
   `api.mcp.trustedIssuers`, which works with MCP off too, and carries
   `docz:admin` in its scopes. docz-api never puts that scope in a token of
   its own. [RUNBOOK-0004](0004-enable-mcp-on-docz-api.md) shows how to
   trust an issuer.

   ```sh
   API=https://docz-api.example.com/api/v1/admin/repos
   auth() { curl -fsS -H "Authorization: Bearer $TOKEN" "$@"; }
   ```

2. Start a check, and read it until it is no longer `running`.

   ```sh
   auth -X POST "$API/check" | jq .status
   auth "$API" | jq .check
   ```

   **Expected:** `succeeded`, or `partial` with a `message` that says what
   could not be read

3. List what needs attention.

   ```sh
   auth "$API" | jq -r '.repos[]
     | select(.state | IN("not_ingested","invalid_config","failed","not_visible"))
     | [.owner + "/" + .name, .state, .reason] | @tsv'
   ```

4. Ingest one, or every repository in `not_ingested`.

   ```sh
   auth -X POST "$API/<owner>/<name>/ingest" | jq .state
   auth -X POST "$API/ingest" | jq .queued
   ```

   **Expected:** `queued`, or the number of repositories queued

<!--docz:steps:end-->

<!--docz:verification:start-->
#### Verification

- `auth "$API" | jq '.repos[] | select(.name == "<name>") | .state'` says
  `ingested`

<!--docz:verification:end-->

<!--docz:rollback:start-->
#### Rollback

1. As in Procedure 2. Remove is
   `auth -X DELETE "$API/<owner>/<name>"`, and a repository the App can
   still see is refused with `409`.

<!--docz:rollback:end-->
<!--docz:procedure:end-->

<!--docz:procedure:start-->
### Procedure 4: Ingest one when nobody can sign in

`-onboard` needs no scope, no session, and no docz-site. It enqueues one
repository, and skips the check.

<!--docz:steps:start-->
#### Steps

1. Find the App's installation ID: it is the last part of the address of
   the App's installation page on GitHub.
2. Run it in the API's pod, which has the configuration it needs.

   ```sh
   kubectl -n docz exec deploy/docz-api -- \
     /usr/local/bin/docz-api -onboard <owner>/<name>@<installation-id>
   ```

<!--docz:steps:end-->

<!--docz:verification:start-->
#### Verification

- docz-api logs `ingest job complete` for the repository

<!--docz:verification:end-->

<!--docz:rollback:start-->
#### Rollback

1. As in Procedure 2.

<!--docz:rollback:end-->
<!--docz:procedure:end-->

## What each reason means

| Reason | State | What to do |
| --- | --- | --- |
| `never_ingested` | Not ingested | Press Ingest. |
| `visible_again` | Not ingested | It left the App and came back, but docz-api missed the webhook that would have ingested it, so it is still hidden from readers. Press Ingest to show it. Without a miss, a repository added back returns by itself. |
| `config_unparseable` | Invalid config | `.docz.yaml` is not valid YAML. The message has the line. Fix it and push. |
| `config_invalid` | Invalid config | A value docz does not accept. The message names the first, and fixing it can uncover another: `docz validate` shows them. |
| `config_incomplete` | Invalid config | `docs_dir:` or `types:` is missing, usually in a config from an older docz. The message has what to add. |
| `access_missing` | Invalid config | A private repository that does not say who may read it. Add an `access:` block that names a scope. `public:read` means everyone who can sign in. One labelled `hidden` was public before, and readers cannot see it until the block is there, unless `api.repos.onPrivate` is `keep`. |
| `config_missing` | Failed | The `.docz.yaml` is gone from the default branch, and docz still has the last ingest. Readers see it unless the repository is labelled `hidden`, which happens when it was made private too. Put it back, or take the repository off the App. |
| `github_denied` | Failed | GitHub refused. Look at the App's permissions and whether it still has the repository. |
| `github_unavailable` | Failed | GitHub did not answer, or its rate limit was reached. Press Retry later. |
| `repo_too_large` | Failed | GitHub cut the repository's file list short, so docz stopped before it could miss a document. Retrying does not help. |
| `removed`, `unreachable` | Not visible | The App can no longer see it. Readers cannot either, and its last ingest is kept. Add it to the App again, or press Remove to delete what docz holds. |
| `internal` | Failed | docz-api's own fault. The message has the time to look for in its logs. |

## Troubleshooting

<!--docz:scenario:start-->
### Scenario: "You don't have access to this page"

**Alert:** none

**Likely cause:** the session does not hold `docz:admin`

<!--docz:steps:start-->
#### Steps

1. Diagnose: open `/api/v1/auth/session` in the same browser and read
   `scopes`.
2. Resolve: sign out and in again if the scope map was changed after the
   last login.
3. Resolve: check the key in the scope map. It is
   `<provider>:group:<name>`, with the group named as the provider sends
   it, or `github:login:<name>`. A `login` key works for GitHub only, and a
   `group` key for Okta and Keycloak only.

<!--docz:steps:end-->
<!--docz:scenario:end-->

<!--docz:scenario:start-->
### Scenario: A repository is on neither list after a check

**Alert:** none

**Likely cause:** the GitHub App cannot see it, or it has no `.docz.yaml`
at the root of its default branch

<!--docz:steps:start-->
#### Steps

1. Diagnose: read the last check's line on the page. A check that finished
   with parts missing says what it could not read.
2. Diagnose: find the check in docz-api's logs.

   ```sh
   kubectl -n docz logs deploy/docz-api --since 1h \
     | jq -c 'select(.msg | test("repository check"))'
   ```

3. Resolve: add the repository to the App, or commit the config, and check
   again. A push that adds the config ingests it without a check.

<!--docz:steps:end-->
<!--docz:scenario:end-->

<!--docz:scenario:start-->
### Scenario: A repository stays "Queued"

**Alert:** `DoczAPIIngestFailures`, if its attempts are failing

**Likely cause:** an attempt failed and the next one is waiting, or the
job was lost with the queue

<!--docz:steps:start-->
#### Steps

1. Diagnose: read its line on the page, which says so when it is trying
   again, and its attempts in the logs.

   ```sh
   kubectl -n docz logs deploy/docz-api --since 1h \
     | jq -c 'select(.repo == "<owner>/<name>") | {msg, retried, max_retry, err}'
   ```

2. Resolve: fix the cause and wait for the next attempt. A click does not
   bring that attempt forward.
3. Resolve: if nothing is in the logs, press the button again. It comes
   back on an hour after the repository last moved.

<!--docz:steps:end-->
<!--docz:scenario:end-->

<!--docz:escalation:start-->
## Escalation

| Who | When | How |
| --- | ---- | --- |
| @donaldgifford | A reason not listed here, or a fix that does not hold | GitHub issue on `donaldgifford/docz` |

<!--docz:escalation:end-->

<!--docz:references:start-->
## References

- [INV-0041](../investigation/0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md):
  how a repository is missed
- [DESIGN-0031](../design/0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md):
  the check, the states, and the page
- [RUNBOOK-0002](0002-docz-api-webhook-deliveries-fail.md): a delivery that
  did not reach docz-api
- [RUNBOOK-0004](0004-enable-mcp-on-docz-api.md): trusting an issuer, and
  the scope map

<!--docz:references:end-->
