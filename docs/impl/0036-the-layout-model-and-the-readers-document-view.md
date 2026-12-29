---
id: IMPL-0036
title: "The layout model and the reader's document view"
status: Draft
author: Donald Gifford
created: 2026-12-28
---

<!-- markdownlint-disable-file MD024 MD025 MD041 -->

# IMPL-0036: The layout model and the reader's document view

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Objective](#objective)
- [Scope](#scope)
  - [In Scope](#in-scope)
  - [Out of Scope](#out-of-scope)
- [Implementation Phases](#implementation-phases)
  - [Phase 1: The model's sections](#phase-1-the-models-sections)
    - [Tasks](#tasks)
    - [Success Criteria](#success-criteria)
  - [Phase 2: The model's facts](#phase-2-the-models-facts)
    - [Tasks](#tasks-1)
    - [Success Criteria](#success-criteria-1)
  - [Phase 3: The export on the model](#phase-3-the-export-on-the-model)
    - [Tasks](#tasks-2)
    - [Success Criteria](#success-criteria-2)
  - [Phase 4: The model's two outlets](#phase-4-the-models-two-outlets)
    - [Tasks](#tasks-3)
    - [Success Criteria](#success-criteria-3)
  - [Phase 5: The document view, the rail, and the header](#phase-5-the-document-view-the-rail-and-the-header)
    - [Tasks](#tasks-4)
    - [Success Criteria](#success-criteria-4)
  - [Phase 6: The components](#phase-6-the-components)
    - [Tasks](#tasks-5)
    - [Success Criteria](#success-criteria-5)
  - [Phase 7: Remove the fragment path, and the gates](#phase-7-remove-the-fragment-path-and-the-gates)
    - [Tasks](#tasks-6)
    - [Success Criteria](#success-criteria-6)
  - [Phase 8: Release and the homelab walk](#phase-8-release-and-the-homelab-walk)
    - [Tasks](#tasks-7)
    - [Success Criteria](#success-criteria-7)
- [File Changes](#file-changes)
- [Testing Plan](#testing-plan)
- [Dependencies](#dependencies)
- [Open Questions](#open-questions)
  - [1. What is one section of the model?](#1-what-is-one-section-of-the-model)
  - [2. What are the React components built from?](#2-what-are-the-react-components-built-from)
  - [3. What look does the reader show when this plan ships?](#3-what-look-does-the-reader-show-when-this-plan-ships)
  - [4. Counts in the rail](#4-counts-in-the-rail)
  - [5. Is layout always in docz inspect's output?](#5-is-layout-always-in-docz-inspects-output)
  - [6. Pull requests and the release](#6-pull-requests-and-the-release)
  - [7. The design system's version](#7-the-design-systems-version)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:objective:start-->
## Objective

Build the layout model in Go, serve it from docz-api and `docz inspect`,
and draw a docz document in docz-site's reader from it, in React, with
the "On this page" rail every markdown page already has. This is steps 1
to 3 of DESIGN-0032's rollout. When it is done the reader holds no
server-rendered HTML, and a document has one header and one rail.

**Implements:**
[DESIGN-0032](../design/0032-one-document-layout-for-the-reader-the-export-and-the-review.md),
§1 to §4 and §8, rollout steps 1 to 3. IMPL-0037 implements the rest.

<!--docz:objective:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- `pkg/layout`: `Build`, the model's types, its goldens and fuzz test,
  and `api/layout.schema.json`.
- `pkg/export/html` refactored onto `pkg/layout` with every golden
  byte-identical. The exported page still has tabs when this plan ends.
- docz-api's `…/docs/{doc_id}/layout` endpoint (spec 1.10.0).
- `docz inspect --format json`'s `layout` field.
- `ui/src/layout/`: `DocumentView` and one React component per name in
  the model's component list.
- The reader's route on the model: the rail, one header, the Lifecycle
  and Details disclosures, the fallback to the flat render.
- Removing `DocPane`, the site's import of `pkg/theme/runtime.js`, the
  `?tab=` parameter, and the fragment fixtures.
- One release of docz-api, docz-site, the CLI, and the chart.

<!--docz:in-scope:end-->

<!--docz:out-of-scope:start-->
### Out of Scope

- The exported page's new frame, its fonts, and the removal of its tabs
  (IMPL-0037).
- The review page (IMPL-0037). It keeps its flat render and ignores
  `layout` until then.
- Deprecating `getDocHtml` and `--fragment`, and the plugins' references
  (IMPL-0037).
- Storing the model at ingest. It is computed per request.
- Any change to a template, a region kind, or what `docz validate`
  checks.
- `@donaldgifford/ui-server`. Adopting it is later work with no issue
  yet.

<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

## Implementation Phases

Each phase builds on the previous one. A phase is complete when all its
tasks are checked off and its success criteria are met.

| Phase | Delivers | Seen by a reader |
| --- | --- | --- |
| 1 | `pkg/layout`: sections and headings | no |
| 2 | `pkg/layout`: facts for every component | no |
| 3 | `pkg/export/html` on the model | no |
| 4 | The endpoint and `docz inspect` | no |
| 5 | `DocumentView`, the rail, the header | yes |
| 6 | The components | yes |
| 7 | The fragment path removed, the gates | no |
| 8 | Release and the homelab walk | yes |

Rules for every phase:

- `just ci` passes, and `CHANGELOG.md` is regenerated in the last commit
  of a pull request.
- A pull request that cuts a release bumps `charts/docz/Chart.yaml` in
  the same pull request.
- What is learned goes in the `CLAUDE.md` of the area it is about.
- A place where the code has to differ from DESIGN-0032 is written into
  the design in the same commit, with a line saying why.

Two corrections to DESIGN-0032, found while planning, are made in
Phase 1: `inspect.schema.json` is already at `$version` 1.2, so `layout`
is 1.3; and a section needs its regions listed (question 1).

---

<!--docz:phase:start-->
### Phase 1: The model's sections

`pkg/layout` with everything but facts: a document cut into sections,
each with its component name, lines, and headings. The mockup's
`ui/design/0032/model.ts` is a sketch of the output and is not the rule;
the rule is `pkg/export/html`'s `outline.go` and `layout.go`.

<!--docz:tasks:start-->
#### Tasks

- [x] Write `api/layout.schema.json` (JSON Schema 2020-12, every object
  closed): `schema_version`, `header`, `sections[]`, `inferred`,
  `problems[]`, with `facts` left as an open object until Phase 2.
- [x] Embed it from the `api` package beside the CLI's schemas, and add
  it to the test that holds every schema closed.
- [x] Create `pkg/layout` with `doc.go` (marked experimental), `Build`,
  `Options` (the type's heading spec, as `html.RenderOptions` takes it),
  `Layout`, `Header`, `Section`, `Heading`, and `Problem`, all with
  snake_case JSON tags.
- [x] Move the cutting rules from `pkg/export/html/outline.go` into it:
  the gap rules, intro attachment, dropped ToC, and what counts as
  content. Keep the behaviour, including for a document with no regions.
- [x] Group the spans into sections by question 1's answer, and record
  each section's regions.
- [x] Move `layout.go`'s kind-to-component table. The tab labels stay in
  `pkg/export/html`, which still needs them until IMPL-0037.
- [x] Section ids: slug the title with `docparse`'s slugger, unique in
  the document. Heading ids from `docparse.Headings`.
- [x] `header`: eyebrow, title, id, status, author, created, and the
  line range of the lead paragraph, by the rule `page.go` uses today.
- [x] `Build` fails only for what the type packages fail for. Anything
  else it cannot lay out becomes a `text` section and a `problems` entry.
- [x] Add `pkg/layout` to `pkg/doczcore/layer_test.go`'s rules: it may
  import the core and the type packages, and no renderer.
- [x] Goldens: `pkg/layout/testdata/<type>/<name>.layout.json` for every
  document in the six type packages' corpora and the parity fixtures,
  written by `-update`.
- [x] A test that validates every golden against the schema.
- [x] `FuzzBuild`: never panics; section and heading lines are ordered,
  in bounds, and do not overlap; ids are unique.
- [x] Add `pkg/layout` to the consumer module's smoke test
  (`test/consumer`).
- [x] Amend DESIGN-0032 §2 and "API / Interface Changes" with the two
  corrections above, and §5 and rollout step 3 with questions 2 and 3's
  answers: the reader is built from the design system's parts and ships
  in the `docz` look.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just test` and `just test-consumer` pass, with every test in
  `pkg/layout` parallel.
- Every corpus document has a golden, and every golden validates against
  the closed schema.
- `FuzzBuild` runs for five minutes locally with no finding.
- `go list -deps ./pkg/layout` names no markdown renderer and nothing
  under `pkg/export` or `internal`.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 2: The model's facts

Each component's typed data, taken from the type packages by region
kind. Facts carry structure, state, and lines, and never content.

<!--docz:tasks:start-->
#### Tasks

- [x] Define one facts type per component that has facts, and close each
  in the schema: `phases`, `questions`, `scope`, `cards`, `decision`,
  `consequences`, `alternatives`, `risks`, `criteria`, `checklist`,
  `findings`, `verdict`, `procedures`, `scenarios`, `last-verified`.
- [x] `phases`: per phase its token, title, heading line, done and total
  counts, and tasks; per task its state, its skipped or deferred note,
  and its line range; the criteria region's lines. From `pkg/impl`, as
  `facts.go`'s `phase` and `phaseProgress` read it.
- [x] `questions`: per question its number, title line, option lines
  with the recommended one marked, and the resolution's choice, date,
  and lines. From `kinds`, as `questions.go` reads it.
- [x] `procedures` and `scenarios` from `pkg/runbook`; `decision`,
  `consequences`, and `alternatives` from `pkg/adr`; `findings` and
  `verdict` from `pkg/investigation`.
- [x] The remaining components' facts are line ranges of the parts they
  lay out (the two cards of `scope`, each criterion, each risk row).
- [x] Read each type package lazily and once, by region kind and never
  by type name, as `facts.go`'s `once` does.
- [x] Facts that do not parse leave the section as `text` with a
  `problems` entry naming the line.
- [x] A section's count for the rail (done of total, questions open) is
  a field of the section, so a surface needs no component code to show
  it.
- [x] Regenerate the goldens and extend `FuzzBuild`: every line range in
  facts lies inside its section.
- [x] A test per component over a small document written for it, beside
  the corpus goldens.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- Every component name in DESIGN-0032 §2's list appears in at least one
  golden with facts, and the schema has no open object left.
- The counts in an IMPL's golden equal what `docz inspect` and the MCP
  server's `get_impl_progress` report for the same document.
- No string in any facts value is document prose other than a title, a
  token, or a note.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 3: The export on the model

`pkg/export/html` stops deciding the layout and asks `pkg/layout`. The
page it writes does not change by one byte.

<!--docz:tasks:start-->
#### Tasks

- [x] `render.go` calls `layout.Build` once per document and builds its
  tabs from the model's sections and their regions, with the tab labels
  it keeps.
- [x] `components.go`, `facts.go`, and `questions.go` take structure
  from the model's facts and keep writing content from the nodes at
  those lines. Their own calls into the type packages go.
- [x] Delete what moved: the cutting code in `outline.go`, the component
  table in `layout.go`, and the parsing half of `facts.go`.
- [x] Keep `Render`, `Export`, `Page`, and every option's signature.
- [x] Run the package's goldens, the page hashes, `FuzzRender`, and the
  safety tests with no `-update`.
- [x] Run `go test ./internal/httpapi` with no `-update`: the fragment
  fixtures the UI embeds must not move either.
- [x] Benchmark `Render` on the largest corpus document before and
  after, and record both numbers in the pull request.
  `BenchmarkRender` (`pkg/export/html/bench_test.go`), one CPU, the
  two binaries run in turn six times, best of each: DESIGN-0014
  (101 KB) 2.58 ms before and 2.60 ms after; the largest IMPL (52 KB)
  4.26 ms before and 3.84 ms after. Allocations rise 5% and 1%.
- [x] Update `pkg/export/CLAUDE.md` and `pkg/CLAUDE.md` for where the
  layout now lives.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `git diff --stat` shows no file under `pkg/export/html/testdata` or
  `ui/src/mocks/__generated__` changed.
- `just parity` and `just ci` pass.
- `Render` is no more than 10% slower on the benchmark document.
- `pkg/export/html` imports no type package directly.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 4: The model's two outlets

docz-api and the CLI hand the model out. Nothing reads it yet.

<!--docz:tasks:start-->
#### Tasks

- [x] `api/openapi.yaml` 1.10.0: `getDocLayout` at
  `/api/v1/repos/{owner}/{name}/types/{type}/docs/{doc_id}/layout`, the
  `DocumentLayout` schema referring to `layout.schema.json`'s shapes,
  and the same 401, 403, and 404 answers as `getDoc`.
- [x] `internal/httpapi/layout.go`: the handler, computing the model per
  request from the stored markdown with the type's heading spec, sharing
  the lookup `fragment.go` uses. A hidden document is `getDoc`'s 404.
- [x] Register the route beside `…/html` and add it to the OpenAPI
  contract test.
- [x] Handler tests with the standard library's `testing`: a document of
  each type, a hidden one, an unknown type, and a document `Build`
  refuses.
- [x] `cmd/inspect.go`: the `layout` field, by question 5's answer.
  `inspect.schema.json` to `$version` 1.3, the field optional.
- [x] Regenerate the CLI contract fixtures, and the review page's
  captured session (`just build && just ui gen-review-fixture`), which
  `cmd/review_fixture_test.go` holds.
- [x] `ui/src/cli/validate.ts` keeps accepting a docz with no `layout`;
  add the case to its tests.
- [x] Check the MCP server: `get_doc` is unchanged, and no tool gains
  the model in this plan.
- [x] `api/CLAUDE.md`, `cmd/CLAUDE.md`, and `internal/httpapi/CLAUDE.md`.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just api test`, `api::lint-openapi`, and `just ui gen-api-check` and
  `gen-cli-check` pass.
- Against the compose stack, the endpoint's answer for a document equals
  `docz inspect --format json`'s `layout` for the same file.
  **Deferred - human required:** Docker is not running in this session
  and the stack ingests with the GitHub App's credentials. Both outlets
  call `layout.Build` with the type's template spec, the type's name, and
  the repository's name, and each is tested against the schema.
- The review page's suite passes untouched, against output with and
  without `layout`.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 5: The document view, the rail, and the header

The reader draws a document from the model, with every section as text
for now. This phase alone fixes the missing rail.

<!--docz:tasks:start-->
#### Tasks

- [ ] Before this phase, in its own `patch` pull request: bump the
  design system to its newest version, with the lockfile,
  `just gen-charcoal`, and `go test ./... -update` together
  (question 7).
  deferred - human required: 0.7.0 is out and the site pins 0.6.0; the bump is its own pull request to push, label, and merge, so this phase is built on 0.6.0 and `just gen-charcoal` is run again after it
- [x] Extend the generator behind `just gen-charcoal` to also write
  `pkg/theme/tokens/docz.css`, light and dark, with its drift check and
  its contrast rows. The export's default theme does not change here
  (question 3).
- [x] The site draws every document surface in `docz`. `DOCZ_THEME` is
  still read and checked, changes nothing, and the server logs one line
  saying so at startup.
- [x] Generate the model's TypeScript types from the spec with orval,
  and add a demo `layout` handler to the MSW fixtures, fed by generated
  JSON from a Go test with `-update`, as the fragment fixtures are
  today.
- [x] The markdown pipeline renders a document with line stamps on
  outside the review mode (`preserveLines` and `data-line`), and returns
  its top-level nodes with their start lines.
- [x] `ui/src/layout/document-view.tsx`: assign each top-level node to a
  section by start line, draw each section under its title, and return
  the content and the rail's entries.
- [x] Set every heading's id from the model's `headings[].id` by line,
  not from `rehype-slug`.
- [x] A section whose component the view does not know, or whose facts
  do not match its nodes, is drawn as text.
- [x] `routes/doc.tsx`: fetch the document and its layout together, and
  hand `RepoFrame` a `TocList` built from the model: sections, and under
  each its headings one level down.
- [x] One header from the model's `header`: the id line, title, summary
  from the lead paragraph's lines, and the status, author, and created
  row. The body no longer repeats the lead paragraph.
- [x] Replace the open metadata table with a closed `Details` disclosure
  beside `Lifecycle`: repository, source path, and the html/md switch
  with the json link.
- [x] Below 1181px the rail is the "On this page" disclosure above the
  article, as on a markdown page.
- [x] Fallback: when the layout request fails or answers 404 for a
  document that exists, draw today's flat render with its rail, and log
  nothing to the user.
- [x] `?tab=<name>` on an old link redirects, with `replace`, to the
  section's hash.
- [x] The document view and its components load behind the route's lazy
  boundary; run `just ui bundle-budget`.
- [x] Tests: the rail's entries for a document of each type, the header,
  both disclosures, the fallback, and the redirect.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- Under `just ui dev-msw`, every demo document has a rail whose current
  entry follows the scroll position, in both modes.
- A document shows its title, summary, and status once.
- With the layout handler made to fail, the same documents render flat
  with a rail and no error panel.
- A link to a heading copied from the exported page of the same document
  lands on that heading in the reader.
- The eager bundle stays under the budget.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 6: The components

One React component per name in the model, each reading its facts and
picking the rendered nodes at the lines they name. They are built from
the design system's parts, as the mockup is (question 2).

<!--docz:tasks:start-->
#### Tasks

- [x] `phases`: a card per phase with its progress and count, its tasks
  as read-only checkboxes with skipped and deferred notes, its success
  criteria, and the All / Open / Done filter with "N of M phases
  complete".
- [x] `questions`: one disclosure per question, the recommended option
  marked, a resolved one closed with its choice, and the open and
  resolved counts.
- [x] `scope` and `cards`: the paired cards.
- [x] `decision`, `consequences`, `alternatives`.
- [x] `risks` and `criteria`.
- [x] `findings` and `verdict`.
- [x] `procedures` (numbered steps with verification and rollback) and
  `scenarios`.
- [x] `checklist` and `last-verified`.
- [x] Every component keeps the nodes it places, with their `data-line`,
  and never re-renders or copies their text.
- [x] No count in the rail (question 4): each section shows its own,
  and an issue on the design system asks for a trailing slot on an
  outline item.
- [x] The widgets and mermaid diagrams inside a component still draw.
- [x] Add each design-system part a component uses to `tokens.css` in
  order, so `parts.test.ts` passes.
- [x] A unit test per component over its Phase 2 test document's golden.
- [x] The parity test: for every corpus document, the view's reduced
  outline (section ids, component names, heading ids, task states,
  counts) equals the one reduced from the Go writer's golden page.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- Every corpus document passes the parity test, read from
  `pkg/layout/testdata` and `pkg/export/html/testdata` in place.
- The demo IMPL, design, ADR, investigation, and runbook each match the
  approved mockup's layout for the components it shows.
- No component file contains a literal colour or a `style` attribute.
- `vocabulary.test.ts` and `accent-utility.test.ts` pass.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 7: Remove the fragment path, and the gates

The reader stops being able to inject HTML, and every gate that held the
old path moves to the new one.

<!--docz:tasks:start-->
#### Tasks

- [x] Delete `doc-pane.tsx`, its tests, and the import of
  `pkg/theme/runtime.js`. Remove `pkg/theme` from what the site's build
  needs only if `gen-themes` no longer reads it (it still does).
- [x] Delete `mocks/__generated__/fragments.json` and
  `hostile-fragments.json`, `TestUIFragmentFixtures` and
  `TestUIHostileFragments`, and their entries in CI's path filters.
- [x] `doc-pane.xss.test.tsx` becomes the document view's: every payload
  in `xss-payloads.json`, as a document's markdown, through
  `DocumentView` with a model built for it.
- [x] Confirm `dangerouslySetInnerHTML` appears in `ui/src` only in
  `MermaidBlock`, and add a test that fails on another use.
- [x] Add the reader's document view, in each component's state, to
  `src/a11y/axe.test.tsx`.
- [x] Rewrite `e2e/reader-pane.spec.ts`: the rail lists the sections,
  marks the current one on scroll, and reaches a heading from a link;
  the task filter, a question, a widget, and a diagram work; full-rule
  axe passes in both shell modes.
- [x] `e2e/a11y.spec.ts` and `e2e/rendering.spec.ts` for the new page.
- [x] `ui/CLAUDE.md`: replace the document pane's section with the
  document view's, and `internal/httpapi/CLAUDE.md` for the fixtures.
- [x] Withdraw IMPL-0031 (`docz status set IMPL-0031 Cancelled`) with a
  line pointing here, and repoint issue #212 at IMPL-0037.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just ci` passes, and so does `just ui e2e`.
- `grep -r dangerouslySetInnerHTML ui/src` finds `mermaid-block.tsx`
  and its tests only.
- No request for `…/html` leaves the site in any e2e run.
- The XSS suite fails when sanitizing is switched off for the document
  view, checked once by hand.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 8: Release and the homelab walk

<!--docz:tasks:start-->
#### Tasks

- [ ] Bump `charts/docz/Chart.yaml`'s `version` and `appVersion` to the
  release, and regenerate the changelog last.
- [ ] Label and merge by question 6's answer.
  deferred - human required: nothing on `feat/layout-model` is pushed;
  splitting it into the three pull requests, labelling, and merging are
  the maintainer's.
- [ ] Deploy the API before the site on the homelab, and check the site
  falls back to the flat render in between.
  deferred - human required: needs the release above and the homelab.
- [ ] Walk the homelab: one document of each type in both modes, a
  document with a widget and a diagram, an old `?tab=` link, and a link
  to a heading.
  deferred - human required: needs the deployment above.
- [ ] Check the endpoint's latency on the largest document served there
  against the fragment's, from the server's metrics.
  deferred - human required: needs the deployment above.
- [ ] File an issue for anything the walk finds that is not a blocker.
  deferred - human required: there is no walk yet.
- [x] Revisit IMPL-0037 with what this plan taught: read its seven
  provisional answers again and revise its phases before it starts.
- [ ] Set this plan to Completed. DESIGN-0032 stays Draft until
  IMPL-0037 is done.
  deferred - human required: the release and the walk above come first.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The release is published with the chart, and the homelab runs it.
- Every document walked has a rail and one header, and none shows the
  flat render once both halves are deployed.
- The layout endpoint's p95 on the homelab is no higher than the
  fragment endpoint's was.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:file-changes:start-->
## File Changes

| File | Action | Description |
| ---- | ------ | ----------- |
| `api/layout.schema.json` | Create | The model's schema |
| `pkg/layout/` | Create | `Build`, the model, facts, goldens, fuzz |
| `pkg/export/html/outline.go`, `layout.go`, `facts.go`, `questions.go` | Modify | Read the model; the cutting and parsing move out |
| `pkg/doczcore/layer_test.go` | Modify | `pkg/layout`'s import rules |
| `test/consumer/` | Modify | The new package in the smoke test |
| `api/openapi.yaml` | Modify | 1.10.0, `getDocLayout` |
| `internal/httpapi/layout.go` | Create | The endpoint |
| `internal/httpapi/ui_fixtures_test.go` | Modify | Layout fixtures in, fragment fixtures out |
| `cmd/inspect.go`, `api/cli/inspect.schema.json` | Modify | `layout`, `$version` 1.3 |
| `ui/src/layout/` | Create | `DocumentView` and the components |
| `ui/src/markdown/` | Modify | Line stamps and top-level nodes for documents |
| `ui/src/routes/doc.tsx` | Modify | The model, the rail, the header, the fallback |
| `ui/src/components/doc-meta-table.tsx` | Modify | The Details disclosure |
| `ui/src/components/doc-pane*.tsx` | Delete | The fragment pane and its tests |
| `ui/src/mocks/` | Modify | Layout fixtures; fragment fixtures deleted |
| `ui/src/theme/tokens.css` | Modify | The parts the components use |
| `ui/e2e/reader-pane.spec.ts` | Modify | Rewritten for the rail and sections |
| `charts/docz/Chart.yaml`, `CHANGELOG.md` | Modify | The release |
| `docs/impl/0031-*.md` | Modify | Cancelled, pointing here |

<!--docz:file-changes:end-->

<!--docz:testing:start-->
## Testing Plan

- [x] Goldens for every corpus document in `pkg/layout`, validated
  against the closed schema.
- [x] `FuzzBuild` for panics and line-range rules.
- [x] `pkg/export/html`'s goldens and page hashes unchanged after the
  refactor.
- [x] Handler tests and the OpenAPI contract test for the endpoint.
- [x] The CLI's contract fixtures and the review page's captured
  session, with and without `layout`.
- [x] Unit tests per React component, and the parity test between the
  view and the Go writer over the whole corpus.
- [x] The XSS suite through `DocumentView`, and a test that no other
  file sets HTML.
- [x] axe in jsdom and full-rule axe in the browser, both shell modes.
- [x] The rewritten reader e2e spec.
- [ ] The homelab walk of Phase 8.
  deferred - human required: with Phase 8's walk.

<!--docz:testing:end-->

<!--docz:dependencies:start-->
## Dependencies

- DESIGN-0032, with all thirteen questions resolved, and the approved
  mockup under `ui/design/0032/`.
- The design system package. Every part the mockup uses exists in the
  pinned 0.6.0; whether to move to 0.7.0 first is question 7.
- Nothing here waits on IMPL-0037, and IMPL-0037 waits on Phases 1 to 6.
- docz-api can ship before docz-site, and the other way round, because
  of the fallback.

<!--docz:dependencies:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. What is one section of the model?

Today's exporter cuts a document into spans (a region, or an H2 outside
every region) and groups spans into tabs by a label table. A phase is a
region of its own, so "Implementation Phases" is one H2 followed by ten
regions. The design's `sections[]` does not say which of these a section
is.

- **a. A section is an H2 and everything under it. It lists its
  `regions[]` (kind and lines), and takes its component from them when
  they share one.** *(recommendation)* It is what the rail and the
  mockup show. The Go writer rebuilds today's tabs from `regions[]`, so
  Phase 3 stays byte-neutral. An H2 holding regions of two components is
  cut into two sections at the boundary. It adds `regions[]` to
  DESIGN-0032 §2's table.
- b. A section is one span, as in the exporter today, with a `group`
  name. Each surface merges consecutive spans of one group itself, so
  the grouping rule is written twice.
- c. A section is one tab of today's table, so "Overview" still gathers
  the summary, goals, and scope. The rail would list tab names that are
  not headings in the document.
- d. Other.

> **Resolved 2026-12-29: (a).** A section is an H2 and what is under it, with
> its `regions[]`. DESIGN-0032 §2 gains the field in Phase 1.

### 2. What are the React components built from?

DESIGN-0032 §5 says the Go writer and the React components emit the same
class names and share `pkg/theme/components.css`. The mockup you
approved does not do that: it draws a phase with the design system's
`Card`, `ProgressBar`, `Checkbox`, and `Disclosure`.

- **a. The design system's parts, as in the mockup. Go's stylesheet is
  written to match them in IMPL-0037, and a browser test holds the two
  together.** *(recommendation)* The reader gets the package's focus,
  keyboard, and contrast work, and looks like the rest of the site.
  "One stylesheet" in §5 becomes "one set of tokens and a comparison".
- b. Plain markup with `pkg/theme`'s class names, as the design says.
  One rule styles all three surfaces, but the reader's cards and
  disclosures are docz's own and not the package's.
- c. The package's parts for the frame (rail, disclosures, badges) and
  `pkg/theme`'s classes for what is inside a section.
- d. Other.

> **Resolved 2026-12-29: (a).** The design system's parts, as in the mockup.
> DESIGN-0032 §5's "one stylesheet" is amended in Phase 1 to one set of tokens
> and a comparison test (IMPL-0037 Phase 4).

### 3. What look does the reader show when this plan ships?

The design's rollout says step 3 can ship "with the components still in
today's look", the deployment's document theme (`paper` by default).
With 2a that does not work: the package's parts read the shell's tokens,
so they would sit in shell colours on a `paper` surface.

- **a. Pull the `docz` theme's tokens forward into this plan. The
  generator that writes `charcoal` writes both modes of `docz`, and the
  site draws every document surface in it. `DOCZ_THEME` is still read
  and no longer changes anything, with one line in the server's log. The
  export keeps `paper` as its default until IMPL-0037.**
  *(recommendation)* The reader matches the mockup on the day it ships,
  and markdown pages match documents.
- b. Keep today's look in this plan, which needs 2b, and restyle in
  IMPL-0037.
- c. Build this plan through Phase 7 and release it only together with
  IMPL-0037's look.
- d. Other.

> **Resolved 2026-12-29: (a).** The `docz` theme's tokens are generated in
> Phase 5 of this plan and the site draws every document surface in it. The
> export's default stays `paper` until IMPL-0037.

### 4. Counts in the rail

The design draws "Phases 3/10" in the rail. The package's `Outline`
takes an id, a text, and a depth, and has no place for a count. The
mockup left the counts out.

- **a. Leave them out of the rail here, show them in the section (the
  mockup's "3 of 6 phases complete"), and open an issue on the design
  system for a trailing slot on an outline item.** *(recommendation)*
- b. Put the count in the item's text ("Implementation Phases · 3/10").
  No change to the package; the count is read as part of the link.
- c. Write docz's own rail in place of the package's `Outline`.
- d. Other.

> **Resolved 2026-12-29: (a).** No counts in the rail here; an issue on the
> design system asks for a trailing slot.

### 5. Is `layout` always in `docz inspect`'s output?

- **a. Always, as an optional field.** *(recommendation)* The review
  page already runs `inspect` for every document, so it needs no second
  call, and the cost is a parse docz has mostly done.
- b. Only with `--layout`. Smaller default output; the review server and
  every other caller must know to ask.
- c. A separate `docz layout <id>` command with its own schema.
- d. Other.

> **Resolved 2026-12-29: (a).** `layout` is always in the output, as an
> optional field.

### 6. Pull requests and the release

- **a. Three pull requests and one release: Phases 1 to 3 (Go only,
  `dont-release`), Phase 4 (`dont-release`), Phases 5 to 8 (`minor`).**
  *(recommendation)* Each is reviewable alone, and nothing a user sees
  changes until the last.
- b. One pull request with a commit or more per phase, `minor`, as
  IMPL-0035's later phases were.
- c. As a, with a beta cut from the third before the `minor`.
- d. Other.

> **Resolved 2026-12-29: (a).** Three pull requests and one `minor`.

### 7. The design system's version

The mockup's snapshots were made on 0.7.0 and look the same as on the
pinned 0.6.0. A bump is the lockfile, `just gen-charcoal`, and
`go test ./... -update` in one pull request.

- **a. Bump to the newest version in a small pull request of its own
  before Phase 5, labelled `patch`.** *(recommendation)* The reader work
  then starts on the version it will ship with, and a change in the
  bump is not mixed into this plan's diffs.
- b. Stay on 0.6.0 for this plan and bump in IMPL-0037, where the theme
  generator changes anyway.
- c. Bump inside Phase 5's pull request.
- d. Other.

> **Resolved 2026-12-29: (a).** A pull request of its own, labelled `patch`,
> before Phase 5.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [DESIGN-0032](../design/0032-one-document-layout-for-the-reader-the-export-and-the-review.md),
  the design this implements
- [IMPL-0037](0037-the-docz-look-the-exported-pages-new-frame-and-the-review-page.md),
  the second half
- The approved mockup:
  [the reader](../../ui/design/0032/snapshots/reader.html), and its
  stand-in for the model,
  [`model.ts`](../../ui/design/0032/model.ts)
- [`pkg/export/html`](../../pkg/export/html/), whose `outline.go`,
  `layout.go`, `facts.go`, and `questions.go` are the rules that move
- [`internal/httpapi/fragment.go`](../../internal/httpapi/fragment.go),
  the endpoint the new one sits beside
- [`cmd/inspect.go`](../../cmd/inspect.go) and
  [`inspect.schema.json`](../../api/cli/inspect.schema.json)
- [`ui/src/routes/doc.tsx`](../../ui/src/routes/doc.tsx) and
  [`doc-pane.tsx`](../../ui/src/components/doc-pane.tsx)
- [IMPL-0031](0031-the-review-page-laid-out-like-docz-htmls-exported-page.md),
  withdrawn in Phase 7, and
  [issue #212](https://github.com/donaldgifford/docz/issues/212)
- [IMPL-0033](0033-docz-site-and-docz-reviews-page-onto-the-design-system-package.md),
  how the site uses the package's parts

<!--docz:references:end-->
