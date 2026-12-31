---
id: IMPL-0016
title: "v1.2.0 — api config block and docparse.Title"
status: Completed
author: Donald Gifford
created: 2026-08-11
---

<!-- markdownlint-disable-file MD025 MD041 -->

# IMPL-0016: v1.2.0 — api config block and docparse.Title

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Objective](#objective)
- [Scope](#scope)
  - [In Scope](#in-scope)
  - [Out of Scope](#out-of-scope)
- [Implementation Phases](#implementation-phases)
  - [Phase 1: shared path validator + api: config block](#phase-1-shared-path-validator--api-config-block)
    - [Tasks](#tasks)
    - [Success Criteria](#success-criteria)
    - [Phase 1 record](#phase-1-record)
  - [Phase 2: docparse.Title](#phase-2-docparsetitle)
    - [Tasks](#tasks-1)
    - [Success Criteria](#success-criteria-1)
    - [Phase 2 record](#phase-2-record)
  - [Phase 3: consumer proof + living docs](#phase-3-consumer-proof--living-docs)
    - [Tasks](#tasks-2)
    - [Success Criteria](#success-criteria-2)
    - [Phase 3 record](#phase-3-record)
  - [Phase 4: the v1.2.0 release](#phase-4-the-v120-release)
    - [Tasks](#tasks-3)
    - [Success Criteria](#success-criteria-3)
    - [Phase 4 status](#phase-4-status)
- [File Changes](#file-changes)
- [Testing Plan](#testing-plan)
- [Dependencies](#dependencies)
- [Open Questions](#open-questions)
  - [1. What rules apply to api.exclude entries?](#1-what-rules-apply-to-apiexclude-entries)
  - [2. What should the shared path validator's signature be?](#2-what-should-the-shared-path-validators-signature-be)
  - [3. Should internal/wiki.firstH1 collapse onto docparse.Title?](#3-should-internalwikifirsth1-collapse-onto-docparsetitle)
  - [4. How should Title treat a setext H1?](#4-how-should-title-treat-a-setext-h1)
  - [5. Should Title skip YAML frontmatter?](#5-should-title-skip-yaml-frontmatter)
  - [6. Where does the consumer proof for the new surface live?](#6-where-does-the-consumer-proof-for-the-new-surface-live)
  - [7. PR and release strategy for this branch?](#7-pr-and-release-strategy-for-this-branch)
  - [8. Should Phase 2 extend the existing fixtures or add a new one?](#8-should-phase-2-extend-the-existing-fixtures-or-add-a-new-one)
  - [9. Should docs_dir itself be path-validated? (raised in Phase 1)](#9-should-docs_dir-itself-be-path-validated-raised-in-phase-1)
- [Decisions](#decisions)
  - [Note: Decisions 1 and 2 interact](#note-decisions-1-and-2-interact)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:objective:start-->
## Objective

Implement DESIGN-0011: the opt-in `api:` block in `.docz.yaml` plus the one
public addition it requires, `docparse.Title`. Ships as an additive
**`v1.2.0`**, dormant by default, and unblocks docz-api's R10 pin.

**Implements:** DESIGN-0011 (grounded by INV-0007)

Two things make this smaller than it looks and one makes it larger:

- The `changelog:` block (DESIGN-0010 / IMPL-0015) is a working precedent for
  every config-side step — struct, defaults, normalize, enabled-only validate,
  `docz_yaml.tmpl` block, consumer proof.
- The path-hardening rules already exist and are already correct; this is an
  extraction, not a rewrite.
- But `docparse.Title` adds a function to a **frozen** package, and
  `internal/wiki` already contains a second, subtly different H1 implementation
  that should collapse into it. That is the phase with real design in it.
<!--docz:objective:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- `APIConfig` struct, `Config.API`, `DefaultConfig()` entry, `normalizeAPI`,
  `validateAPI`, `ErrInvalidAPIPath`
- Extracting the repo-relative path rules into one unexported helper shared by
  `validateChangelog` and `validateAPI` (INV-0007 Decision 2)
- `docparse.Title(content []byte) string`
- Collapsing `internal/wiki.firstH1` onto `docparse.Title` (Decision 3)
- `api:` block in `internal/template/templates/docz_yaml.tmpl`, dormant
- Consumer proof in `test/consumer/`
- README + godoc + `.docz.example.yaml` alignment, and the `v1.2.0` release
<!--docz:in-scope:end-->

<!--docz:out-of-scope:start-->
### Out of Scope

- **Any consumption behavior.** docz does not fetch, walk, glob, or route. The
  consumption rule in DESIGN-0011 is a contract for docz-api, not code here.
- **Any `cmd/` change.** `docz config` picks the block up for free from the
  struct field.
- **Assets/images** (DESIGN-0011 Decision 10).
- **docz-api and docz-site work.** Separate repos, separate plans.
- **A `Links` extractor.** Only relevant to the asset design we deferred.
<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

## Implementation Phases

Four phases, sequential. Phases 1 and 2 are independent of each other and could
be swapped; Phase 3 depends on both.

---

<!--docz:phase:start-->
### Phase 1: shared path validator + `api:` config block

The config side in `pkg/doczcore/config`. Starts with the extraction so
`validateAPI` is written against the shared helper rather than retrofitted onto
it.

<!--docz:tasks:start-->
#### Tasks

- [x] Extract the repo-relative path rules out of `validateChangelog` into an
      unexported `validateRepoRelativePath(field, value string, allowDir bool)
      error` (Decisions 1 + 2). It returns a **bare** error the caller wraps
      with its own sentinel, so `errors.Is(err, ErrInvalidChangelogFile)`
      keeps working for existing consumers. It keeps the existing rule set
      verbatim — empty,
      control characters, backslash, `filepath.IsAbs`/leading `/`/volume name,
      leading `~`, trailing `/`, `..` segment, `.` or empty segment — and
      returns a bare error whose message names `field`. Each caller wraps it
      with its own sentinel.
- [x] Rewire `validateChangelog` onto the helper, wrapping with
      `ErrInvalidChangelogFile`. **Behavior must not change**, with one
      deliberate exception: the current `.`/empty-segment branch stutters —
      `ErrInvalidChangelogFile` already renders "invalid changelog.file" and
      the message repeats it. Fix the wording as part of the move.
- [x] Confirm `hasVolumeName` moves with the helper and keeps its comment about
      not depending on the validating host. That reasoning *is* the function
      and is easy to lose in a move.
- [x] Add `APIConfig{Enabled bool, LandingPage string, Exclude []string,
      AdditionalDocs []string}` with yaml tags only (`enabled`,
      `landing_page`, `exclude`, `additional_docs`), and `Config.API` with yaml
      tag `api`. No `mapstructure` tags — vestigial post-viper, per
      IMPL-0015's `ChangelogConfig` precedent.
- [x] Add the `DefaultConfig()` entry: `{Enabled: false, LandingPage: "",
      Exclude: nil, AdditionalDocs: nil}`. Dormant, and `DefaultConfig()` stays
      the sole source of defaults.
- [x] Add the `api:` block to `internal/template/templates/docz_yaml.tmpl`,
      rendered from `DefaultConfig()` beside the `changelog:` block, with
      comments covering what it does **and** the blast-radius caution
      (enabling publishes every `.md` under `docs_dir`). Empty `exclude` /
      `additional_docs` need `{{- range }}` handling that emits a valid empty
      list. **Do this in Phase 1, not later:**
      `TestDoczYAMLTemplate_RoundTripsToDefaultConfig` renders the template
      with `DefaultConfig()` and parses it back, so a new default field with no
      template line fails immediately — this is part of adding the field, as
      IMPL-0015 Phase 1 discovered.
- [x] Add `normalizeAPI(cfg *Config)` and call it in `Load` immediately after
      `normalizeChangelog` at **both** call sites (`config.go:216` and `:659`).
      It strips repeated leading `./` from `LandingPage` and every `Exclude` /
      `AdditionalDocs` entry, and backfills `LandingPage` to
      `<DocsDir>/index.md` when empty **and** `Enabled` is true. Never
      `filepath.Clean` — `..` must survive for `Validate` to reject; mirror the
      comment `normalizeChangelog` already carries.
- [x] Add `ErrInvalidAPIPath` and `validateAPI()`, called from `Validate()`.
      Returns immediately unless `api.Enabled` — the dormancy guarantee. When
      enabled, run `LandingPage` and every `Exclude` / `AdditionalDocs` entry
      through the shared helper, then apply the block-specific rules: duplicate
      `AdditionalDocs` entry; `AdditionalDocs` entry under `DocsDir`;
      `AdditionalDocs` entry whose first path segment matches an **enabled**
      type's `Dir` or canonical name.
- [x] Pass `allowDir: true` for `Exclude` entries (Decision 1): they are
      `docs_dir`-relative directory prefixes, so `templates` and `templates/`
      must mean the same thing. Every other rule — traversal, absolute, volume
      name, `~`, backslash, control characters, `.`/empty segments — applies
      unchanged. `LandingPage` and `AdditionalDocs` pass `false`.
- [x] Config test table per DESIGN-0011's Testing Strategy: decode (full /
      partial / absent / `enabled` alone); defaults; normalization (`./`
      stripping on all three fields, backfill under a non-default `docs_dir`,
      **no** backfill when disabled, `..` survives); validation enabled (every
      rejection class, each asserted with `errors.Is(err, ErrInvalidAPIPath)`);
      validation disabled (**every** rejection class passes — the same table,
      inverted); first-segment collision allowed for a *disabled* type; merge
      semantics where `exclude`/`additional_docs` replace rather than append.
- [x] Add a `parity_baseline_test.go` case pinning that a config carrying a
      dormant `api:` block now decodes rather than being ignored — the same
      rollout handshake IMPL-0015 added for `changelog:`.
- [x] Godoc on every new exported symbol; `golangci-lint fmt ./...` +
      `make lint` green.
<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `validateChangelog`'s existing test table passes **unchanged** except for the
  one corrected message — the extraction is provably behavior-preserving.
- Full API config table green, including the inverted disabled-block table.
- `TestDoczYAMLTemplate_RoundTripsToDefaultConfig` and
  `TestDoczYAMLTemplate_RetainsCommentHeader` green.
- Unknown-key leniency and case-sensitivity pins still green.
- `docz config` prints the resolved `api:` block with no `cmd/` change.
- `make ci` green.
<!--docz:criteria:end-->

#### Phase 1 record

Security review of `validateAPI` surfaced five rules the plan did not
anticipate, all of them in the "validates clean, resolves to something else on
a real consumer" class. Fixed in Phase 1 rather than deferred, because each one
is a hole in the feature being shipped:

1. **The reserved-segment check used a smaller token set than the resolver it
   models.** It claimed only canonical names and dirs, so `inv/notes.md` and
   `implementation/x.md` shadowed a type route and validated clean. The token
   union is now extracted as `Config.resolutionTokens()` — name, per-type alias,
   registry alias, `id_prefix` — and shared with `validateResolution`, so there
   is one definition of "what a user could type to mean this type".
2. **A percent-encoded separator evaded the same check.** Git stores a file
   literally named `rfc%2Fnotes.md`, and a router that decodes before matching
   sees two segments. The decoded spelling is checked too.
3. **`landing_page` sat outside the deny-list.** `landing_page:
   docs/private/home.md` with `exclude: [private]` validated, as did a landing
   page under `docs_dir/templates/`. Both are configs that contradict
   themselves — the consumer withholds the file and the front page 404s. Now
   rejected, along with a landing page an `additional_docs` entry also names.
4. **The `docs_dir` overlap and duplicate checks were exact byte compares.**
   `DOCS/secret.md` and `[README.md, readme.md]` both passed while naming the
   same file on any case-insensitive consumer. Both fold case now, and
   `docs_dir` is `path.Clean`ed for the comparison so `docs/.`, `docs//`, and
   `docs/sub/..` behave as the `docs` a consumer resolves them to.
5. **Win32 trims trailing periods as well as trailing spaces.** The shared
   validator already rejected `.. ` as invisible traversal; it now rejects
   `...`, `docs.`, and `README.md.` for the same reason. This narrows a rule
   that shipped in v1.1.0: `.../CHANGELOG.md` was an accepted `changelog.file`
   and is now rejected. Deliberate — the changelog test case moved from the
   accepted column to the rejected one.

Deferred, and Open Question 9 asks for a call on it: **`docs_dir` itself is
never path-validated.** `docs_dir: ../../etc` and `docs_dir: /etc` both load
clean today, and `cmd/root.go` joins the value for local writes. That predates
this feature and touches every existing repo, so it is not a Phase 1 change.
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 2: `docparse.Title`

The one public addition, plus collapsing the duplicate H1 implementation
INV-0007 F2 found.

<!--docz:tasks:start-->
#### Tasks

- [x] Add `Title(content []byte) string` to `pkg/doczcore/docparse` — new file
      `title.go`, beside `headings.go`. Returns the first H1's text with inline
      markdown stripped, or `""` when there is none. No error return: `""` is a
      normal outcome and the consumer supplies the fallback (INV-0007
      Decision 1 amendment).
- [x] Reuse the package's existing primitives rather than re-deriving them:
      `isFenceToggle` for fence awareness, `stripInlineMarkdown` for the text.
      A fenced `# not a title` must not match.
- [x] Support setext H1 — a non-blank line followed by a line of only `=`
      (Decision 4). `Title` reads markdown docz did not write, where setext is
      common; a `CONTRIBUTING.md` with a setext title must not fall back to the
      filename. **`Headings` is not touched** — this rule lives in `Title`
      alone. Needs an explicit test and a doc-comment sentence.
- [x] Skip a leading YAML frontmatter block, **only when the document opens
      with one** (Decision 5), so a `---` horizontal rule mid-document is never
      mistaken for a frontmatter opener. *Correction: this task claimed the
      rule "preserves `wiki.firstH1`'s behavior exactly". It does not, and the
      difference is the point — see the Phase 2 record.*
- [x] Verify `Headings` is byte-for-byte unchanged — its H1 exclusion is frozen
      behavior and `toc` plus consumer ToCs depend on it. The existing golden
      fixtures are the proof; they must not move.
- [x] Extend `renderFacts` in `docparse/golden_test.go` with a `# title` line
      so `impl_plan.md` and `messy.md` cover `Title` too, regenerate with
      `-update`, and **read the diff** rather than trusting it.
- [x] Add a dedicated fixture for the cases those two do not reach: no H1; H1
      inside a fence; multiple H1s (first wins); H1 not on line 1; H1 with
      inline markdown; H1 after frontmatter; setext; empty input.
- [x] Collapse `internal/wiki.firstH1` onto `docparse.Title` (Decision 3)
      so there is one H1 definition module-wide — the rule
      `docwrite.CheckTask`→`docparse.TaskItems` already follows. Note the
      behavior delta: `firstH1` is not fence-aware and does not strip inline
      markdown, so `# **Bold** Title` currently yields `**Bold** Title` in the
      MkDocs nav and would become `Bold Title`.
- [x] Update `internal/wiki` tests for the delta and regenerate the wiki
      goldens if nav titles move. Read that diff carefully — it is the only
      user-visible behavior change in this release.
- [x] Update `doc.go` to list `Title` beside `Headings` and `TaskItems`,
      keeping the facts-not-interpretation framing.
<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `docparse` golden fixtures regenerate to a diff that is **additive only** —
  the `# headings` and `# tasks` sections byte-identical.
- The new Title fixture covers all eight cases, each with an asserted
  expectation.
- `internal/wiki` has no second H1 scanner; `firstH1` is gone or is a one-line
  delegation.
- `go doc pkg/doczcore/docparse` shows `Title` with a contract stating the `""`
  case, the fence rule, the setext decision, and the frontmatter decision.
- `make ci` green.
<!--docz:criteria:end-->

#### Phase 2 record

Architecture review of `Title` before the signature freezes found four cases
where it returned the wrong string. All four are inputs a repo docz does not
control can produce, and all are fixed:

1. **An indented `---` inside a YAML block scalar closed the frontmatter
   block**, so the rest of the frontmatter was scanned as body and the title
   became whatever string a key held —
   `notes: |\n  ---\n  # Injected` yielded `Injected`. This is the exact
   scenario Decision 5 exists to prevent. Both delimiters now have to sit at
   column 0, matching `document.ParseFrontmatter`.
2. **A leading blank line defeated the skip entirely.** `ParseFrontmatter`
   trims leading newlines before looking for its delimiter and `Title` did not,
   so `internal/wiki` could call one, fall through to the other, and get a YAML
   line as the nav title. `Title` now trims the same way.
3. **A document opening with a thematic break lost its title**:
   `---\n\n# Title\n\n---` read everything between the rules as frontmatter. An
   opener followed by a blank line is now a rule, since real frontmatter opens
   with a key.
4. **The setext branch accepted any line at all**, so `- alpha`, `> quoted`,
   `<div>`, `| a | b |`, and `***` all became titles when underlined with `=`.
   It is the only branch that can return arbitrary line content — the ATX
   branch at least guarantees the line looked like a heading — so it now
   requires a paragraph.

Two further notes, documented rather than changed:

- **Decision 5's claim that the byte-0 rule "preserves `wiki.firstH1`'s
  behavior exactly" was wrong.** `firstH1` toggled on every `---`, so a
  mid-document rule hid every heading after it until the next rule; and it was
  neither fence-aware nor markdown-stripping. The collapse is an improvement in
  four distinct ways, not a lateral move. `TestDocTitle_H1Delegation` pins each
  delta.
- **`Title` is the only fact in the package with no `Line`**, which makes the
  "never reports the same line as `Headings`" invariant unprovable from outside
  the package. The signature is the one INV-0007 Decision 1 and DESIGN-0011
  fixed, so it ships as specified; `TestTitleAndHeadingsDoNotOverlap` proves the
  invariant against the raw fixture bytes instead. Worth revisiting only if a
  consumer turns up wanting to anchor or rewrite a title — the package is
  additive-only, so a line-carrying variant stays available.

`FuzzTitle` was added alongside, matching `document.FuzzParseChangelog`: 24.8M
executions, no panic and no result that was multi-line or untrimmed.
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 3: consumer proof + living docs

Prove the surface is importable exactly as docz-api will import it, then make
the repo's own documentation tell the truth.

<!--docz:tasks:start-->
#### Tasks

- [x] Add `test/consumer/consumer_v12_test.go` (Decision 6 — one file per
      release, the existing precedent) reading `cfg.API` fields by their public paths and call `docparse.Title`. Mirror
      the R10 clause literally: decode a block, prove `./` normalization, prove
      a traversal rejection via `errors.Is(err, config.ErrInvalidAPIPath)`,
      prove a dormant block does **not** reject, and prove `Title` returns `""`
      for a frontmatter-only document.
- [x] Note in the phase record that `make test-consumer` is what catches a
      regression here — `test/consumer/` is a separate module outside root
      `./...`, so `go test ./...` passes while it is broken. This exact trap
      bit during the PR that preceded this branch.
- [x] Update `.docz.example.yaml`: drop the "PROPOSED — not yet implemented"
      header from the `api:` block now that it is real.
- [x] README: document the `api:` block — fields, the dormancy guarantee, the
      `docs_dir`-mirrors-URL rule, and the blast-radius caution about enabling
      it. Add `docparse.Title` wherever the public packages are summarized.
- [x] Update `CLAUDE.md`'s `pkg/doczcore/config` and `pkg/doczcore/docparse`
      paragraphs — that file is the architecture map and is load-bearing for
      future work.
- [x] Record **R10** in DESIGN-0008's requirements list (R1–R9 today), in the
      same form as its siblings, so docz-api has an explicit acceptance
      criterion rather than an inference (INV-0007 Recommendation 5).
- [x] Godoc sweep: read `go doc -all` over `config` and `docparse` as a
      consumer would.
<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `make test-consumer` green, and demonstrably red if `Config.API` is renamed.
- `go doc -all ./pkg/doczcore/config ./pkg/doczcore/docparse` diffed against
  `v1.1.1` shows **additions only** — no signature or doc-comment regressions
  on existing symbols.
- README, `CLAUDE.md`, `.docz.example.yaml`, and DESIGN-0008 all describe the
  same block.
- `make ci` green.
<!--docz:criteria:end-->

#### Phase 3 record

- **`make test-consumer` is what catches a regression here.** `test/consumer/`
  is a separate module with its own `go.mod`, so it sits outside root `./...`
  and `go test ./...` stays green while it is broken. That trap bit during the
  patch PR that preceded this branch, when a template change broke the consumer
  proof and only `make ci` noticed. Verified live this time: renaming
  `Config.API` turns `make test-consumer` red with a build failure, and
  restoring it turns it green.
- **The godoc sweep diffed `go doc -all` over all five public packages against
  `v1.1.1`.** No exported symbol was removed or changed in any of them; the
  only non-additive line in the whole diff is the reflowed first sentence of
  `docparse`'s package comment. `config` gains `APIConfig` and
  `ErrInvalidAPIPath`, `docparse` gains `Title`, and nothing else moves.
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 4: the `v1.2.0` release

<!--docz:tasks:start-->
#### Tasks

- [x] Open the release PR with the `minor` label. `pr-semver-bump` +
      goreleaser cut and publish `v1.2.0`.
- [x] Verify the published module from a scratch module outside this repo:
      `go get github.com/donaldgifford/docz@v1.2.0`, then exercise the full R10
      surface — block decode, `./` normalization, `errors.Is` on a traversal
      rejection, a dormant block loading clean, and `docparse.Title` on a
      document with and without an H1. Covered externally rather than by a
      throwaway module: docz-api's `internal/doczcontract` R10 clause now
      exercises exactly this surface from a real consumer module pinned to the
      published `v1.2.0` (issue #87).
- [x] Post-tag `dont-release` PR flipping DESIGN-0011 → Implemented and
      IMPL-0016 → Completed (Decision 7 — the `#67`/`#68`/`#79` pattern, since
      the release PR's own merge is what cuts the tag).
- [x] Note in the release body that this is the release docz-api pins for R10,
      and that `v1.1.1` already changed `DefaultConfig()`/`EnabledTypes()` for
      the PLAN default — two consecutive releases touching defaults deserves one
      sentence so anyone bumping from `v1.1.0` sees both.
<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `v1.2.0` tagged and published; `go get` from the proxy works.
- The scratch-module R10 exercise passes against the **published** module, not
  a local `replace`.
- DESIGN-0011 Implemented, IMPL-0016 Completed.
<!--docz:criteria:end-->

#### Phase 4 status

**Complete.** PR [#84](https://github.com/donaldgifford/docz/pull/84) merged
2026-08-26 with the `minor` label; `pr-semver-bump` + goreleaser cut and
published `v1.2.0` (and `v1.2.1` has shipped since). The published-module
verification is covered by docz-api's `internal/doczcontract` R10 clause
against the pinned release rather than a throwaway scratch module (issue
#87). This document's status flip to Completed — and DESIGN-0011's to
Implemented — landed in the post-tag `dont-release` PR, closing out the
phase.

One correction from the release itself: goreleaser generates its own release
body, so the `### RELEASE NOTES` section extracted from #84 was overwritten
by boilerplate on publish. The `v1.2.0` release body was fixed after the
fact via `gh release edit` with the notes from #84. Future release PRs
should expect the same overwrite until the goreleaser/`pr-semver-bump`
ordering is reworked.

That last task turned out **not** to need the tag, contrary to how this record
first described it. `pr-semver-bump` is configured with
`release-notes-prefix: "### RELEASE NOTES"`, so the published release body is
authored in the PR description under that exact heading and is extracted at
merge — the same way `v1.1.0`'s notes were written in PR #78. The first draft
of this section used `## For the release notes`, which the action does not
match, so the note would have been silently dropped from the release. Fixed:
#84 now carries a `### RELEASE NOTES` section covering the new symbols in both
packages, the `changelog.file` behavior change, the `v1.1.1` PLAN default a
repo bumping from `v1.1.0` also crosses, and the R10 pin.

Also outstanding before merge: **Open Question 9** (`docs_dir` is not itself
path-validated) needs a decision.
<!--docz:phase:end-->

<!--docz:file-changes:start-->
## File Changes

| File | Action | Description |
| ---- | ------ | ----------- |
| `pkg/doczcore/config/config.go` | Modify | `APIConfig`, `Config.API`, `normalizeAPI`, `validateAPI`, `ErrInvalidAPIPath`, extracted `validateRepoRelativePath` |
| `pkg/doczcore/config/config_test.go` | Modify | API block table, inverted disabled table, merge semantics |
| `pkg/doczcore/config/parity_baseline_test.go` | Modify | Dormant-`api:`-block decode pin |
| `pkg/doczcore/docparse/title.go` | Create | `Title(content []byte) string` |
| `pkg/doczcore/docparse/title_test.go` | Create | The eight H1 cases |
| `pkg/doczcore/docparse/golden_test.go` | Modify | `renderFacts` gains a `# title` section |
| `pkg/doczcore/docparse/testdata/` | Create | New H1-edge-case fixture + regenerated goldens |
| `pkg/doczcore/docparse/doc.go` | Modify | Package doc lists `Title` |
| `internal/wiki/titles.go` | Modify | `firstH1` collapses onto `docparse.Title` |
| `internal/template/templates/docz_yaml.tmpl` | Modify | Dormant `api:` block |
| `test/consumer/` | Modify | R10 surface proof |
| `README.md` | Modify | `api:` block docs + blast-radius caution |
| `CLAUDE.md` | Modify | Architecture map for config + docparse |
| `.docz.example.yaml` | Modify | Drop the "proposed" header |
| `docs/design/0008-*.md` | Modify | Add contract clause R10 |
<!--docz:file-changes:end-->

<!--docz:testing:start-->
## Testing Plan

- [x] Config: decode / defaults / normalize / validate-enabled /
      validate-disabled tables, all `errors.Is`-asserted —
      `TestLoad_APIBlockNormalization` and `TestValidate_API`, the latter
      asserting the dormant inversion against the identical value in the same
      subtest
- [x] Config: merge semantics for the two slice fields — `TestMergeMaps_APIBlock`
      pins that the block deep-merges key by key while a list value is replaced
      wholesale. In-package, through `mergeMaps` + `decodeSettings` rather than
      `Load`, which reads the global config from the user's home directory
- [x] Parity: dormant-block decode pin (`TestLoad_DormantAPIBlockNowDecodes`);
      unknown-key leniency unchanged (`TestLoad_UnknownKeysIgnored`, plus the
      unknown-sibling case in the api table)
- [x] `docparse.Title`: table + golden fixtures. The table outgrew eight cases —
      the frontmatter and setext rules each needed several once review found
      what they got wrong — and `title_edges.md` carries the cases a single
      document *can* hold at once
- [x] `docparse.Headings`: golden fixtures **unchanged** (the freeze proof) —
      the regenerated diff adds a `# title` section and touches nothing else
- [x] `internal/wiki`: nav titles after the `firstH1` collapse —
      `TestDocTitle_H1Delegation` pins the old table plus each behavior delta;
      no wiki golden moved
- [x] `test/consumer`: R10 surface via public import paths — and verified red
      when `Config.API` is renamed, since this module sits outside root `./...`
- [x] Scratch module against the published `v1.2.0` — covered externally by
      docz-api's `internal/doczcontract`, a real consumer module pinned to the
      published release (issue #87)
- [x] `make ci` green at the end of every phase
<!--docz:testing:end-->

<!--docz:dependencies:start-->
## Dependencies

- **DESIGN-0011** — ten decisions recorded, zero open questions
- **INV-0007** — Concluded; supplies Decisions 1 and 2
- **`v1.1.1`** — merged and tagged (PR #83); this branch is cut from it
- **ADR-0001** — the additive-only rule that makes this a `minor`
- No external dependencies; no new modules
<!--docz:dependencies:end-->

<!--docz:open-questions:start-->
## Open Questions

All eight were resolved **(a)** on 2026-08-11; see **Decisions**
below. They are kept here for the alternatives, which record what was weighed.

### 1. What rules apply to `api.exclude` entries?

`exclude` entries are `docs_dir`-relative **directory prefixes**, not file
paths, so the shared validator's file-oriented rules do not all fit — notably
trailing `/`.

- **a. (Recommendation) Share the validator, but tolerate a trailing `/`.**
  Every rule that matters for safety — traversal, absolute, volume name, `~`,
  backslash, control characters, `.`/empty segments — applies identically to a
  directory prefix. Only "must be a file path, not a directory" is wrong here,
  so split that one branch out behind a parameter. `templates` and `templates/`
  should mean the same thing; rejecting the latter is the kind of papercut that
  makes a config feel brittle.
- **b. Apply the file rules verbatim**, rejecting a trailing `/`. Simplest
  code, one shared function with no parameters, at the cost of rejecting the
  natural way to write a directory.
- **c. Strip a trailing `/` in `normalizeAPI`**, then apply the file rules
  verbatim. Same user-visible result as (a) with no validator change — but it
  puts a semantic decision in the normalizer, and "Load normalizes, Validate
  judges" has so far kept normalization to purely lexical `./` stripping.
- **d. Give `exclude` its own validator.** Most precise, and reintroduces
  exactly the duplication INV-0007 Decision 2 exists to prevent.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 2. What should the shared path validator's signature be?

INV-0007 Decision 2 settled *that* it is shared and unexported, not its shape.

- **a. (Recommendation) `validateRepoRelativePath(field, value string) error`,
  returning a bare error the caller wraps.** The caller owns its sentinel
  (`ErrInvalidChangelogFile` / `ErrInvalidAPIPath`), so `errors.Is` stays
  precise per-block, and `field` keeps messages specific — "changelog.file",
  "api.additional_docs[1]". Matches how the current code already builds them.
- **b. Return a pre-wrapped error with one new shared sentinel**
  (`ErrInvalidPath`). Simpler call sites, but it collapses two sentinels into
  one and breaks `errors.Is(err, ErrInvalidChangelogFile)` for existing
  consumers — a real break on a frozen package.
- **c. Take the sentinel as a parameter.** Keeps both sentinels and centralizes
  wrapping, at the cost of an odd signature.
- **d. Make it a method on `Config`** so it can consult `DocsDir` and `Types`.
  Tempting, since the `additional_docs`-specific rules need both — but those
  rules are *not* shared, so the helper should stay a free function and the
  block-specific checks stay in `validateAPI`.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 3. Should `internal/wiki.firstH1` collapse onto `docparse.Title`?

The duplication INV-0007 F2 found. Collapsing is the module's stated rule, but
`firstH1` and a fence-aware, markdown-stripping `Title` are not identical, so
this moves some MkDocs nav titles.

- **a. (Recommendation) Yes — delete `firstH1`, call `docparse.Title`, accept
  the delta.** One H1 definition module-wide is what ADR-0001 states and what
  `docwrite.CheckTask` already does. The delta is strictly an improvement:
  `# **Bold** Title` becoming `Bold Title` is the correct rendering, and a
  fenced `# example` no longer being mistaken for a title is a bug fix.
  `DocTitle` prefers frontmatter anyway, so only frontmatter-less files are
  affected — which in this repo means none of the docz documents.
- **b. Yes, but preserve current behavior** by having `Title` not strip inline
  markdown. Avoids the nav delta and makes `Title` worse for its actual
  consumer: docz-site would render `**Bold** Title` in a breadcrumb.
- **c. Leave `firstH1` alone.** Zero risk to the wiki goldens, and it leaves
  two H1 scanners in one module — the exact state this work exists to fix.
- **d. Defer to a follow-up PR** so `v1.2.0` carries no `internal/wiki` change.
  Cleanest release diff; in practice the follow-up competes with docz-api work
  and does not happen.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 4. How should `Title` treat a setext H1?

```markdown
My Title
========
```

`Headings` is ATX-only and `firstH1` matches only `# `, so docz has never
recognized setext. But `Title`'s inputs are arbitrary repo files — a
`CONTRIBUTING.md` written by anyone — where setext is more common than in
docz-generated documents.

- **a. (Recommendation) Support it.** `Title`'s whole job is reading markdown
  docz did not write, and a `CONTRIBUTING.md` with a setext title returning
  `""` would fall back to the filename for no good reason. The rule is small: a
  non-blank line followed by a line of only `=`. It does **not** touch
  `Headings`, so nothing frozen changes.
- **b. ATX only.** Consistent with `Headings` and `firstH1`, trivially simple,
  documented as a known limitation — but it optimizes for internal consistency
  over the actual use case.
- **c. ATX only for now, revisit if a repo hits it.** Adding it later is
  additive and safe, so this is defensible; it just means the first repo to hit
  it gets a wrong title.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 5. Should `Title` skip YAML frontmatter?

`wiki.firstH1` toggles on `---` lines to avoid matching inside frontmatter.
`Headings` does not, because H2–H6 do not appear there.

- **a. (Recommendation) Yes, skip a leading `---` block.** A docz document's
  frontmatter contains no `# ` line today, so this is defensive rather than
  load-bearing — but `Title` targets arbitrary files, and frontmatter carrying
  a `#`-prefixed string in a multiline block scalar would otherwise yield
  nonsense. It also preserves `firstH1`'s behavior exactly, which makes Open
  Question 3's collapse safer.
- **b. No — walk the whole input like `Headings`.** Simpler, consistent with
  its sibling, and relies on frontmatter never containing an H1-shaped line.
- **c. Skip frontmatter only when it starts at byte 0.** What (a) means in
  practice; worth stating explicitly so a `---` horizontal rule mid-document is
  never mistaken for a frontmatter opener.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 6. Where does the consumer proof for the new surface live?

- **a. (Recommendation) A new `test/consumer/consumer_v12_test.go`.** Follows
  the existing precedent exactly — `consumer_test.go` covers the original
  surface and `consumer_v1_test.go` was added for what `v1.0.0` introduced, so
  a per-release file is already the pattern. It also makes "what did `v1.2.0`
  add to the contract" answerable by reading one file.
- **b. Extend `consumer_v1_test.go`.** Fewer files; muddies a file whose header
  explicitly says it is the v1.0.0 surface proof.
- **c. Extend `consumer_test.go`**, the original config+document file. Wrong
  home — `docparse.Title` is neither.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 7. PR and release strategy for this branch?

- **a. (Recommendation) One `minor` PR carrying all four phases, then a
  post-tag `dont-release` PR for the status flips.** Exactly the IMPL-0015
  shape (PR #78 → `v1.1.0` → PR #79), which has now worked cleanly twice.
  Phases are commit boundaries inside the one PR, so review still reads phase
  by phase.
- **b. Sequential per-phase PRs**, each `dont-release`, with a final `minor`.
  More review checkpoints; four times the CI and merge overhead for work that
  is not risky enough to warrant it. IMPL-0014 planned this and abandoned it
  mid-flight.
- **c. Split config and docparse into two `minor` releases.** Would ship the
  config block without the title extractor — precisely the split INV-0007's
  Recommendation 1 warns against, because docz-api fills the gap with its own
  H1 parser.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 8. Should Phase 2 extend the existing fixtures or add a new one?

- **a. (Recommendation) Both — extend `renderFacts` so the two existing
  fixtures also report `Title`, and add one new fixture for the edge cases.**
  Extending `renderFacts` gets `Title` coverage over realistic documents for
  free and makes any future change to it visible in an existing golden; the new
  fixture carries the pathological cases that would make `impl_plan.md`
  unrealistic.
- **b. New fixture only.** Keeps the existing goldens untouched — but then
  `Title` is only ever tested against contrived input.
- **c. Extend the existing fixtures only.** No new file, at the cost of
  stuffing fenced-H1 and setext oddities into fixtures meant to read like real
  documents.

> **Resolved 2026-08-11: (a).** See [Decisions](#decisions).

### 9. Should `docs_dir` itself be path-validated? (raised in Phase 1)

Security review of `validateAPI` found that `Validate()` checks only
`docs_dir != ""`. Confirmed to load clean today: `docs_dir: ../../etc`,
`docs_dir: /etc`, `docs_dir: ..\..\etc`, and `docs_dir: "docs‮"` — with no
`api:` block needed, so this is every repo. It matters twice over:
`Config.TypeDir()` returns `filepath.Join(docs_dir, dir)`, which is the path a
consumer feeds a git-tree lookup; and `cmd/root.go` joins it against the repo
root, so `docz init` on a hostile clone writes `README.md` files at
`<root>/../../etc/rfc/`. Phase 1 hardened the api rules to tolerate an unclean
`docs_dir` (`path.Clean` for the overlap comparison), but that is containment,
not a fix.

- **a. (Recommendation) Validate `docs_dir` unconditionally in `Validate()`,
  via `validateRepoRelativeDir`, and normalize it in `Load`.** Same helper,
  same rules, one more caller. It is the only remaining unvalidated
  repo-relative path in the config, and it is the one with the widest blast
  radius. Ships in this release so the api rules can stop compensating for it.
  Cost: a repo using `docs_dir: ../shared-docs` (a monorepo pattern that
  currently works) breaks on upgrade, which makes `v1.2.0` not purely additive
  for configs even though the API surface is.
- **b. Same rules, but as a warning rather than an error.** `Validate()`
  already returns `[]string` warnings for non-built-in types. Nothing breaks on
  upgrade and the problem becomes visible — but nothing is actually prevented,
  and `docz init` still writes outside the repo.
- **c. Validate it only when `api.enabled` is true.** Consistent with the
  dormancy guarantee and enough for the docz-api threat model. Leaves the
  `cmd/root.go` local-write path unguarded for everyone else, which is the half
  that runs on a developer's machine.
- **d. Defer to its own doc.** It is a pre-existing hole, not one this feature
  opened, and a breaking config change deserves its own DESIGN + a deprecation
  window. Cost: the hole stays open through `v1.2.0`.

> **Resolved 2026-12-30: (d).** v1.2.0 shipped without it and `docs_dir` is
> still not path-validated. Recorded when `impl.status.open-question`
> arrived (INV-0042); the fix is a new hard config error and wants its own
> design.
<!--docz:open-questions:end-->

<!--docz:decisions:start-->
## Decisions

All eight open questions resolved **(a)** on 2026-08-11. Question 9 was raised
during Phase 1 and was not decided before the release; it is recorded as
deferred **(d)** under the question.

| # | Question | Resolution |
| - | -------- | ---------- |
| 1 | `api.exclude` entry rules | Share the validator, tolerate a trailing `/` — exclude entries are directory prefixes, so `templates` and `templates/` mean the same thing. Every safety rule still applies |
| 2 | Shared validator signature | `validateRepoRelativePath(field, value string, ...) error` returning a **bare** error the caller wraps with its own sentinel — `errors.Is(err, ErrInvalidChangelogFile)` must keep working |
| 3 | Collapse `wiki.firstH1`? | Yes — delete it, call `docparse.Title`, accept the nav delta. One H1 definition module-wide, per ADR-0001 |
| 4 | Setext H1 | Support it in `Title` (a non-blank line followed by a line of only `=`). `Headings` is untouched |
| 5 | Frontmatter | Skip a leading `---` block, only when it starts at byte 0. Preserves `firstH1` behavior, making Decision 3's collapse safe |
| 6 | Consumer proof home | New `test/consumer/consumer_v12_test.go` — one file per release, matching the existing pattern |
| 7 | PR / release strategy | One `minor` PR carrying all four phases → `v1.2.0`, then a post-tag `dont-release` PR for the status flips |
| 8 | Fixture strategy | Both — extend `renderFacts` so the existing fixtures report `Title`, and add one new fixture for the edge cases |

### Note: Decisions 1 and 2 interact

Taken together they determine the helper's signature. Decision 2 asks for
`(field, value string)`; Decision 1 needs one rule — "must be a file path, not
a directory" — to be skippable for `exclude` entries. So the helper takes a
third argument:

```go
func validateRepoRelativePath(field, value string, allowDir bool) error
```

`LandingPage`, `AdditionalDocs`, and `changelog.file` pass `false`; `Exclude`
passes `true`. The alternative — a separate `validateRepoRelativeDir` wrapper —
buys a cleaner call site at the cost of two functions that must be kept in sync,
which is the duplication INV-0007 Decision 2 exists to prevent. Flagged here
because neither open question could settle it alone.
<!--docz:decisions:end-->

<!--docz:references:start-->
## References

- DESIGN-0011 — the design this implements; ten decisions, zero open questions
- INV-0007 — the internals audit; Decision 1 (`docparse.Title`), Decision 2
  (shared path validator), Decision 3 (docz does not construct routes)
- DESIGN-0010 / IMPL-0015 — the `changelog:` precedent this mirrors phase for
  phase, including the `docz_yaml.tmpl` round-trip guard that forces the
  template edit into Phase 1
- DESIGN-0008 — docz-api ingestion; gains contract clause R10 in Phase 3
- ADR-0001 — additive-only, roll-forward semver, one definition module-wide
- IMPL-0014 — the v1.0.0 plan whose per-phase-PR strategy was abandoned
  mid-flight, informing Decision 7
<!--docz:references:end-->
