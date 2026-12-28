---
id: INV-0042
title: "What docz does with an archived or removed repository"
status: Concluded
author: Donald Gifford
created: 2026-12-28
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0042: What docz does with an archived or removed repository

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
- [Environment](#environment)
- [Findings](#findings)
  - [1. An archived repository is served like a live one](#1-an-archived-repository-is-served-like-a-live-one)
  - [2. Removed means hidden, and it is fixed](#2-removed-means-hidden-and-it-is-fixed)
  - [3. GitHub sends an event for archiving, and docz ignores it](#3-github-sends-an-event-for-archiving-and-docz-ignores-it)
  - [4. The archive date can be had exactly, from GraphQL only](#4-the-archive-date-can-be-had-exactly-from-graphql-only)
  - [5. Hiding is in a few known places](#5-hiding-is-in-a-few-known-places)
  - [6. Deleting an archived repository does not last](#6-deleting-an-archived-repository-does-not-last)
  - [7. docz's access rules do not come from GitHub](#7-doczs-access-rules-do-not-come-from-github)
  - [8. A public repository made private stays readable](#8-a-public-repository-made-private-stays-readable)
  - [9. A document can carry an archived field today](#9-a-document-can-carry-an-archived-field-today)
  - [10. Versions are cheap to show and dear to store](#10-versions-are-cheap-to-show-and-dear-to-store)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
- [Open Questions](#open-questions)
  - [1. One setting, or one each for archived and removed?](#1-one-setting-or-one-each-for-archived-and-removed)
  - [2. What is the default for an archived repository?](#2-what-is-the-default-for-an-archived-repository)
  - [3. What is the default for a removed repository?](#3-what-is-the-default-for-a-removed-repository)
  - [4. What are the three values called?](#4-what-are-the-three-values-called)
  - [5. Who chooses?](#5-who-chooses)
  - [6. When does remove delete?](#6-when-does-remove-delete)
  - [7. What happens to a repository deleted because it was archived?](#7-what-happens-to-a-repository-deleted-because-it-was-archived)
  - [8. What should a repository that becomes private do?](#8-what-should-a-repository-that-becomes-private-do)
  - [9. How is one document archived?](#9-how-is-one-document-archived)
  - [10. How does search treat what is archived?](#10-how-does-search-treat-what-is-archived)
  - [11. What about versions and diffs?](#11-what-about-versions-and-diffs)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

A repository's life on GitHub can end in two ways that matter to docz: it
is archived, or the GitHub App can no longer see it. Issue #271 asks what
docz should do then, and who decides.

1. What does docz do today, and what can it learn from GitHub, and when?
2. Can whoever deploys docz choose between keeping, hiding, and deleting?
3. Can readers be told that a document may be stale, and since when?
4. Can one document inside a live repository be archived too, and left
   out of search unless asked for?
5. What would versions and diffs of a document cost?

<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

Most of the parts exist since 2.9.0: hiding, an `archived` flag, and
Remove. What is missing is one state that joins them, a setting, and a
date. Archived documents and versions are separate problems that only
share the word.

<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

2.9.0 changed a repository's removal from deleting it to hiding it
(DESIGN-0031). Its first run on a real install raised the next question:
a repository was about to be archived, and archiving it would not have
taken it out of docz. With the App installed on all repositories, nothing
an admin can press would have either.

**Triggered by:** issue #271, a follow-up to IMPL-0035

<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

1. Read what each GitHub event and each check does to a repository, and
   every place that honours `hidden_at`.
2. Read GitHub's webhook documentation for the `repository` event, and
   ask its REST and GraphQL APIs about repositories that are archived.
3. Add an unknown frontmatter field to a document in a scratch
   repository, and validate it.
4. Count the versions of every document in this repository's history, and
   time GitHub's answer for one document's commits.

<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

| Component | Version / Value |
| --------- | --------------- |
| docz | 2.9.0, commit `56a3ed5` |
| GitHub data | One account, 17 archived repositories, 4 of them with a `.docz.yaml` |
| Date | 2026-12-28 |

<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

### 1. An archived repository is served like a live one

Nothing in the ingest, the reading API, search, or MCP looks at whether a
repository is archived. The flag is in `repo_ingests.archived`, only a
check writes it, and only the admin page shows it. `RepoSummaryDTO` has
neither a state nor a date, so docz-site has nothing to draw a notice
from.

### 2. Removed means hidden, and it is fixed

| On GitHub | In docz |
| --- | --- |
| Archived | Nothing changes |
| Removed from the App, or the App uninstalled | Hidden at once by a webhook |
| Out of sight with no webhook | Hidden once two checks, ten minutes apart, agree |
| Seen again | Shown again after its next ingest |

Remove is the only thing that deletes a repository, and it answers 409
while the App can still see it. **With an App installed on all
repositories, an archived one cannot be taken out of docz at all.**

### 3. GitHub sends an event for archiving, and docz ignores it

The `repository` event has the actions `archived`, `unarchived`,
`privatized`, `publicized`, `renamed`, and `transferred`, among others.

- It needs read access to Metadata, which the App has already.
- The App must subscribe to it. The chart's README names `push` and
  `release` only, so every existing install has to change its App by hand,
  and one that has not must still work.
- go-github decodes it as `RepositoryEvent`. `route` in
  `internal/webhook/events.go` drops it with a Debug line.
- **`deleted` is never sent to a GitHub App.** GitHub's documentation says
  so. Whether deleting a repository sends
  `installation_repositories: removed` was not tested; a check finds it
  either way.

### 4. The archive date can be had exactly, from GraphQL only

GraphQL's `Repository.archivedAt` was set for all 17 archived
repositories. For `docz-site` it answers `2026-10-13T11:00:34Z`. REST has
`archived: true` and no date for the same repository. docz-api has had a
GraphQL reader since IMPL-0035 Phase 2.

There is no such date for a removal. The best docz has is
`repos.hidden_at`: when the webhook arrived, or when the second check
agreed.

### 5. Hiding is in a few known places

`hidden_at` is honoured by the two queries behind the allowed set, by
`resolveRepo`, by both searches, by MCP's `repo`, and by the Confluence
export, which skips a hidden repository and leaves its pages as they are.
`TestE2EHiddenRepository` fails on any new route that forgets it.

So hiding an archived repository needs no new mechanism, only another
reason to set the same column. Search needs no new index field either: it
already subtracts a list of repository IDs.

### 6. Deleting an archived repository does not last

The App still sees it, so the next check lists it as `never_ingested`, and
"Ingest all ready" brings it back. Deleting on `archived` needs a record
that says "left out on purpose". For a removed repository there is no such
problem, because the App no longer lists it.

### 7. docz's access rules do not come from GitHub

Who may read a repository is decided by `access.scopes` in its own
`.docz.yaml`, as it was at the last ingest. That bears on keeping a
removed repository readable: the last known rule still stands, but its
owner can no longer change it, because docz-api cannot read the file.

An archived repository is frozen in the same way, with its owner's
knowledge, and unarchiving it lifts that.

### 8. A public repository made private stays readable

Found on the way. `private` is only judged at an ingest. A public
repository with no `access:` block is readable by everyone who can sign
in, and making it private sends `privatized`, which docz drops. The next
push that touches its documents is then refused with `access_missing`,
**and the last ingest goes on being served**.

That is what DESIGN-0031 decided for private repositories that docz
served already (its question 12). It did not look at one that becomes
private later.

A scratch end-to-end test confirmed it, with the production authorizer and
a reader who holds only `public:read`:

| When | Document | Directory | Search |
| --- | --- | --- | --- |
| While public | 200 | Listed | Found |
| After the `privatized` webhook | 200 | Listed | Found |
| After the next ingest, refused with `access_missing` | 200 | Listed | Found |

The harm is limited. What stays readable is what was public already, and
nothing written after the change is ingested. Its owner still has no
reason to expect that docz goes on showing it.

### 9. A document can carry an archived field today

A document with `archived: true` in its frontmatter validates with nothing
said about the field, and docz ignores it. Compared with the other ways:

| Way | What it costs |
| --- | --- |
| A type named `archived` | The document loses its real type, and with it its ID prefix, sections, and statuses. An ADR stops being an ADR |
| A status | The last real status is lost: was it Accepted or Rejected? And `docz init` writes each type's list into `.docz.yaml`, so every existing repository has to add `Archived` to every type before `docz status set` and `docz validate` accept it |
| **A frontmatter field** | Nothing is lost. It needs a field in `Frontmatter`, a column, and a filter in search |
| A directory | Works for plain markdown too, which has no frontmatter. A moved document breaks the links to it |

The only way today is a directory in `wiki.exclude` and `api.exclude`, as
this repository does with the 62 files in `docs/archive/`. docz-api does
not ingest those at all, so no search can find them.

### 10. Versions are cheap to show and dear to store

This repository has 116 documents with 1,230 versions between them:

| | Size |
| --- | --- |
| The latest text of each, which is what docz-api keeps | 3.7 MB |
| Every version, uncompressed | 45.6 MB |

The median document has 5 versions, and the longest history has 73. Git
has all of it already. GitHub listed the 13 commits of one document in
0.6 s, so reading history when a reader asks for it is workable.

It would be the first time that a reader's click makes docz-api call
GitHub. Today reading works while GitHub is down, and costs nothing from
its rate limit. A removed repository would have no history to show.

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Yes to a setting, a state, and a notice, and they belong in
one design. Archived documents and versions are two more.

- docz can know that a repository was archived, at once and with GitHub's
  own date. It ignores the event today.
- Keeping and hiding use what is there. Deleting an archived repository
  needs a record of the choice, or the next check undoes it.
- Archived and removed are different enough to need a setting each. After
  an archive, docz still sees the repository and its access rule. After a
  removal it sees neither.
- An `archived` type would cost a document its real type. A frontmatter
  field does not.

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

**One design for repositories**, with:

1. **A state on each repository:** `active`, `archived`, or `removed`,
   with the date it changed, in the API, search results, and MCP. Whether
   readers see it stays a separate fact, since an archived repository can
   be shown or hidden.
2. **Two settings**, for archived and for removed, each `keep`, `hide`, or
   `remove`. Suggested defaults: `keep` for archived and `hide` for
   removed, which is what 2.9.0 does.
3. **A notice** on the repository and on each of its documents, and a
   badge in lists: "This repository was archived on 13 October 2026. Its
   documents may be out of date."
4. **The `repository` event** for `archived`, `unarchived`, and
   `privatized`, with the check finding the same for an App that is not
   subscribed. Then update the App setup in the chart's README and
   `deploy/api/README.md`.

**Finding 8 should not wait for it.** It is about who can read a
document, it is confirmed, and it is small enough for a patch: hide the
repository (question 8) when the webhook arrives, and when an ingest or a
check finds it private with no `access:` block.

**A second design for archived documents**, on a frontmatter field and
one search parameter that covers archived repositories too.

**An issue for versions and diffs**, not started until someone needs more
than a link to the file's history on GitHub, which docz-site could show
now.

<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. One setting, or one each for archived and removed?

- **a. One each.** *(recommendation)* The two differ in what docz can
  still see (finding 7).
- b. One for both. Simpler, and it forces the same answer on both.

> **Resolved 2026-12-28: (a).**

### 2. What is the default for an archived repository?

- **a. Keep it, with the notice.** *(recommendation)* What happens today,
  plus the notice. Old documents are often still worth reading.
- b. Hide it.

> **Resolved 2026-12-28: (a).**

### 3. What is the default for a removed repository?

Issue #271 suggests keeping it readable by default.

- **a. Hide it, as 2.9.0 does.** *(recommendation)* Taking a repository
  away from the App is how its owner says that docz should not have it.
  `keep` is there for whoever wants it.
- b. Keep it, with a notice. Nobody loses a document by surprise. A
  private one stays readable under a rule its owner can no longer change.
- c. Keep the public ones and hide the private ones.

> **Resolved 2026-12-28: (a).**

### 4. What are the three values called?

- **a. `keep`, `hide`, and `remove`.** *(recommendation)* Each says what
  happens, and either setting can have any of them as its default.
- b. `default`, `hidden`, and `remove`, as in the issue. `default` stops
  being true once the two settings have different defaults.

> **Resolved 2026-12-28: (a).**

### 5. Who chooses?

- **a. Whoever deploys docz, in the chart's values.** *(recommendation)*
  One answer for the install, kept in git with the rest.
- b. That, and an admin can choose otherwise for one repository on the
  Ingest status page. Useful for a single exception, and it has to be
  stored and shown.
- c. An admin only, on the page.

> **Resolved 2026-12-28: (a).**

### 6. When does `remove` delete?

- a. At once.
- **b. After a delay, seven days by default, and hidden until then.**
  *(recommendation)* A mistake on GitHub can be undone without losing the
  Confluence state or anything else that an ingest does not bring back.
- c. Only when an admin presses Remove, so the setting just offers it.

> **Resolved 2026-12-28: (b).**

### 7. What happens to a repository deleted because it was archived?

It is still visible to the App (finding 6).

- **a. It stays on the Ingest status page as "archived, left out", and
  "Ingest all ready" skips it.** *(recommendation)* One click still
  brings it back.
- b. The check leaves archived repositories out altogether, and an admin
  cannot see that they exist.

> **Resolved 2026-12-28: (a).**

### 8. What should a repository that becomes private do?

- **a. Hide at once if it has no `access:` block, until it has one.**
  *(recommendation)* Nobody has said who may read it.
- b. Hide it whatever its config says, until the next ingest.
- c. Leave it, as today.

> **Resolved 2026-12-28: (a), with a setting.** `hide` is the default, and
> `keep` turns it off. An ingest, a check, or the `privatized` webhook can
> find it; the webhook needs the App to subscribe to `repository` events.
> It covers only a repository docz saw go from public to private. One that
> was private when docz first recorded it keeps DESIGN-0031's answer
> (question 12 there): it is served until it is fixed.

### 9. How is one document archived?

- **a. `archived: true` in its frontmatter, and a list of directories in
  `.docz.yaml` for files without any.** *(recommendation)*
- b. The frontmatter field only.
- c. A type named `archived`, as in the issue (finding 9 has the cost).
- d. A status named `Archived` on every type. `docz status set`, the index
  table, and the status filter in search work with it as they are.
  Finding 9 has the cost.

> **Resolved 2026-12-28: (a).** Option d was asked about and weighed. A status says
> where a decision stands, and archived says whether to show it, so a
> document can need both. A command such as `docz archive <id>` can set the
> field, and lists show "Archived" beside the status.

### 10. How does search treat what is archived?

- **a. Archived documents are left out unless `include_archived=true`.
  Documents of an archived repository that is kept stay in, with a
  badge.** *(recommendation)* Someone chose to archive the document. An
  archived repository can still hold the only answer.
- b. The parameter covers both, and both are left out by default.
- c. Both stay in, and a filter takes them out.

> **Resolved 2026-12-28: (a).**

### 11. What about versions and diffs?

- **a. An issue of its own, and a "History on GitHub" link until then.**
  *(recommendation)*
- b. Its own investigation now.
- c. Drop it.

> **Resolved 2026-12-28: (a).**

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [Issue #271](https://github.com/donaldgifford/docz/issues/271)
- [DESIGN-0031](../design/0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md),
  section 5 and questions 7, 9, 12, and 13
- [IMPL-0035](../impl/0035-missed-repositories-the-push-fix-batched-reads-and-the-ingest.md)
- [INV-0041](0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md)
- [GitHub: the `repository` webhook event](https://docs.github.com/en/webhooks/webhook-events-and-payloads#repository)

<!--docz:references:end-->
