---
id: DESIGN-0032
title: "One document layout for the reader, the export, and the review page, in the design system's look"
status: Draft
author: Donald Gifford
created: 2026-12-28
---

<!-- markdownlint-disable-file MD025 MD041 -->

# DESIGN-0032: One document layout for the reader, the export, and the review page, in the design system's look

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Overview](#overview)
- [Goals and Non-Goals](#goals-and-non-goals)
  - [Goals](#goals)
  - [Non-Goals](#non-goals)
- [Background](#background)
- [Detailed Design](#detailed-design)
  - [1. The shape of the change](#1-the-shape-of-the-change)
  - [2. The layout model](#2-the-layout-model)
  - [3. The page layout](#3-the-page-layout)
  - [4. The reader](#4-the-reader)
  - [5. The look](#5-the-look)
  - [6. The exported page](#6-the-exported-page)
  - [7. The review page](#7-the-review-page)
  - [8. docz-api](#8-docz-api)
  - [9. What this changes for other designs](#9-what-this-changes-for-other-designs)
- [API / Interface Changes](#api--interface-changes)
- [Data Model](#data-model)
- [Testing Strategy](#testing-strategy)
- [Migration / Rollout Plan](#migration--rollout-plan)
- [Open Questions](#open-questions)
  - [1. Tabs or one scrolling page?](#1-tabs-or-one-scrolling-page)
  - [2. How does React get the layout?](#2-how-does-react-get-the-layout)
  - [3. What happens to paper, classic, and charcoal?](#3-what-happens-to-paper-classic-and-charcoal)
  - [4. Fonts in an exported page](#4-fonts-in-an-exported-page)
  - [5. Where do the shared styles live?](#5-where-do-the-shared-styles-live)
  - [6. The /html endpoint and --fragment](#6-the-html-endpoint-and---fragment)
  - [7. The metadata table and the lifecycle in the reader](#7-the-metadata-table-and-the-lifecycle-in-the-reader)
  - [8. Code highlighting in the export](#8-code-highlighting-in-the-export)
  - [9. IMPL-0031](#9-impl-0031)
  - [10. Where does the review page's outline go?](#10-where-does-the-review-pages-outline-go)
  - [11. One IMPL or several?](#11-one-impl-or-several)
  - [12. Is pkg/layout the right home?](#12-is-pkglayout-the-right-home)
  - [13. Are the model's Go types written or generated?](#13-are-the-models-go-types-written-or-generated)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:overview:start-->
## Overview

A docz document in docz-site's reader is HTML that docz-api rendered,
injected into the page. It has no "On this page" rail, it repeats the
header the site already draws, and it looks like the exported page
rather than like the site. This design stops injecting HTML. Go computes
a **layout model** of a document, a description of its sections,
components, and typed facts with no markup in it, and each surface draws
that model itself: the reader and the review page in React, `docz export
html` in Go. The layout is redesigned at the same time, from a tab per
section to one scrolling page with an outline rail, and the export takes
the site's look from the design system in place of its own themes.

<!--docz:overview:end-->

## Goals and Non-Goals

<!--docz:goals:start-->
### Goals

- A docz document in the reader has the same right-hand outline rail as a
  markdown page, with the current section marked as the reader scrolls.
- The reader holds no server-rendered HTML. `dangerouslySetInnerHTML`
  leaves `ui/`, and `pkg/theme/runtime.js` is no longer loaded by the
  site.
- One layout, defined once in Go and drawn by three surfaces: the reader,
  the review page, and the exported page.
- An exported page looks like the same document in docz-site: the design
  system's tokens in light and dark, the site's typefaces, the site's
  reading column and rail.
- The export stays one self-contained file that makes no network request
  and reads completely without JavaScript.
- The review page shows a document with the same components the reader
  does, and keeps its line anchors.

<!--docz:goals:end-->

<!--docz:non-goals:start-->
### Non-Goals

- A TypeScript port of the outline, the layout table, or the typed
  parsers. That logic stays in Go and crosses to React as data.
- Rendering the export with React. The page is still written by Go, so it
  needs no JavaScript and stays deterministic.
- Changing what a region kind means, what `docz validate` checks, or any
  document template.
- Write access from the site. The reader's checkboxes stay read-only.
- The Confluence export, which has its own renderer and layout.
- `docz view` (DESIGN-0027). That draft predates two weeks of change in
  Rex and is likely out of date, so it is not a constraint here.
- Generating the type packages (`pkg/impl`, `pkg/runbook`, …) for other
  languages. The model's own types are generated for TypeScript (§2);
  generating parsers is INV-0040's question, parked.

<!--docz:non-goals:end-->

<!--docz:background:start-->
## Background

DESIGN-0026 gave the reader the exported page's layout by embedding it.
`pkg/export/html` renders a fragment, docz-api serves it at
`…/docs/{doc_id}/html`, and `DocPane` (`ui/src/components/doc-pane.tsx`)
injects it, mounts `pkg/theme/runtime.js` inside it, and patches it up:
mermaid blocks are swapped for React roots, link clicks are intercepted,
and the open tab is copied into `?tab=`. Question 1 of that design chose
this over React components because the layout is about 2,000 lines of Go
reading typed facts from four type packages, and a port would be all of
it again.

What that cost, seen in use:

- **No outline rail.** `ui/src/routes/doc.tsx` hands the rail a table of
  contents only for the site's own render. The fragment has tabs instead,
  and the site cannot see inside it, so a document is the one kind of
  page with an empty right column.
- **Two headers.** The site draws the metadata table and the lifecycle
  above the pane, and the fragment then draws its own eyebrow, title,
  summary, and pills for id, status, author, and date.
- **Two looks.** The fragment is set in the document theme's sans face
  with the export's spacing. A markdown page beside it is set in the
  site's serif reading column. The same repository reads as two products.
- **Two renderers in one page.** The site already has a React pipeline
  (`ui/src/markdown/`) with alerts, Shiki, mermaid, and the three widgets.
  The fragment has none of those, so `DocPane` bridges the two, and the
  fallback for a failed fragment is a third, flat rendering of the same
  document.
- **An unsanitized injection.** The fragment goes in as it arrives. That
  is sound only because the Go renderer escapes and is fuzzed, and a
  generated hostile-fragment fixture exists to hold that line.

Three other pieces of work lean on the same Go code and are not built:

- **IMPL-0031** would give the review page the export's tabs and
  components in React, with the outline reported by `docz inspect`. It is
  a draft with no task done, and its question 10 says the reader does not
  share those components.
- **PR #258** (an HTML page for GitHub's pull request artifacts, a
  draft) mocks up the exported page with its script removed and the tabs
  kept alive by radio inputs and CSS, because an artifact's frame may
  not run script.
- **Issue #145** asks for typed runbook fields from the API. The MCP
  server already parses typed fields per request
  (`internal/mcp/fields.go`).

The first and third want what the reader now wants, the layout as data.
The second wants a page that needs no script, which a page without tabs
is.

The export's look is the other half. `pkg/theme` carries three themes.
`paper` and `classic` are docz's own, and `charcoal` is generated from
the design system's dark tokens (DESIGN-0028 §11). The site's chrome
moved to the design system in IMPL-0033, so the exported page and the
document pane are the last places docz's one-off look survives.

<!--docz:background:end-->

<!--docz:detailed-design:start-->
## Detailed Design

### 1. The shape of the change

Today one Go renderer produces HTML and the site embeds it. After this
design one Go package produces a model and each surface draws it.

```mermaid
flowchart LR
  subgraph today["Today"]
    md1["document markdown"] --> r1["pkg/export/html<br/>outline + facts + HTML"]
    r1 --> page1["exported page"]
    r1 --> frag["fragment"] --> pane["DocPane<br/>innerHTML + runtime.js"]
    md1 --> rev1["review page<br/>flat React render"]
  end
```

```mermaid
flowchart LR
  subgraph after["After"]
    md2["document markdown"] --> lay["pkg/layout<br/>outline + facts, no markup"]
    lay --> go["pkg/export/html<br/>Go writer"] --> page2["exported page"]
    lay --> api["docz-api<br/>/layout"] --> view["DocumentView<br/>React"]
    lay --> insp["docz inspect"] --> view
    view --> reader["reader"]
    view --> review["review page"]
  end
```

There are still two writers of markup, Go for the export and React for
the two browser surfaces. That is accepted: markdown is already rendered
by goldmark in Go and by remark in Bun, and nothing here tries to make
it one. What the two share is everything that decides the layout (§2),
one stylesheet (§5), and goldens over one corpus that hold their outputs
together (Testing Strategy).

### 2. The layout model

`pkg/layout` is a new public package. It holds what
`pkg/export/html`'s `outline.go`, `layout.go`, `facts.go`, and
`questions.go` decide today, and none of what they write. It needs no
markdown renderer: sections come from `kinds.ResolveRegions`, headings
from `docparse.Headings`, and facts from the type packages, read lazily
by region kind and never by type name, as now.

```go
// Build computes a document's layout. It fails for what the type
// packages fail for: no frontmatter, or a lone carriage return.
func Build(src []byte, opts Options) (Layout, error)
```

A `Layout` serializes to JSON with snake_case keys:

| Field | Meaning |
| --- | --- |
| `schema_version` | 1 |
| `header` | eyebrow, title, id, status, author, created, and the line range of the lead paragraph lifted as the summary |
| `sections[]` | in document order, see below |
| `inferred` | the regions were inferred from headings |
| `problems[]` | what fell back to plain text, with its line |

Each section:

| Field | Meaning |
| --- | --- |
| `id` | the anchor the section is linked by: its H2's id when it has one |
| `title` | the rail and heading text |
| `kind` | the region kind its regions share, or empty |
| `component` | one name from the closed list below |
| `lines` | `{start, end}` in the source, 1-based, frontmatter counted |
| `regions[]` | `{kind, lines, body}` for each span the section is made of |
| `headings[]` | `{depth, text, id, line}` for every heading inside it |
| `facts` | the component's typed data, absent for `text` |

A section is an H2 and everything under it (IMPL-0036 question 1). The
exporter cuts a document into spans, a depth-0 region or an H2 outside
every region, and a phase is a region of its own, so "Implementation
Phases" is one H2 over ten spans. A span with an H2 opens a section; a
span without one joins the section before it when one component draws
both, and opens its own when not, so a section has one component.
`regions[]` lists the spans, which is what lets the Go writer keep
cutting today's tabs from the model.

`component` is one of `text`, `cards`, `scope`, `decision`,
`consequences`, `alternatives`, `risks`, `criteria`, `checklist`,
`phases`, `findings`, `verdict`, `procedures`, `scenarios`,
`last-verified`, and `questions`: the rows of DESIGN-0025 §4's table,
unchanged. A surface that meets a name it does not know draws the
section as text, so a newer model never breaks an older surface.

Facts carry **structure, state, and lines, and no content**. A phase is
its token, title, heading line, progress counts, and tasks; a task is its
state, its skipped or deferred note, and its line range. The surface
takes the content from its own markdown render of those lines. That is
the rule `components.go` follows today ("structure from the facts,
content from the nodes at those lines"), now stated as the contract
between Go and React.

**One schema, generated types.** The model's schema is written once, as
`api/layout.schema.json` (JSON Schema 2020-12, every object closed, like
the CLI's schemas), and the OpenAPI spec and `inspect.schema.json` both
refer to it. TypeScript's types are generated from it by the gates the
UI already has (`gen-api-check`, `gen-cli-check`). Go's are written by
hand in `pkg/layout` and held to the schema by a contract test, which is
how every other DTO in the repository works today (question 13).

Two details matter for the browser surfaces:

- **Heading ids come from the model.** Go slugs with `docparse` and the
  site with `rehype-slug`, and nobody has checked that they agree on
  every heading. `DocumentView` sets each heading's id from
  `headings[].id` by line, so a link written against an exported page
  lands on the same heading in the reader.
- **Widgets stay out of it.** A `docz-flow`, `docz-stepper`, or
  `docz-scorecard` fence is content. Go and TypeScript each validate and
  draw it already, held together by the shared widget corpus.

### 3. The page layout

A document is one scrolling page. Sections follow each other in document
order, each under its title, and the outline rail takes over the job the
tab bar did.

```text
+---------------------------------------------------------------+
| site / type label                     id   status      [mode] |
+-----------------------------------------------+---------------+
| EYEBROW                                       | ON THIS PAGE  |
| Title                                         |  Overview     |
| summary paragraph                             |  Scope        |
| id  status  author  created                   | >Phases  3/10 |
|                                               |    Phase 1    |
| Overview                                      |    Phase 2    |
|   text                                        |  Testing      |
|                                               |  Open         |
| Phases                    [All] [Open] [Done] |  questions  2 |
|   +-- Phase 1: Foundations ---------- 8/8 --+ |               |
|   | tasks                                   | |               |
|   +-----------------------------------------+ |               |
|                                               |               |
| source path · sha256 · docz version           |               |
+-----------------------------------------------+---------------+
```

- **The reading column** is the site's: the width, the serif body face,
  and the heading scale a markdown page has today. Components (phase
  cards, callouts, tables) may run wider than the text measure, as code
  blocks do.
- **The rail** lists each section, and under the current section its
  headings. A section whose facts carry a count shows it: phases done of
  total, questions still open. The current entry is marked from scroll
  position. Below the frame's 1181px breakpoint the rail becomes the
  "On this page" disclosure above the article, as on a markdown page.
- **A section** keeps its component. Nothing about a phase card, a
  decision callout, or a question expandable changes except its tokens
  and type.
- **Print** drops the rail and the top bar and opens every expandable.

Why not keep the tabs: a tab hides most of the document, so the browser's
find, a heading link, and print each need special handling, and a rail
beside a tab bar would be two navigations over one page. The rail does
what the tabs did and what they could not (question 1).

### 4. The reader

`ui/src/layout/` holds `DocumentView`, which takes a document's markdown
and its layout and returns the content and the rail's entries:

1. The markdown goes through the existing pipeline once, with line
   stamps on (the review mode's `data-line`, which becomes the pipeline's
   normal output for documents).
2. Top-level nodes are assigned to a section by start line, the same rule
   the Go writer uses.
3. Each section is drawn by the React component its `component` names,
   which reads the section's facts and picks the rendered nodes at the
   lines they name. An unknown component, or facts that do not match the
   nodes, is the section as text.

`routes/doc.tsx` fetches the document and its layout together and hands
the rail a `TocList` built from the model, so the rail is never empty for
a document. One header is drawn: the site's, with the eyebrow, title,
summary, and pills from `header`. Under it sit two closed disclosures:
Lifecycle, as today, and Details, which holds what the pills do not show
(repository, source path, and the html/md/json switch) in place of the
open metadata table (question 7).

What leaves `ui/`: `DocPane`, the import of `pkg/theme/runtime.js`, the
`?tab=` parameter, the generated `fragments.json` and
`hostile-fragments.json`, and the fragment path of the XSS suite. The
document goes through `rehype-sanitize` like every other markdown the
site renders. `?tab=<name>` on an old link redirects to `#<section id>`.

**Fallback.** When the layout request fails, or the API is older than the
endpoint, the reader shows today's flat render, which already has a rail.
So the site and the API can ship in either order.

### 5. The look

One look replaces the export's own. `pkg/theme` gains a theme generated
from the design system's token file, as `charcoal` is today but with both
a light and a dark set, and it becomes the default. The token names in
`pkg/theme` do not change (they are semver-governed); only the values
and where they come from do.

| Part | Today | After |
| --- | --- | --- |
| Colours | `paper` by default, docz's own | the design system's, light and dark, generated |
| Body face | the theme's sans stack | the site's serif stack, system fallbacks |
| Label and UI face | the theme's sans stack | IBM Plex Sans, system fallbacks |
| Code face | system mono | JetBrains Mono, system fallbacks |
| Radii, borders | 12px cards in `paper` | the design system's |
| Navigation | sticky tab bar | outline rail |
| Width | 1080px, 760px text | the site's reading column plus the rail |

**One set of tokens, two stylesheets, and a test between them**
(amended 2026-12-29 by IMPL-0036 questions 2 and 3). As first written,
this section had the Go writer and the React components emit the same
class names and share `pkg/theme/components.css`. The approved mockup
draws a document with the design system's own parts (`Card`,
`ProgressBar`, `Checkbox`, `Disclosure`), which are styled by Tailwind
and ship no stylesheet Go could embed. So the reader and the review page
are built from the package's parts, `pkg/theme/components.css` is
written to match them for the export, and a browser test compares the
two (IMPL-0037 Phase 4). What they share is the tokens: the `docz` theme
is generated from the package's, and both surfaces read it. The reading
column's prose rules move the other way: they live in `ui/src/theme/tokens.css` today and the export
needs them, so the generator that writes the tokens also writes the prose
rules into `pkg/theme` (question 5).

**The export stays self-contained.** No font is fetched or embedded; the
page names the faces and falls back, as `charcoal` does (question 4). The
content security policy is unchanged. Without JavaScript the page is
complete, since nothing is hidden behind a tab; the script only marks the
rail's current entry, runs the task filter and copy buttons, toggles the
mode, and draws widgets. `runtime.js` loses its tab code.

### 6. The exported page

`pkg/export/html` keeps `Render`, `Export`, `Page`, and their options.
Inside, it calls `layout.Build` and writes each section with the writers
it has, into the new frame of §3. The standalone page has a top bar (the
site name and type label, the id and status, the mode toggle) and no
left sidebar, since a single file has nothing to navigate to. The
multi-document run's `index.html` takes the same frame.

Every golden and every page hash changes once, with the frame. The
refactor onto `pkg/layout` lands first, on its own, with the goldens
byte-identical, so the model is proven before anything is redesigned.

### 7. The review page

The review page draws its document with `DocumentView` in place of its
flat render. `docz inspect --format json` gains a `layout` field, so the
page gets the same model the reader does without a server. Line anchors
keep working because the view is built from the line-stamped render:
sections regroup nodes and do not rewrite them.

```text
+-----------------------------------------------------------------+
| docz-review   [DESIGN-0032] [IMPL-0001]          status  [mode] |
+-----------+----------------------------------+------------------+
| OUTLINE   | header                           | QUESTIONS   2/12 |
|  Overview | findings, round diff             |  1. ...          |
| >Design   |                                  |  2. ...          |
|  Testing  | section                          | ANNOTATIONS      |
|  Open     |   component                      |  ...             |
|  questions|                                  | [Approve]        |
|           |                                  | [Request changes]|
+-----------+----------------------------------+------------------+
```

The outline sits on the left, where the site has its sidebar, and the
review panel stays on the right at its present width. An open question
is drawn once: as the answering card in the panel, with the section in
the document showing the question's text and a link to its card. This
replaces IMPL-0031, which is withdrawn (question 9).

### 8. docz-api

`GET /api/v1/repos/{owner}/{name}/types/{type}/docs/{doc_id}/layout`
returns the model of §2, computed per request from the stored markdown
with the type's heading spec, exactly as the fragment is today. Relative
links are not in the model; the site's pipeline already resolves them
from the repository's document index.

`…/html` keeps working and is marked deprecated (question 6). It serves
the fragment in the new frame's markup, for a host that is not the site.

### 9. What this changes for other designs

| Document | Effect |
| --- | --- |
| DESIGN-0025 | §4's tab table becomes the section and component table; §3's themes and §5's runtime are amended |
| DESIGN-0026 | question 1 is reversed (the reader no longer embeds a fragment); §4 to §7 are superseded; the shell and the type accents stand |
| DESIGN-0028 | the non-goal "a document reads exactly as it does today" ends; the two-vocabulary rule stands, since `pkg/theme` keeps its token names |
| IMPL-0031 | withdrawn; its outline-from-Go decision is carried here |
| DESIGN-0027 | likely out of date and not weighed here; if it is revived, `pkg/layout` is the package its §2 wanted |
| PR #258 | its mockup's radio-input tabs are unnecessary once the page has no tabs; the page of §3 with its script removed is the artifact page |
| INV-0040 | parked on the unpushed local branch `docs/rust-rewrite-and-spec-types`; its "Go types generated from the specs" shape is question 13's option b |
| Issue #145 | the runbook's typed fields reach the site through `facts`; whether the API also needs them as a field of `getDoc` is left to that issue |

<!--docz:detailed-design:end-->

<!--docz:api-changes:start-->
## API / Interface Changes

- **`pkg/layout`** (new, public): `Build`, `Options`, `Layout`,
  `Section`, `Heading`, and one facts type per component, all with JSON
  tags. Marked experimental until the three surfaces have shipped on it.
- **`pkg/export/html`**: no signature changes. Pages, fragments, and
  their hashes change. `RenderOptions.Fragment` stays.
- **`pkg/theme`**: a new theme name, the new default; `components.css`
  restyled under the same class names plus new ones for the frame and
  rail; `runtime.js` without tabs (`docz.showTab` stays as a function
  that scrolls to the section, since the global is public).
- **CLI**: `docz inspect --format json` gains `layout`
  (`inspect.schema.json` `$version` 1.3, since 1.2 was already taken;
  optional, so older output still validates). `docz export html` writes the new page; `--fragment` and
  `--theme` stay.
- **docz-api** (spec 1.10.0, additive): the `layout` endpoint and its
  `DocumentLayout` schema; `getDocHtml` marked `deprecated: true`.
- **Config**: `html.theme` accepts the new name; what the old names do is
  question 3. `DOCZ_THEME` and the chart's `site.config.theme` follow the
  same answer.
- **ui**: `?tab=` is no longer written; the html/md switch keeps its two
  segments, the first now the site's own render.
- **Plugins**: docz-html's `references/layout.md` and `components.md`
  are rewritten for sections, with a version bump; docz-review needs a
  docz new enough to report `layout` and falls back to its flat render
  without it.

<!--docz:api-changes:end-->

<!--docz:data-model:start-->
## Data Model

None. The model is computed per request from `documents.raw_md`, a parse
of one document with no markdown render, which is cheaper than the
fragment it replaces. Storing it at ingest, keyed by content hash, is
possible later and would let the type index show phase progress without
parsing; it is not part of this design.

<!--docz:data-model:end-->

<!--docz:testing:start-->
## Testing Strategy

- **The refactor is byte-neutral.** `pkg/export/html` moves onto
  `pkg/layout` with every existing golden unchanged, before any redesign.
- **Layout goldens.** `pkg/layout/testdata/` holds a `.layout.json` per
  corpus document, across the six type packages' corpora and the parity
  fixtures. `FuzzBuild` holds `Build` to never panicking and to line
  ranges that are ordered, in bounds, and non-overlapping.
- **One corpus, two writers.** The UI reads the same `.layout.json`
  files and their documents. For each, `DocumentView` must draw the same
  sections in the same order with the same component, heading ids, and
  counts as the Go writer's golden page, compared as a reduced outline of
  both (section ids, component names, heading ids, task states), not as
  HTML. This is the widget corpus's method applied to the layout.
- **Contract.** The endpoint in the OpenAPI contract test; `layout` in
  the CLI's JSON contract fixtures, which docz-review's suite reads.
- **Safety.** The reader's XSS suite runs hostile documents through
  `DocumentView`; the fragment path and its generated fixture go.
  `FuzzRender` stays on the export.
- **Look.** Contrast for the new theme in both modes, the existing
  `theme_test.go` rules (every token in every mode, no literal colour),
  and a drift check on the generated theme and prose rules.
- **Browser.** `reader-pane.spec.ts` is rewritten: the rail lists a
  document's sections, marks the current one on scroll, and reaches a
  heading from a link; the IMPL filter, a question, a widget, and a
  diagram still work; axe passes. `export-html.spec.ts` checks the same
  on a page from `file://` with no network request, and once more with
  JavaScript off. The review e2e checks an annotation still anchors
  inside a phase card.

<!--docz:testing:end-->

<!--docz:rollout:start-->
## Migration / Rollout Plan

1. **`pkg/layout`**, with `pkg/export/html` refactored onto it and its
   goldens unchanged.
2. **The model's two outlets**: the API endpoint (spec 1.10.0) and
   `docz inspect`'s `layout`.
3. **The reader**: `ui/src/layout/`, the rail, one header; `DocPane` and
   the fragment fixtures removed. This fixes the missing sidebar and can
   release alone. It ships in the `docz` look: the theme's tokens are
   generated in this step, because the design system's parts cannot sit
   on a `paper` surface (IMPL-0036 question 3). The export keeps `paper`
   as its default until step 4.
4. **The look**: the generated theme and prose rules, the export's new
   frame, the goldens regenerated once.
5. **The review page** on `DocumentView` in its new frame.
6. **Deprecations and docs**: `getDocHtml`, the theme names, the
   plugins' references, and the status changes of §9's documents.

Steps 1 to 3 change nothing a reader of an exported page sees. Step 4 is
the visible one for exports and moves every page hash, so it is one
release with a note. A site newer than its API falls back to the flat
render at every step.

<!--docz:rollout:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. Tabs or one scrolling page?

- **a. One scrolling page with the outline rail, on all three
  surfaces.** *(recommendation)* The rail replaces the tab bar; find,
  links, print, and no-JavaScript all work with no special case.
- b. Keep the tabs and add the rail, which lists the open tab's headings.
  Least change to the export, but two navigations over one page.
- c. One page in the reader and the review page, tabs kept in the export.
  The export stops matching the site, which is the thing being fixed.
- d. Other.

> **Resolved 2026-12-28: (a).** One scrolling page with the outline rail on
> all three surfaces; the tab bar goes.

### 2. How does React get the layout?

- **a. Go computes a model (`pkg/layout`), served by docz-api and
  `docz inspect`; React draws it.** *(recommendation)* One definition of
  the layout, about fifteen React components to write, and the same
  model serves any later surface.
- b. Port the outline, the layout table, and the typed parsers to
  TypeScript, held to Go by goldens. No API change, but two copies of
  roughly 2,000 lines to keep equal.
- c. Keep the fragment and bolt a rail onto it by reading its headings
  from the DOM. Smallest change; keeps the injection, the two headers,
  and the two looks.
- d. Other.

> **Resolved 2026-12-28: (a).** `pkg/layout` computes the model, docz-api and
> `docz inspect` serve it, React draws it.

### 3. What happens to `paper`, `classic`, and `charcoal`?

- **a. One look. A new theme generated from the design system, light and
  dark, is the default; `charcoal` becomes another name for it; `paper`
  and `classic` stay accepted in config and `--theme` but select the new
  look, with a note on stderr.** *(recommendation)* Nothing breaks, and
  every component is designed and contrast-checked once, not three
  times.
- b. Add the new theme as the default and keep `paper` and `classic` as
  real, maintained looks. Anyone who chose `paper` keeps it; every new
  component costs three designs.
- c. As a, and remove the two names at the next major.
- d. Other.

> **Resolved 2026-12-28: (a).** One look, named `docz`: the design system
> gives its look no name of its own (its token sets are `light` and `dark`),
> so there is none to take. `charcoal` becomes another name for it; `paper`
> and `classic` stay accepted and select the new look with a note on stderr.

### 4. Fonts in an exported page

- **a. Name the site's faces and fall back to system fonts; embed
  nothing.** *(recommendation)* A page stays small and its policy stays
  `default-src 'none'`. It matches the site exactly on a machine with
  the fonts and closely on one without.
- b. Embed the three faces as `data:` fonts in every page. An exact
  match everywhere, for several hundred kilobytes a page and a
  `font-src data:` in the policy.
- c. a by default, b behind `--fonts embed`.
- d. Other.

> **Resolved 2026-12-28: (a).** Faces are named with system fallbacks; nothing
> is embedded.

### 5. Where do the shared styles live?

- **a. `pkg/theme` stays the source for component styles, and a Bun
  generator (like `gen-charcoal`) writes the tokens and the reading
  column's prose rules into it from `ui/`, with a drift check.**
  *(recommendation)* Go keeps embedding plain CSS and needs no Node at
  build time.
- b. Author everything in `ui/` and compile one stylesheet into
  `pkg/theme` at build time. One home for styles, but `just build` then
  needs Bun and the registry token.
- c. Hand-maintain both and compare them in a test.
- d. Other.

Checked against the package's public source on 2026-12-28 (0.7.0;
docz pins 0.6.0): `tokens.css` and `tokens.json` are plain and usable by
Go as they are. Every component is a React file styled by Tailwind
classes, and each `parts/*.css` holds only `@source` lines naming that
file, so the package ships no finished CSS for any component. An
exported page therefore cannot import a part; it needs rules written
against the tokens (a) or compiled by Tailwind at build time (b). The
blocks a document view would use in React exist: `outline`,
`progress-bar`, `disclosure`, `details-grid`, `segmented-control`,
`stepper`, `flow`, and `code-block`.

> **Resolved 2026-12-28: (a).** `pkg/theme` stays the source, written by a Bun
> generator with a drift check. The package's source confirms it ships no
> finished component CSS.

### 6. The `/html` endpoint and `--fragment`

- **a. Keep both, mark the endpoint deprecated in the spec, and remove
  them at the next major of each contract.** *(recommendation)* Nothing
  in this repository calls them after step 3, but both are published.
- b. Remove the endpoint now, as nothing known calls it. A breaking
  change to the 1.x spec.
- c. Keep both with no deprecation, as the way a non-docz host embeds a
  document.
- d. Other.

> **Resolved 2026-12-28: (a).** Both stay; `getDocHtml` is marked deprecated
> and both go at the next major of each contract.

### 7. The metadata table and the lifecycle in the reader

- **a. One header from the model (eyebrow, title, summary, pills). The
  metadata table folds into a closed "Details" disclosure beside the
  Lifecycle one, holding only what the pills do not show: repository,
  source path, and the html/md/json switch.** *(recommendation)* The
  title is the first thing on the page again.
- b. Leave the table and lifecycle open above the header, as today, and
  drop the pills from the header.
- c. Move both into the right rail under the outline, which reverses
  IMPL-0002 Phase 5's "the rail is the table of contents only".
- d. Other.

> **Resolved 2026-12-28: (a).** One header from the model; the metadata table
> becomes a closed Details disclosure beside Lifecycle.

### 8. Code highlighting in the export

- **a. Leave exported code unhighlighted, as DESIGN-0025 question 8
  decided, and accept that as the one visible difference from the
  site.** *(recommendation)* It keeps this design to layout and look.
- b. Highlight in Go with chroma, classes styled from tokens. Closer to
  the site, a new dependency under `pkg/export/`, and colours that will
  not match Shiki's exactly.
- c. Decide in a follow-up design.
- d. Other.

> **Resolved 2026-12-28: (a).** Exported code stays unhighlighted.

### 9. IMPL-0031

- **a. Withdraw it; this design's step 5 replaces it.**
  *(recommendation)* It was never started and its premise (the review
  page copies the export's tabs, the reader does not share the
  components) is reversed here.
- b. Keep it and rewrite it as the IMPL for step 5.
- c. Other.

> **Resolved 2026-12-28: (a).** IMPL-0031 is withdrawn and issue #212 moves to
> this design's review-page step.

### 10. Where does the review page's outline go?

- **a. A left column, where the site has its sidebar; the review panel
  stays on the right.** *(recommendation)* Three columns on a wide
  screen, the outline collapsing to a disclosure first.
- b. In the right panel above the questions, as one more collapsible
  group. Two columns, a longer panel.
- c. No outline on the review page; the document tabs and scrolling are
  enough for a document under review.
- d. Other.

> **Resolved 2026-12-28: (a).** The outline is a left column; the review panel
> stays on the right.

### 11. One IMPL or several?

- **a. Two: one for steps 1 to 3 (the model and the reader, which fixes
  the sidebar), one for steps 4 to 6 (the look, the export, the review
  page).** *(recommendation)* The first is useful alone and is the lower
  risk half.
- b. One IMPL with six phases.
- c. Three, with the review page on its own.
- d. Other.

> **Resolved 2026-12-28: (a).** Two IMPLs: the model and the reader first,
> then the look, the export, and the review page.

### 12. Is `pkg/layout` the right home?

- **a. A new public package `pkg/layout`, a sibling of `pkg/wiki`,
  experimental at first.** *(recommendation)* docz-api and `cmd/` can
  both import it, and it needs no markdown renderer.
- b. Exported from `pkg/export/html` as `html.Layout(...)`. No new
  package, but a caller that wants the model pulls in the HTML exporter
  and goldmark.
- c. `pkg/export/internal/outline`. `cmd/` and
  `internal/httpapi` cannot import it, so each would need a wrapper in
  `pkg/export/html` anyway.
- d. Other.

> **Resolved 2026-12-28: (a).** A new public package `pkg/layout`,
> experimental at first.

### 13. Are the model's Go types written or generated?

- **a. Written by hand in `pkg/layout`, held to
  `api/layout.schema.json` by a contract test; TypeScript generated from
  the schema as today.** *(recommendation)* No new tooling in this
  design, and the schema is already the one source another language
  would generate from.
- b. Generate the Go types from the schema too, as the first use of a Go
  generator in the repository (INV-0040's shape E, whose generator
  spikes have not been run). `pkg/layout` is public, so the generated
  names become semver-governed.
- c. Go further and start a `docz gen` tool that emits the type
  packages' `Doc` types for Go, TypeScript, and other languages from one
  spec. Types can be generated; the parsers behind them cannot, which
  INV-0040 Observation 6 found is most of each package. A design of its
  own, after INV-0040 is taken back up.
- d. Other.

> **Resolved 2026-12-28: (a).** Hand-written Go types held to the schema by a
> contract test. Option c, a `docz gen` tool for the type packages, is set
> aside for later, after INV-0040 is taken back up; it is not rejected.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- The mockup, built in the real app from the design system's own
  components, as three static pages with a light and dark toggle:
  [the reader](../../ui/design/0032/snapshots/reader.html),
  [the exported page](../../ui/design/0032/snapshots/export.html), and
  [the review page](../../ui/design/0032/snapshots/review.html)
- [DESIGN-0025: docz-html](0025-docz-html-standalone-html-pages-from-docz-documents-and-one.md)
  §3 (themes), §4 (layout by region kind), §5 (the runtime)
- [DESIGN-0026: the shell and the reader's documents](0026-docz-sites-shell-in-repo-guardians-look-and-the-readers.md)
  question 1, §4 to §7
- [DESIGN-0028: the shared design system](0028-docz-site-and-docz-reviews-page-on-the-shared-design-system.md)
  §4, §10, §11
- [DESIGN-0024: docz-review](0024-docz-review-a-blocking-review-page-for-agent-written-documents.md)
- [IMPL-0031](../impl/0031-the-review-page-laid-out-like-docz-htmls-exported-page.md),
  [IMPL-0032](../impl/0032-the-repo-guardian-look-shell-the-readers-document-pane.md),
  [IMPL-0033](../impl/0033-docz-site-and-docz-reviews-page-onto-the-design-system-package.md)
- [PR #258](https://github.com/donaldgifford/docz/pull/258), the pull
  request artifact page, and
  [issue #212](https://github.com/donaldgifford/docz/issues/212), the
  review page's layout
- [INV-0036: design-system adoption](../investigation/0036-docz-site-on-the-shared-design-system-or-docz-as-a-backend-of.md)
- [`ui/src/routes/doc.tsx`](../../ui/src/routes/doc.tsx) and
  [`doc-pane.tsx`](../../ui/src/components/doc-pane.tsx), the reader's
  document route and the pane this design removes
- [`internal/httpapi/fragment.go`](../../internal/httpapi/fragment.go),
  the fragment endpoint
- [`pkg/export/html`](../../pkg/export/html/), whose `outline.go`,
  `layout.go`, `facts.go`, and `questions.go` become `pkg/layout`
- [`internal/mcp/fields.go`](../../internal/mcp/fields.go), the typed
  fields the MCP server already parses

<!--docz:references:end-->
