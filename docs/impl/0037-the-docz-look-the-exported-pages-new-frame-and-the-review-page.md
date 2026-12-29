---
id: IMPL-0037
title: "The docz look, the exported page's new frame, and the review page on the document view"
status: Draft
author: Donald Gifford
created: 2026-12-28
---

<!-- markdownlint-disable-file MD024 MD025 MD041 -->

# IMPL-0037: The docz look, the exported page's new frame, and the review page on the document view

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Objective](#objective)
- [Scope](#scope)
  - [In Scope](#in-scope)
  - [Out of Scope](#out-of-scope)
- [Implementation Phases](#implementation-phases)
  - [Phase 1: The docz theme](#phase-1-the-docz-theme)
    - [Tasks](#tasks)
    - [Success Criteria](#success-criteria)
  - [Phase 2: The styles](#phase-2-the-styles)
    - [Tasks](#tasks-1)
    - [Success Criteria](#success-criteria-1)
  - [Phase 3: The export's new frame](#phase-3-the-exports-new-frame)
    - [Tasks](#tasks-2)
    - [Success Criteria](#success-criteria-2)
  - [Phase 4: The reader and the export held together](#phase-4-the-reader-and-the-export-held-together)
    - [Tasks](#tasks-3)
    - [Success Criteria](#success-criteria-3)
  - [Phase 5: The review page](#phase-5-the-review-page)
    - [Tasks](#tasks-4)
    - [Success Criteria](#success-criteria-4)
  - [Phase 6: Deprecations, plugins, and the other designs](#phase-6-deprecations-plugins-and-the-other-designs)
    - [Tasks](#tasks-5)
    - [Success Criteria](#success-criteria-5)
  - [Phase 7: Beta, the walk, and the release](#phase-7-beta-the-walk-and-the-release)
    - [Tasks](#tasks-6)
    - [Success Criteria](#success-criteria-6)
- [File Changes](#file-changes)
- [Testing Plan](#testing-plan)
- [Dependencies](#dependencies)
- [Open Questions](#open-questions)
  - [1. How are the export's styles held to the reader's?](#1-how-are-the-exports-styles-held-to-the-readers)
  - [2. The review suite's themes](#2-the-review-suites-themes)
  - [3. A beta before the release?](#3-a-beta-before-the-release)
  - [4. PR #258, the pull request artifact page](#4-pr-258-the-pull-request-artifact-page)
  - [5. DOCZ_THEME and the chart's site.config.theme](#5-docz_theme-and-the-charts-siteconfigtheme)
  - [6. When does this plan start?](#6-when-does-this-plan-start)
  - [7. Pull requests](#7-pull-requests)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:objective:start-->
## Objective

Give the exported page the site's look and the one-page layout, and put
the review page on the same document view the reader uses. This is steps
4 to 6 of DESIGN-0032's rollout. When it is done `docz export html`
writes a page with an outline rail and no tabs in the design system's
colours, the review page shows a document as the reader does, and the
old themes, the fragment endpoint, and the plugins' references are
brought into line.

**Implements:**
[DESIGN-0032](../design/0032-one-document-layout-for-the-reader-the-export-and-the-review.md),
§5 to §7 and §9, rollout steps 4 to 6.
[IMPL-0036](0036-the-layout-model-and-the-readers-document-view.md)
implements the rest and comes first.

<!--docz:objective:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- The `docz` theme in `pkg/theme`, generated from the design system's
  tokens in light and dark, as the default; the old theme names kept as
  other names for it.
- The reading column's prose rules generated into `pkg/theme`, and the
  component styles rewritten for the new look.
- The exported page's new frame: a top bar, sections in document order,
  the rail, no tabs; the same for the run's `index.html` and for
  `--fragment`.
- `pkg/theme/runtime.js` without its tab code.
- The review page on `DocumentView`, in three columns with the outline
  on the left.
- `getDocHtml` marked deprecated; the docz-html and docz-review plugins;
  the amendments to DESIGN-0025, DESIGN-0026, and DESIGN-0028.
- A beta and a release, since every exported page's hash changes.

<!--docz:in-scope:end-->

<!--docz:out-of-scope:start-->
### Out of Scope

- Code highlighting in the export (DESIGN-0032 question 8).
- Embedding fonts in a page (question 4).
- Removing `getDocHtml`, `--fragment`, or a theme name. They go at the
  next major of each contract.
- The Confluence export.
- A page for GitHub's pull request artifacts (PR #258); see question 4.
- `docz view` and DESIGN-0027.

<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

## Implementation Phases

Each phase builds on the previous one. A phase is complete when all its
tasks are checked off and its success criteria are met.

| Phase | Delivers | Changes a page's hash |
| --- | --- | --- |
| 1 | The `docz` theme and the old names | yes |
| 2 | Prose and component styles in `pkg/theme` | yes |
| 3 | The export's new frame | yes |
| 4 | The reader and the export held together | no |
| 5 | The review page on the document view | no |
| 6 | Deprecations, plugins, and the other designs | no |
| 7 | Beta, the walk, and the release | no |

Rules for every phase:

- `just ci` passes, and `CHANGELOG.md` is regenerated in the last commit
  of a pull request.
- Goldens are regenerated with `go test ./... -update` and never edited
  by hand. Phases 1 to 3 regenerate them once each at most, and the
  pull request says which commit did.
- A pull request that cuts a release bumps `charts/docz/Chart.yaml` in
  the same pull request.
- What is learned goes in the `CLAUDE.md` of the area it is about.

IMPL-0036's question 3 was answered (a), so the `docz` theme's tokens
already exist when this plan starts, and Phase 1 is the default, the
names, and the config only. Its first three tasks are checked against
what IMPL-0036 left.

**Before work starts:** every answer under Open Questions is
provisional. They are read again when IMPL-0036 is complete, and this
plan's phases are revised for what that work taught.

**Revised 2026-12-29**, when IMPL-0036's Phases 1 to 7 were built (its
release and homelab walk were still to come). What that work taught, and
what changed here:

- **The theme half of Phase 1 exists.** `just gen-charcoal` already
  writes `pkg/theme/tokens/docz.css` in light and dark from one table,
  the drift check and `contrast.test.ts` cover it, and the site draws
  every document in it. Those tasks are checked. The generated theme
  names no fonts, so the fonts task is still open.
- **The site ignores `DOCZ_THEME` already.** It is read, checked, and
  logged once as unused. Phase 1 has the chart's value left.
- **The reader marks what it draws with data attributes**
  (`data-phase`, `data-task` with `data-state`, `data-question`,
  `data-card` with `data-variant`, `data-decision`, `data-finding`,
  `data-verdict`, `data-step`, `data-check`, `data-scenario`,
  `data-last-verified`). Phase 3 now has the Go writer emit the same
  ones, so Phase 4's comparison and the parity test read both pages with
  one set of selectors.
- **The parity test exists** (`ui/src/layout/parity.test.tsx`) and found
  three exporter bugs before any style was compared. It reads the old
  page's classes and leaves out what that page has no mark for (a risks
  table, a checklist's boxes). Phase 4 rewrites its Go half and closes
  both gaps.
- **`pkg/theme`'s page rules are unlayered and outrank every utility**
  inside a `.docz-page`. The reader's component rules are therefore an
  unlayered block at the end of `tokens.css` under
  `.docz-page .doc-parts`. Phase 2's generator has two marked blocks to
  read, the prose and that one.
- **The site no longer loads `runtime.js` or asks for a fragment**, and
  the fragment fixtures are deleted. Phase 3's fixture task is gone, and
  `docz.mount` is held only by `ui/src/theme/runtime.test.ts`.
- **A closed disclosure's content is not in the DOM, and the task
  filter removes rows.** An annotation or a finding inside a resolved
  question, a scenario, or a filtered-out task has nothing to paint on.
  Phase 5 has a task for it.
- **The review render and the reader's differ in two options**
  (`review` against `lines` with `headingIds`). Phase 5 names the change.
- **IMPL-0031 is Cancelled and issue #212 points here**, so Phase 6 only
  closes the issue.
- **The design system is still pinned at 0.6.0.** The bump to 0.7.0 was
  left as its own pull request and is a dependency here.

The seven answers were read again and each has a dated note. None is
changed; question 6's condition is not met until IMPL-0036 is released.

---

<!--docz:phase:start-->
### Phase 1: The docz theme

One look, named `docz`, generated and not written.

<!--docz:tasks:start-->
#### Tasks

- [x] Extend the generator behind `just gen-charcoal` to write
  `pkg/theme/tokens/docz.css` with a light and a dark set, from the
  package's `tokens.json` and both blocks of
  `ui/src/theme/docz-tokens.css`. Done in IMPL-0036 Phase 5.
- [ ] Rename the recipe and its drift check (`gen-charcoal`,
  `gen-charcoal-check`) to say what they now write, in the justfiles,
  CI, and every `CLAUDE.md` that names them.
- [x] `src/theme/charcoal.ts`'s table gains the light column
  (`doczThemeTokens`). Done in IMPL-0036 Phase 5.
- [ ] The theme names the site's three faces with system fallbacks and
  embeds nothing. `docz.css` names no fonts today, and the reader's
  parts re-point `--font-sans` and `--font-mono` inside a `.docz-page`
  to undo the theme's; settle one place for both.
- [ ] `pkg/theme`: `docz` is the default. `charcoal`, `paper`, and
  `classic` resolve to it. Delete the three token files once nothing
  reads them.
- [ ] `docz export html --theme paper` (or `classic`, or an `html.theme`
  naming one) writes the `docz` look and one note on stderr per run.
  `charcoal` writes no note.
- [ ] `docz inspect`'s `theme` reports the name the config holds;
  consumers treat every known name as `docz`.
- [ ] The site: `gen-themes` output and the chart's
  `site.config.theme`, by question 5's answer. `defaultTheme()` is
  `docz` and `DOCZ_THEME` is read, checked, and logged as unused since
  IMPL-0036 Phase 5; `test/archive` pins the chart's enum to
  `theme.Names()`, so the two move together.
- [ ] `theme_test.go`'s rules hold for `docz` in both modes: every token
  present, no literal colour in `components.css`.
- [ ] `contrast.test.ts` loses the themes that are gone. It covers
  `docz` in both modes already.
- [ ] Regenerate the goldens.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The drift check fails when a value in `docz-tokens.css` changes and
  the generator has not been run.
- Every text pair in `docz` meets 4.5:1 in both modes.
- A repository with `html.theme: paper` exports without an error, with
  the note, and looks the same as one with no theme set.
- The 58 token names in `pkg/theme` are unchanged.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 2: The styles

The reading column and every component in the new look, in the one
stylesheet Go embeds.

<!--docz:tasks:start-->
#### Tasks

- [ ] Mark the reading column's prose rules in
  `ui/src/theme/tokens.css` and have the generator write them into
  `pkg/theme`, scoped for the exported page, with the drift check
  covering the result. The unlayered `.docz-page .doc-parts` block at
  the file's end is the second marked block: it is what a card, a list,
  and prose inside a component look like in the reader.
- [ ] Rewrite `components.css` for the look the reader shipped with in
  IMPL-0036: phase cards, progress, task rows, the filter, question
  disclosures, the paired cards, callouts, tables, the verdict, steps,
  and scenarios. The reference for each is its file under
  `ui/src/layout/components/` and the design-system part it places
  (Card, Alert, Badge, Checkbox, Disclosure, ProgressBar,
  SegmentedControl); select by the data attributes Phase 3 emits.
- [ ] Remember the cascade: these rules are unlayered, so on the site
  they outrank every utility inside a `.docz-page`. A rule added here
  for the export can restyle the reader's parts; run the site's e2e
  after the rewrite.
- [ ] New rules for the frame: the top bar, the two-column grid, the
  rail and its current entry, the header, and the footer line.
- [ ] Print rules: no top bar, no rail, every disclosure open.
- [ ] The width and breakpoints are the site's: the reading measure, the
  rail from 1181px, the rail as a disclosure below it.
- [ ] `theme_test.go`: a rule for every class the Go writer emits, and
  no rule for a class nothing emits.
- [ ] Keep `base.css` and `components.css` free of anything the content
  security policy would refuse (no `url()`, no `@import`).

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The prose drift check fails when a prose rule changes in `tokens.css`
  and the generator has not been run.
- `just build` needs neither Bun nor the registry token.
- A page written with the new stylesheet and the old tab markup still
  reads, so Phase 3 can land separately.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 3: The export's new frame

The page itself: one scrolling document with a rail.

<!--docz:tasks:start-->
#### Tasks

- [ ] `page.go` and its template: the top bar (type colour, site name
  and type label, id, status, mode toggle), the header from the model,
  the sections in order each under its title with its id, the rail, and
  the footer (source path, sha256, docz version).
- [ ] The rail is plain links to section and heading ids, with a count
  where the model has one, so it works with no script.
- [ ] Remove the tab bar, the panels, and `panels.go`'s tab grouping;
  the tab label table goes with them, and with it
  `ui/src/layout/old-tabs.ts`'s test against the Go source (the site
  keeps its own copy for old `?tab=` links) and the
  `pkg/export/html/layout.go` entry in CI's `ui` path filter.
- [ ] Each component's element carries the data attribute the reader's
  carries, with the same values (a phase's token, a task's id and
  state, a question's resolved mark, a card's variant, a step's id, a
  verdict's kind), and a risks table and a checklist's boxes get marks
  too. The list is in `ui/CLAUDE.md`'s document view section.
- [ ] `runtime.js`: remove the tab code; mark the rail's current entry
  on scroll; keep the task filter, copy buttons, the mode toggle, and
  the widgets. `docz.showTab(name)` stays and scrolls to that section.
  `docz.mount` keeps its signature.
- [ ] `--fragment` writes the same sections with no top bar, script, or
  stylesheet.
- [ ] `index.go`: the multi-document run's `index.html` in the same
  frame.
- [ ] The content security policy is unchanged; assert it in a test.
- [ ] Regenerate every golden and page hash once. The fragment
  endpoint's fixtures for the site are gone (IMPL-0036 Phase 7); its own
  handler tests remain.
- [ ] `ui/src/theme/runtime.test.ts` mounts the runtime on the fragment
  golden and is the only test of `docz.mount` left; rewrite it for the
  runtime without tabs.
- [ ] `FuzzRender` and the safety tests run against the new page.
- [ ] `e2e/export-html.spec.ts`: from `file://` with no network
  request, the rail lists the sections, marks the current one, and
  reaches a heading; the filter, a question, a widget, and a diagram
  work; full-rule axe passes in both modes.
- [ ] The same spec once more with JavaScript off: every section and
  every question is readable and the rail's links work.
- [ ] `api/cli/export-html.schema.json` only if a field changes; it
  should not.
- [ ] `pkg/export/CLAUDE.md` and `pkg/CLAUDE.md`.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `docz export html` over this repository's `docs/` writes every page
  with no error and no network reference.
- A page printed to PDF from Chrome shows every section and no rail.
- The exported page of the demo IMPL matches the approved mockup's
  exported page for layout.
- `just parity` passes: the v1.2.2 goldens do not cover this command and
  must not have moved.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 4: The reader and the export held together

Two writers of markup now aim at one look. This phase is the test that
keeps them there, by question 1's answer.

<!--docz:tasks:start-->
#### Tasks

- [ ] A fixture run that exports the demo documents with the built
  docz, beside the site's MSW build of the same documents.
- [ ] A Playwright spec that opens each document on both surfaces, in
  both modes, and compares each component by the method question 1
  chooses.
- [ ] The parity test from IMPL-0036 Phase 6
  (`ui/src/layout/parity.test.tsx`) is re-pointed at the new golden
  pages: its `ofPage` reads the old page's classes and is rewritten to
  read the data attributes, after which both reducers are one function.
  Remove its two documented exclusions (a risks table, a checklist's
  boxes) now that the Go page marks them.
- [ ] The comparison selects a component by its data attribute on both
  surfaces, never by a class of either.
- [ ] Fix what the comparison finds, in `components.css` unless the
  reader is the one that is wrong.
- [ ] Add the spec to `just ui e2e`. CI's `ui` filter already has
  `pkg/theme/**` and `pkg/export/html/testdata/**`; add
  `pkg/export/html/**` for the writer itself.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The comparison passes for every demo document in both modes.
- It fails when one colour, one radius, or one font size is changed on
  either side, checked once by hand for each.
- A change under `pkg/theme` runs the spec in CI.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 5: The review page

The review page draws its documents with `DocumentView`, and gains the
outline.

<!--docz:tasks:start-->
#### Tasks

- [ ] The review server passes `docz inspect`'s `layout` through in the
  session; `fake-server.ts` and the captured session do the same.
- [ ] The document column renders with `DocumentView` over the
  line-stamped render it already makes. Regions keep their
  `data-region` wrappers inside a section. `DocumentView` takes
  `RenderedBlock`s (with `children()` and `inner()`) from a render with
  `lines: true` and the model's `headingIds`; the review render is
  `review: true` with `regions`. Make the review mode return the same
  blocks, and decide where a region's wrapper goes when a drawer places
  a block's children one by one (a task's `li`, a question's option).
- [ ] The components place the pipeline's nodes and never copy text
  (`keeps-nodes.test.tsx`), so an anchor's quote still resolves. Hold
  that for the review render too: the same test over `review: true`.
- [ ] A resolved question and a scenario are closed, and closed content
  is not in the DOM; the task filter removes rows. Open the disclosure
  and clear the filter when an annotation, a finding, or a jump targets
  something inside, and on the review page start with every disclosure
  open if that is simpler.
- [ ] A task's box is the design system's read-only `Checkbox`, not the
  markdown's `input`. Check that selecting a task's text and the
  highlight's painting are unchanged by it.
- [ ] Without `layout` (an older docz), the page draws its flat render
  as today, and says nothing.
- [ ] The frame: the outline in a left column, the document, and the
  review panel on the right at its present width. The outline is the
  first to collapse to a disclosure on a narrow screen.
- [ ] An open question is drawn once: its answering card in the panel,
  and in the document its text with a link to the card.
- [ ] Anchors: an annotation made inside a phase card, a question, and a
  paired card resolves after a reload and after a round's edit.
- [ ] The changed-region badge and the highlight still paint inside
  every component.
- [ ] The document column's theme is `docz`; remove the session's theme
  plumbing if question 2's answer leaves nothing to choose.
- [ ] `e2e/review.spec.ts` by question 2's answer, with an annotation
  inside a phase card and full-rule axe.
- [ ] `feedback.ts`'s goldens do not change; run them without `-u`.
- [ ] `just ui build-review` and its smoke test; the plugin's hook tests
  from the repository root.
- [ ] `ui/CLAUDE.md`'s docz-review section.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just ui test-review`, `just ui e2e-review`, and the plugin's hook
  tests pass.
- A review of this repository's IMPL-0036 shows its phases as cards and
  its questions once, and a comment on a task reaches the round's
  message with the right line.
- With a docz that reports no `layout`, the same review works in the
  flat render.
- The feedback goldens are byte-identical.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 6: Deprecations, plugins, and the other designs

<!--docz:tasks:start-->
#### Tasks

- [ ] `api/openapi.yaml`: `getDocHtml` marked `deprecated: true`, with
  the spec's version bumped and the client regenerated.
- [ ] `docz export html --help` and the README: `--fragment` and the old
  theme names described as kept for compatibility.
- [ ] `plugins/docz-html`: rewrite `references/layout.md` and
  `components.md` for sections and the rail, and bump the plugin.
- [ ] `plugins/docz-review`: the docz version that reports `layout`, the
  fallback without it, and a bump.
- [ ] Resync both plugins to the claude-skills marketplace.
- [ ] Amend DESIGN-0025 (§3, §4, §5), DESIGN-0026 (question 1, §4 to
  §7), and DESIGN-0028 (the non-goal) in place, each with a dated note
  pointing at DESIGN-0032.
- [ ] Comment on PR #258 and act on question 4's answer.
- [ ] Close issue #212 against Phase 5. It was pointed at this plan,
  and IMPL-0031 withdrawn, in IMPL-0036 Phase 7.
- [ ] `docs/development/` and the site's guide pages that show an
  exported page or name a theme.
- [ ] Remove `ui/design/0032/`'s dev entry if it no longer builds, and
  keep its snapshots as the record.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just validate`, `just lint-generated`, and `api::lint-openapi` pass.
- `grep -ri "tab" plugins/docz-html/skills` finds no instruction to lay
  a page out in tabs.
- Each amended design links DESIGN-0032 from the section it amends.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 7: Beta, the walk, and the release

<!--docz:tasks:start-->
#### Tasks

- [ ] Cut a beta by question 3's answer, with the chart bumped to it.
- [ ] Homelab: deploy the beta; export three repositories' docs and open
  the pages from disk on a machine without the site's fonts.
- [ ] Run one real review with the beta's docz-review, with a round of
  feedback.
- [ ] Compare the reader, the exported page, and the review page of one
  document side by side against the three mockup snapshots.
- [ ] Write the release note: every exported page's hash changes, the
  page has no tabs, the theme names all select one look.
- [ ] Release, bump the chart, regenerate the changelog last.
- [ ] Set this plan to Completed and DESIGN-0032 to Implemented. Set
  IMPL-0036 to Completed if it is not.
- [ ] File issues for what the walk found and did not block.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The release and its chart are published, and the homelab runs them.
- The three surfaces show the same document with the same sections,
  components, and colours, in both modes.
- An exported page opened from disk makes no network request.
- DESIGN-0032 is Implemented, with no question or status left open on
  IMPL-0031, issue #212, or the two plans.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:file-changes:start-->
## File Changes

| File | Action | Description |
| ---- | ------ | ----------- |
| `pkg/theme/tokens/docz.css` | Create | The generated theme, light and dark |
| `pkg/theme/tokens/paper.css`, `classic.css`, `charcoal.css` | Delete | The names stay; the files go |
| `pkg/theme/theme.go` | Modify | The default and the other names |
| `pkg/theme/components.css`, `base.css` | Modify | The new look, the frame, the rail, print |
| `pkg/theme/runtime.js` | Modify | No tabs; the rail's current entry |
| `ui/scripts/gen-charcoal.ts`, `ui/src/theme/charcoal.ts` | Modify | Both modes, and the prose rules |
| `pkg/export/html/page.go`, `panels.go`, `index.go`, `components.go` | Modify | The new frame |
| `pkg/export/html/testdata/` | Modify | Every golden, regenerated |
| `ui/src/review/` | Modify | `DocumentView`, the outline column |
| `ui/review/` | Modify | `layout` in the session |
| `ui/e2e/export-html.spec.ts`, `review.spec.ts` | Modify | The rail, no script, the comparison |
| `api/openapi.yaml` | Modify | `getDocHtml` deprecated |
| `plugins/docz-html/`, `plugins/docz-review/` | Modify | References and versions |
| `charts/docz/` | Modify | `site.config.theme`, the versions |
| `docs/design/0025-*.md`, `0026-*.md`, `0028-*.md` | Modify | The amendments |

<!--docz:file-changes:end-->

<!--docz:testing:start-->
## Testing Plan

- [ ] `theme_test.go` and `contrast.test.ts` for `docz` in both modes.
- [ ] Drift checks for the generated theme and the generated prose
  rules.
- [ ] Every export golden regenerated, with `FuzzRender` and the safety
  tests on the new page.
- [ ] `export-html.spec.ts` from `file://`, with and without
  JavaScript, with full-rule axe.
- [ ] The reader-against-export comparison in both modes.
- [ ] The review suites: unit, e2e, the binary's smoke test, and the
  plugin's hook tests, with and without `layout`.
- [ ] The feedback goldens unchanged.
- [ ] The beta's walk on the homelab.

<!--docz:testing:end-->

<!--docz:dependencies:start-->
## Dependencies

- IMPL-0036 Phases 1 to 6: the model, its outlets, and `DocumentView`
  with its components. When this plan starts is question 6.
- IMPL-0036's questions 2 and 3 decide how much of Phases 1 and 2 here
  is new work.
- The design system package at the version IMPL-0036 settles on. That
  is still 0.6.0: the bump to 0.7.0 (IMPL-0036 Phase 5's first task) was
  left for a pull request of its own and comes before Phase 2 here,
  since it moves `charcoal.css`, `docz.css`, and every page hash.
- The claude-skills marketplace, for the plugins' resync.

<!--docz:dependencies:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. How are the export's styles held to the reader's?

Go writes CSS by hand against the tokens, and the reader draws with the
design system's parts (if IMPL-0036 question 2 is answered a). Nothing
makes the two agree unless a test does.

- **a. A browser test that reads computed styles: for each component on
  both surfaces, a fixed list of properties (colours, border, radius,
  font family, size, and weight, padding) must be equal.**
  *(recommendation)* It names the property that drifted, and it does not
  fail on a one-pixel difference in text layout.
- b. Screenshot comparison with a tolerance. Catches everything visible,
  and fails on font rendering between machines.
- c. No test: compare by eye at each release against the mockup.
- d. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands.** The reader's parts take their
> look from utilities and one unlayered block, so computed styles are
> the only place both surfaces can be read alike. Select by the shared
> data attributes (Phase 3), not by either side's classes.

### 2. The review suite's themes

`e2e/review.spec.ts` runs every spec under every theme in both shell
modes. After Phase 1 every name is one look.

- **a. Run both modes under `docz`, plus one case showing a repository
  with `html.theme: paper` gets the same look. Remove the theme from the
  session and the fake server's `?theme=`.** *(recommendation)* The
  suite gets about three times faster and tests what can differ.
- b. Keep the matrix over the names, as proof that each still works.
- c. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands.** The site already runs under
> `docz` alone and nothing was lost by it.

### 3. A beta before the release?

- **a. Yes, one beta from Phase 3 or later, walked on the homelab, then
  the `minor`.** *(recommendation)* Every exported page changes, and the
  review page is used for real work.
- b. No beta: release when Phase 6 is done.
- c. Two betas: one for the export, one for the review page.
- d. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands.**

### 4. PR #258, the pull request artifact page

Its mockup keeps tabs alive with radio inputs because an artifact's
frame may not run script. The new page needs no script to read.

- **a. Close #258 with a pointer here, and open an issue to build the
  artifact page from Phase 3's output with its script left out.**
  *(recommendation)* The draft's approach is overtaken; the need is not.
- b. Keep #258 open and rebase it onto Phase 3 when that lands.
- c. Add the artifact page to this plan as a phase.
- d. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands.** Nothing in IMPL-0036 touched
> PR #258.

### 5. `DOCZ_THEME` and the chart's `site.config.theme`

Both select a document theme for the site today. With one look they
select nothing.

- **a. Keep both accepted with any known name, document them as having
  no effect, and remove them at the chart's next major.**
  *(recommendation)* No deployment breaks on upgrade.
- b. Remove both now, and fail `/readyz` on a set `DOCZ_THEME`. A
  breaking change to the chart's values.
- c. Keep them, and have an unknown name still fail `/readyz` as today.
- d. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands.** The site half is done: the
> variable is read, checked at startup, and logged once as unused.

### 6. When does this plan start?

- **a. After IMPL-0036 is released and walked on the homelab.**
  *(recommendation)* The components are settled by use before Go's
  stylesheet is written to match them.
- b. Phases 1 to 3 here in parallel with IMPL-0036's Phases 5 to 7,
  since they touch Go and the reader touches React.
- c. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands, and its condition is not met.**
> IMPL-0036 is built through Phase 7 and is not released or walked.
> Nothing in the build argues for starting earlier: three of the bugs
> the parity test found were in the exporter, and Phase 2 here copies a
> look that the walk may still change.

### 7. Pull requests

- **a. Three: Phases 1 to 4 (the export, cut as the beta), Phase 5 (the
  review page), Phases 6 and 7 (docs and the release).**
  *(recommendation)* The golden churn is in one pull request and the
  review page's change can be read without it.
- b. One pull request per phase.
- c. One pull request for the plan.
- d. Other.

> **Resolved 2026-12-29: (a).** Provisional: every answer in this plan is
> looked at again when IMPL-0036 is complete, before work starts.
>
> **Read again 2026-12-29: (a) stands.** The first pull request also
> carries the data attributes and the parity test's rewrite, which
> belong with the golden churn.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [DESIGN-0032](../design/0032-one-document-layout-for-the-reader-the-export-and-the-review.md),
  the design this implements
- [IMPL-0036](0036-the-layout-model-and-the-readers-document-view.md),
  the first half
- The approved mockup:
  [the exported page](../../ui/design/0032/snapshots/export.html) and
  [the review page](../../ui/design/0032/snapshots/review.html)
- [`pkg/theme`](../../pkg/theme/) and
  [`ui/src/theme/charcoal.ts`](../../ui/src/theme/charcoal.ts), the
  table the generated theme comes from
- [`pkg/export/html`](../../pkg/export/html/)
- [DESIGN-0025](../design/0025-docz-html-standalone-html-pages-from-docz-documents-and-one.md),
  [DESIGN-0026](../design/0026-docz-sites-shell-in-repo-guardians-look-and-the-readers.md),
  and
  [DESIGN-0028](../design/0028-docz-site-and-docz-reviews-page-on-the-shared-design-system.md),
  amended in Phase 6
- [IMPL-0030](0030-one-theme-system-across-docz-html-docz-review-and-docz-site.md),
  the theme system this narrows to one look
- [PR #258](https://github.com/donaldgifford/docz/pull/258) and
  [issue #212](https://github.com/donaldgifford/docz/issues/212)

<!--docz:references:end-->
