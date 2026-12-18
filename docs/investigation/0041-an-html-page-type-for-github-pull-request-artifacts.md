---
id: INV-0041
title: "An HTML page type for GitHub pull request artifacts"
status: Open
author: Donald Gifford
created: 2026-12-17
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0041: An HTML page type for GitHub pull request artifacts

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
- [Environment](#environment)
- [Findings](#findings)
  - [Observation 1: an artifact is a named, versioned document, and HTML is one of two types](#observation-1-an-artifact-is-a-named-versioned-document-and-html-is-one-of-two-types)
  - [Observation 2: GitHub does not document how an HTML artifact is drawn](#observation-2-github-does-not-document-how-an-html-artifact-is-drawn)
  - [Observation 3: the samples are self-contained, mostly CSS-driven, and up to 1 MB](#observation-3-the-samples-are-self-contained-mostly-css-driven-and-up-to-1-mb)
  - [Observation 4: the docz page is the right shape and depends on one inline script](#observation-4-the-docz-page-is-the-right-shape-and-depends-on-one-inline-script)
  - [Observation 5: mermaid has no good mode for an artifact today](#observation-5-mermaid-has-no-good-mode-for-an-artifact-today)
  - [Observation 6: a mockup with no script keeps the tabs](#observation-6-a-mockup-with-no-script-keeps-the-tabs)
  - [Observation 7: what is not yet measured](#observation-7-what-is-not-yet-measured)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
- [Open Questions](#open-questions)
  - [1. What does docz publish first?](#1-what-does-docz-publish-first)
  - [2. Who publishes?](#2-who-publishes)
  - [3. Is the artifact page a new template or a mode of the existing one?](#3-is-the-artifact-page-a-new-template-or-a-mode-of-the-existing-one)
  - [4. What does a page do with a diagram?](#4-what-does-a-page-do-with-a-diagram)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

GitHub pull requests now have an **Artifacts** tab that holds Markdown or
HTML documents, each tied to a commit. Can docz produce a page that works
there, and what is the smallest thing docz has to add to do it?

Three parts, each with a concrete answer:

1. **Does the page docz already makes work as an artifact?**
   `docz export html` writes one self-contained page per document. Does
   that page render in the Artifacts tab as it is (tabs, mode toggle,
   widgets, mermaid), or does GitHub's frame block something it needs?
2. **If it does not, what is the artifact page?** A fourth template
   beside `page.html.tmpl`, `fragment.html.tmpl`, and `wrap.html.tmpl`,
   with the same layout by region kind and whatever the frame allows.
3. **What gets published, and by what?** The documents a pull request
   adds or changes, or a new kind of report written for the pull request
   (a code tour, an assessment). And whether docz publishes it, or
   prints the page and leaves publishing to `gh pr-artifact`.
<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

**Part 1: mostly, but not the mermaid pages.** GitHub's own sample
artifacts carry inline styles and inline event handlers, so the frame
runs some script. The docz page keeps everything inline and asks no
other origin for anything, which is the shape an embedded document has
to have. Expect the tabs and widgets to work. Expect three things to
fail or need care: a page that embeds mermaid is 5.9 MB, five times the
largest sample; the page's own `Content-Security-Policy` meta tag may be
ignored or may fight the frame's; and remembering the mode and the open
tab uses `localStorage` and `history.replaceState`, which a sandboxed
frame usually refuses.

**Part 2: a small variant, not a new renderer.** The artifact page is
the existing page with a different skeleton: mermaid as source or as a
drawing made before publishing, the mode taken from
`prefers-color-scheme` alone, links opening outside the frame, and a
line naming the commit the page describes. `Render` and the layout stay
as they are.

**Part 3: changed documents first, published by `gh`.** The first use is
a pull request that adds or changes a document under `docs/`: one
artifact per document, named by its id, tied to the head commit. docz
prints the page and `gh pr-artifact publish` sends it, in CI or from
the docz-html skill. A new report type is a second question, and a
harder one, because a report about a pull request is not a document
that lives under `docs/`.
<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

**Triggered by:** a post by Vinicius Lourenço (2026-12-17) showing an
HTML report that explains a code change, quoting GitHub's announcement
that pull request artifacts are in public preview (changelog,
2026-12-15).

An artifact is a named Markdown or HTML document on a pull request. It
is shown in the Artifacts tab, not in the conversation. People, apps,
workflows, and agents can publish one, and each version can be tied to a
commit so a reader knows which state of the change it describes.
GitHub's examples are a visual diff, a code tour, a performance report,
an architecture diagram, and Copilot's review summary.

docz already has most of an answer. docz-html (DESIGN-0025, IMPL-0028)
turns one document into one standalone page: a tab per region, phase
cards, question cards, three widgets, mermaid, and the repository's
theme, with nothing fetched from anywhere. That page was designed to be
handed to someone as a file. An artifact is the same idea with a fixed
place to put the file: beside the diff that added the document.

It matters for docz's own workflow. Every design here arrives as a pull
request that adds a markdown file, and a reviewer reads raw markdown in
the diff or checks the branch out. docz-review covers the author's side
before the pull request exists. Nothing covers the reviewer's side on
GitHub.

docz-api is read-only (2026-10-15) and stays out of this: publishing an
artifact is a write to GitHub, so it belongs to the CLI, CI, or a
plugin.
<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

1. Read GitHub's changelog, the how-to and reference pages, the REST
   reference, the `gh-pr-artifact` README, and the sample repository.
   (Done; Observations 1 and 2.)
2. Read the sample pull request's artifacts through the API and look at
   what the HTML ones are made of. (Done; Observation 3.)
3. Export four docz documents and compare the pages with the samples.
   (Done; Observations 4 and 5.)
4. Build a mockup of a page that runs no script, from an exported page
   and nothing new in docz. (Done; Observation 6.)
5. Spike A, the page as it is: enable the preview, open a draft pull
   request on a scratch repository, and publish the mockup and one page
   of each kind with `gh pr-artifact publish`: an investigation (text tabs), an IMPL
   (phase cards and the task filter), a design with open questions, a
   page with each widget, and a page with a diagram in each mermaid
   mode. Record for each what renders, what the console says, and what
   the frame's `sandbox` and response headers are.
6. Spike B, the limits: publish bodies of growing size until one is
   refused, to find the body limit, and note the 429 behaviour.
7. Spike C, the variant: change only what Spike A shows is broken, by
   hand in one exported page, and publish it again. What had to change
   is the list for the artifact template.
8. Decide Part 3 from what the spikes cost: whether publishing changed
   documents is a CI recipe, a CLI command, or a skill step, and whether
   a report type is worth a design of its own.
<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

| Component | Version / Value |
| --------- | --------------- |
| GitHub pull request artifacts | public preview, announced 2026-12-15 |
| REST API version | `2026-03-10` |
| GitHub CLI | 2.103.3; `gh-pr-artifact` not installed yet |
| GitHub MCP Server | artifacts need v2.3.0 and the `pull_request_artifacts` feature |
| docz | `main` at 56d9f70 (after v2.8.1) |
| Sample read | `github/pr-artifacts-getting-started` pull request 1, 2026-12-17 |
<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

### Observation 1: an artifact is a named, versioned document, and HTML is one of two types

From the REST reference and the extension's README:

- Two types: `generic` (Markdown) and `embedded_html`. The type is set
  at creation and cannot change. The extension picks it from the file
  extension.
- `PUT /repos/{owner}/{repo}/pulls/{n}/artifacts/{name}` creates the
  caller's artifact of that name or replaces it, so publishing is an
  upsert by name and safe to repeat. Each write is a new version, and an
  earlier version can be restored.
- Every update of an HTML artifact must send `type: embedded_html`
  again; leaving it out is a 409.
- A name is up to 231 characters of letters, numbers, spaces, periods,
  hyphens, and underscores. A name of digits only is read as a number,
  so `0041` is a bad name and `INV-0041` is a good one.
- A version is tied to the pull request's head commit by default, to a
  full commit id on request, or to none. The Artifacts tab shows the
  versions for the current head plus the ones tied to no commit.
- Only Markdown artifacts take attachments (images to 10 MB, video to
  100 MB, 50 files a command). **An HTML artifact is one string**, so
  every image, style, and script has to be inside it.
- Writing needs write access to the repository. A workflow's
  `GITHUB_TOKEN` can publish. Reading needs authentication even on a
  public repository.
- The preview is switched on per user under Feature preview.

### Observation 2: GitHub does not document how an HTML artifact is drawn

None of the changelog, the how-to, the reference page, the REST
reference, the extension's README, or the sample repository says how
`embedded_html` is rendered. There is nothing on the frame's sandbox,
whether script runs, a content security policy, whether a request to
another origin is allowed, storage, or a size limit on the body. The
REST reference lists a 422 for validation and spam detection and a 429
for throttled writes, and gives no numbers.

Those are the facts Part 1 turns on, and they have to be measured.

### Observation 3: the samples are self-contained, mostly CSS-driven, and up to 1 MB

The sample pull request has five artifacts. Read through the API
(`commit_oid=all`):

| Artifact | Type | Body | `<script>` | Inline handlers | Images |
| --- | --- | --- | --- | --- | --- |
| Copilot Code Review | `generic` | 4,673 | n/a | n/a | n/a |
| Assessment | `generic` | 1,658 | n/a | n/a | n/a |
| Visual Diff | `embedded_html` | 1,066,770 | 0 | 44 `onclick`, 4 `oninput` | 12 JPEG `data:` URLs |
| Code Tour | `embedded_html` | 19,892 | 0 | 0 | 0 |
| PR Collision Detector | `embedded_html` | 15,313 | 0 | 0 | 0 |

What that shows:

- **None of the three has a `<script>` element.** The code tour and the
  collision detector get tabs and expanders from radio inputs with
  `:checked`, `:has()`, `:target`, and `<details>`. Only the visual
  diff runs script, as `onclick` and `oninput` attributes that set CSS
  custom properties.
- Each has one `<style>` element, no stylesheet link, no font, and no
  request to another origin. The only URLs are `href`s to github.com.
- Each takes its mode from `color-scheme: light dark` and
  `prefers-color-scheme`. None stores anything.
- None carries a `Content-Security-Policy` meta tag.
- A body of 1.07 MB is accepted.

This is evidence about what GitHub's own authors chose, not about what
the frame allows. Inline handlers in a published sample suggest inline
script runs. Three samples with no `<script>` element suggest a reason
to avoid one, or only a habit.

### Observation 4: the docz page is the right shape and depends on one inline script

Four documents exported with `docz export html`:

| Document | Page size | Note |
| --- | --- | --- |
| INV-0034 | 94,015 | text tabs |
| IMPL-0028 | 108,722 | phase cards, task filter |
| DESIGN-0025 | 5,890,649 | has diagrams; mermaid embedded |
| DESIGN-0025, `--mermaid source` | 130,631 | diagrams left as source |
| ADR-0004 | 5,871,134 | has a diagram; mermaid embedded |

- The page is one file with one style and one script, images as
  `data:` URLs, and no request to any origin. That matches the samples.
- Every interaction is in `pkg/theme/runtime.js` (1,145 lines): the
  tabs, the mode toggle, the IMPL task filter, the widgets. The samples
  do the same jobs in CSS.
- **With script off the page still reads.** The theme hides the tab bar
  and the mode toggle under `html:not(.js)` and shows every panel one
  after another, a widget shows its fallback, and the mode follows
  `prefers-color-scheme`. So the worst case in GitHub's frame is one
  long page, not a broken one.
- The page sets its own policy in a meta tag: `default-src 'none'`,
  inline style and script, `img-src data: https:`. The samples set
  none. Whether a meta policy inside GitHub's frame is honoured, added
  to the frame's, or ignored is not known.
- `localStorage` is already wrapped in `try`/`catch` ("storage is
  optional"), so a frame that refuses storage loses the remembered mode
  and nothing else. `history.replaceState` and `location.hash` are
  guarded by a `useHash` option but not by a `try`.
- A page without a diagram is about a tenth the size of the largest
  sample. A page with one is 5.5 times it, and the difference is the
  mermaid bundle inlined uncompressed (1.7 MB gzipped in the binary).

### Observation 5: mermaid has no good mode for an artifact today

`--mermaid embed` makes a 5.9 MB page, which may be over a limit nobody
has published. `--mermaid cdn` loads from jsDelivr, which a frame that
blocks other origins refuses, and which the samples avoid. `--mermaid
source` shows the diagram's text. An architecture diagram is one of
GitHub's named uses for an artifact, so the artifact page wants a
fourth mode: the diagram drawn to SVG before publishing and inlined.
INV-0034 Observation 6 found the same gap from the terminal side: docz
has no mermaid renderer in Go, and drawing needs a JavaScript runtime.

### Observation 6: a mockup with no script keeps the tabs

[`assets/0041-artifact-page-mockup.html`](assets/0041-artifact-page-mockup.html)
is this document as an artifact page. It is `docz export html INV-0041`
with five edits made to the output by a throwaway script, and no change
to docz, its templates, or its dependencies:

1. The `<script>` element is removed, and `script-src` with it from the
   page's policy, so the page cannot run script at all.
2. `<html>` carries the theme's `js` class statically, which is what
   turns the stacked panels into tabs.
3. Each tab button becomes a `<label>` holding a radio input, and one
   added rule per tab shows its panel:
   `.wrap:has(#t-findings:checked) #p-findings`. The labels take the
   buttons' styles. Arrow keys move between tabs, as they do between
   radios.
4. The mode toggle is replaced by a pill naming the pull request and
   commit. The number and commit in the mockup are examples.
5. Every `http` link gets `target="_blank"` and
   `rel="noopener noreferrer"`.

The result is about 55 KB against 87 KB for the exported page, and in
Chrome 2026-12-18 the six tabs switch and the page follows the system's
dark mode from the tokens' `prefers-color-scheme` block. What it gives
up is everything else the runtime does: the tab is not in the URL or
remembered, there is no mode toggle, a widget shows its fallback, and
the IMPL task filter is gone. Opened from disk, it says nothing about
GitHub's frame; Spike A still has to publish it.

### Observation 7: what is not yet measured

- Whether a `<script>` element runs in the frame, and under what
  sandbox flags.
- Whether the frame adds a content security policy, and what happens to
  the page's own.
- The largest body the API accepts.
- Whether storage, `history`, and fragment links work inside the frame.
- How tall the frame is, and whether a long page scrolls inside it or
  grows it. The page's sticky header and tab bar depend on that.
- Where a link goes when clicked: inside the frame, the top window, or
  a new tab.
- Whether the frame follows GitHub's light and dark setting or the
  operating system's.
<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Inconclusive until the spikes run.

What reading alone settles:

- The mechanics fit. An artifact is a named document that is replaced
  by name and tied to a commit, and docz documents have stable ids and
  a command that prints one self-contained page each.
- The docz page is closer to an artifact than to anything else it has
  been used for. It is already one file that asks nothing of the
  network.
- Two things are likely to need a variant whatever the spikes say:
  mermaid, and a header line naming the commit.
- If script turns out to be blocked, the fallback is cheap. The mockup
  keeps the tabs with radio inputs and about forty lines of CSS, and
  the page as exported already degrades to one long page.

What it does not settle is Part 1, because GitHub has not said how the
frame treats script, policy, storage, or size.
<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

Provisional, to be revised when Spikes A to C are in:

1. Run Spike A before designing anything. It is an afternoon, and it
   decides whether Part 2 is a template or a flag.
2. If the page works as it is, ship the smallest thing: a documented
   recipe, `docz export html <id> --mermaid source --stdout` piped to
   `gh pr-artifact publish --name <id>`, and a CI job in this repository
   that publishes each document a pull request adds or changes.
3. If it does not, write a design for an artifact page in
   `pkg/export/html`: the same `Render`, a skeleton that needs no
   `<script>` element for tabs, and a mermaid mode that inlines SVG.
4. Leave the report type (a code tour or an assessment written as a
   docz document) for its own investigation. It asks where a document
   that describes one pull request lives, which the rule that a
   built-in is a structured type under `docs/` does not answer.
<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. What does docz publish first?

- a. The documents a pull request adds or changes, one artifact each,
  named by document id.
- b. One artifact for the pull request: an index page with a tab per
  changed document.
- c. A report type written for the pull request.

### 2. Who publishes?

- a. `gh pr-artifact`, from a CI job and from the docz-html skill. docz
  only prints the page.
- b. A `docz export` subcommand that calls the REST API with a token
  from the environment, as the Confluence export does.

### 3. Is the artifact page a new template or a mode of the existing one?

- a. A flag on `docz export html`, as `--fragment` is.
- b. A fourth template with a skeleton that needs no script.

### 4. What does a page do with a diagram?

- a. Leave it as source.
- b. Inline an SVG drawn at export time, which needs a JavaScript
  runtime where the export runs.
- c. Embed mermaid when the body limit allows it.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [DESIGN-0025](../design/0025-docz-html-standalone-html-pages-from-docz-documents-and-one.md): docz-html, §2 rendering one document, §7 mermaid, §8 links and images
- [IMPL-0028](../impl/0028-docz-html-pkgtheme-the-skill-docz-export-html-and-the-review.md): docz-html's implementation
- [DESIGN-0024](../design/0024-docz-review-a-blocking-review-page-for-agent-written-documents.md): docz-review, the author's side of a review
- [INV-0034](0034-a-terminal-viewer-for-docz-documents-docz-htmls-page-as-a-cli.md): Observation 6, mermaid has no Go renderer
- [`assets/0041-artifact-page-mockup.html`](assets/0041-artifact-page-mockup.html): the mockup in Observation 6
- [`pkg/export/html`](../../pkg/export/html/): `templates/`, `render.go`, `mermaid.go`; [`pkg/theme`](../../pkg/theme/): `runtime.js`
- [Pull request artifacts in public preview](https://github.blog/changelog/2026-12-15-pull-request-artifacts-public-preview/), GitHub changelog, 2026-12-15
- [Adding artifacts to a pull request](https://docs.github.com/pull-requests/how-tos/review-pull-requests/adding-artifacts-to-a-pull-request) and the [reference page](https://docs.github.com/en/pull-requests/reference/pull-request-artifacts)
- [REST API: pull request artifacts](https://docs.github.com/en/rest/pulls/artifacts)
- [github/gh-pr-artifact](https://github.com/github/gh-pr-artifact), the GitHub CLI extension
- [github/pr-artifacts-getting-started](https://github.com/github/pr-artifacts-getting-started), the sample repository; its [pull request 1](https://github.com/github/pr-artifacts-getting-started/pull/1) carries the five artifacts in Observation 3
- [Community discussion 214960](https://github.com/orgs/community/discussions/214960), feedback on the preview
- [The post that prompted this](https://x.com/vinii_joga10/status/2133395756333842768), Vinicius Lourenço, 2026-12-17
<!--docz:references:end-->
