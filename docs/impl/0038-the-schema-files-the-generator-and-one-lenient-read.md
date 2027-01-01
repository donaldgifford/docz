---
id: IMPL-0038
title: "The schema files, the generator, and one lenient read"
status: Draft
author: Donald Gifford
created: 2026-12-30
---

<!-- markdownlint-disable-file MD024 MD025 MD041 -->

# IMPL-0038: The schema files, the generator, and one lenient read

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Objective](#objective)
- [Scope](#scope)
  - [In Scope](#in-scope)
  - [Out of Scope](#out-of-scope)
- [Implementation Phases](#implementation-phases)
  - [Phase 0: The v3 cut](#phase-0-the-v3-cut)
    - [Tasks](#tasks)
    - [Success Criteria](#success-criteria)
  - [Phase 1: The schema files, the generator, and the catalogue](#phase-1-the-schema-files-the-generator-and-the-catalogue)
    - [Tasks](#tasks-1)
    - [Success Criteria](#success-criteria-1)
  - [Phase 2: Regions in the schema, docz schema, and docz explain](#phase-2-regions-in-the-schema-docz-schema-and-docz-explain)
    - [Tasks](#tasks-2)
    - [Success Criteria](#success-criteria-2)
  - [Phase 3: The config under docz validate](#phase-3-the-config-under-docz-validate)
    - [Tasks](#tasks-3)
    - [Success Criteria](#success-criteria-3)
  - [Phase 4: One lenient read, the switch package, and docz-api](#phase-4-one-lenient-read-the-switch-package-and-docz-api)
    - [Tasks](#tasks-4)
    - [Success Criteria](#success-criteria-4)
  - [Phase 5: Generated tables and types, ADR first](#phase-5-generated-tables-and-types-adr-first)
    - [Tasks](#tasks-5)
    - [Success Criteria](#success-criteria-5)
  - [Phase 6: Schema versions](#phase-6-schema-versions)
    - [Tasks](#tasks-6)
    - [Success Criteria](#success-criteria-6)
  - [Phase 7: v3.0.0](#phase-7-v300)
    - [Tasks](#tasks-7)
    - [Success Criteria](#success-criteria-7)
- [File Changes](#file-changes)
- [Testing Plan](#testing-plan)
- [Dependencies](#dependencies)
- [Open Questions](#open-questions)
  - [1. Where does the generator live?](#1-where-does-the-generator-live)
  - [2. Where does a finding's severity come from?](#2-where-does-a-findings-severity-come-from)
  - [3. Do the core's codes become exported constants?](#3-do-the-cores-codes-become-exported-constants)
  - [4. What does Config.Validate become?](#4-what-does-configvalidate-become)
  - [5. How does the CLI check what docz-api requires of a private repository?](#5-how-does-the-cli-check-what-docz-api-requires-of-a-private-repository)
  - [6. What happens to the config warnings on stderr?](#6-what-happens-to-the-config-warnings-on-stderr)
  - [7. What is the switch package, and what does it return?](#7-what-is-the-switch-package-and-what-does-it-return)
  - [8. Does a layout problem carry the finding's code?](#8-does-a-layout-problem-carry-the-findings-code)
  - [9. What decides the ADR trial?](#9-what-decides-the-adr-trial)
  - [10. Are the contract's document parts generated in this plan?](#10-are-the-contracts-document-parts-generated-in-this-plan)
  - [11. What is the config key for the version called?](#11-what-is-the-config-key-for-the-version-called)
  - [12. Does docz init write the version key?](#12-does-docz-init-write-the-version-key)
  - [13. Do the pages for codes belong in the wiki and the site?](#13-do-the-pages-for-codes-belong-in-the-wiki-and-the-site)
  - [14. How does CI get the hclkit binary for fmt and lint?](#14-how-does-ci-get-the-hclkit-binary-for-fmt-and-lint)
  - [15. How is v3 released?](#15-how-is-v3-released)
  - [16. How are the packages laid out?](#16-how-are-the-packages-laid-out)
  - [17. What happens to v2 while v3 is in beta, and after?](#17-what-happens-to-v2-while-v3-is-in-beta-and-after)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:objective:start-->
## Objective

Build what DESIGN-0033 describes, as docz v3: the general code in a
package tree of its own, one schema file per document type, a generator
that writes the code catalogue, its page, the published schema, and the
tables and types of each type package, plus one lenient read that
returns a document's model with its findings, the config checked by
`docz validate`, and schema versions.

Eight phases. Phases 0 to 6 were planned as a pull request and a beta
each; on 2026-12-31 the maintainer decided they ship as one pull request
and one beta, `v3.0.0-beta.1` (chart `2.0.0-beta.1`), so the later beta
numbers in the phases' tasks are the plan's and were never cut. Phase 7
is v3.0.0. The CLI, its JSON contracts, docz-api's HTTP
contract, and every document are unchanged except where a phase says
otherwise.

**Implements:** [DESIGN-0033](../design/0033-a-versioned-schema-per-document-type-and-a-generator.md)

<!--docz:objective:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- The v3 module path, the general and docz package trees, and the ADR
  that ends the v1-shape freeze.
- `schema/`: an HCL file per built-in type, one for the codes that
  belong to no type, and one for `.docz.yaml`.
- The generator, reading with hclkit, and its drift check.
- The code catalogue, one page of every code, `docz explain`, `docz schema`,
  and the schema as JSON.
- Config findings in `docz validate`, and the required-block check in
  `pkg/`.
- `Read` in each type package and the package holding the switch.
- docz-api logging findings at ingest and carrying errors in the
  layout's `problems`.
- Generated heading tables, skeletons, and types, ADR first.
- Schema versions.
- A migration guide for consumers of docz's Go packages.

<!--docz:in-scope:end-->

<!--docz:out-of-scope:start-->
### Out of Scope

- A second repository. The general tree stays here.
- Schemas written by a repository for its custom types.
- Any rewrite of a document's content by `--fix`.
- An ingest screen, and the reader drawing a section's problems.
- New rules as errors. Phase 2's unread rules arrive as warnings.
- Any change to what the CLI prints or exits with beyond the two new
  commands, config findings, and the version line.
- Any change to docz-api's HTTP contract beyond `LayoutProblem.code`.

<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

## Implementation Phases

Each phase builds on the previous one. A phase is complete when all its tasks
are checked off and its success criteria are met.

---

<!--docz:phase:start-->
### Phase 0: The v3 cut

The module path, the two package trees, and the record that the freeze
is over. No command behaves differently when this phase ends.

<!--docz:tasks:start-->
#### Tasks

- [x] Write the ADR that supersedes the v1-shape freeze of ADR-0001 and
  ADR-0002 for the v3 line, and says the shapes are settled again at
  v3.0.0. It is ADR-0006, Accepted.
- [x] Create `release/v2` from `main` at the last v2 release (Open
  Question 17). It is on origin at the merge of #291, which is v2.11.0
  plus documents.
- [x] Record in `.github/CLAUDE.md` what a v2 fix release from
  `release/v2` takes: every workflow there triggers on `main` only.
- [x] Change the module path to `/v3`: `go.mod`, every import, `ui/go.mod`,
  `test/consumer/go.mod` and its `replace`, `module_path` in `docz.just`,
  `go_package` in `api.just`, and the ldflags in `.goreleaser.yml`. The
  Dockerfiles name no module path.
- [x] Check the version ldflags by running the built binary's `version`
  command: a `-X` naming a path no package has is ignored silently.
- [x] Move docz's own packages (`config`, `document`, `doctemplate`,
  `index`, `repo`) from `pkg/doczcore/` to `pkg/docz/`, leaving
  `docparse` and `kinds` where they are: `pkg/doczcore/` becomes the
  general tree (Open Question 16).
- [x] Move `Finding`, `Severity`, and the JSON shape of a finding into
  `pkg/doczcore/finding`, which `config` may import. `finding.Sort` is
  exported for the tiers that compose.
- [x] Move what the general packages take from docz into the general
  tree, as `pkg/doczcore/docfile`: `NormalizeLineEndings`,
  `ErrNoFrontmatter`, `ErrUnsupportedLineEndings`, `FileMode`, and
  `DirMode`. `toc` and `docwrite` then import nothing of `pkg/docz/`.
- [x] Split `validate`: the region, marker, and reader rules and the kind
  catalogue are `pkg/doczcore/check`, with an `Options` that has no
  `Type` or `Filename`; the frontmatter rules and the `Document` that
  runs both are `pkg/docz/validate`.
- [x] Split `docwrite`: status and task state stay in
  `pkg/doczcore/docwrite`; `Create`, `NextNumber`, and `Render` are
  `pkg/docz/doccreate`.
- [x] Rewrite `pkg/doczcore/layer_test.go`'s rules for the new layout: the
  general tree imports only itself and the standard library; neither
  tree imports a type package; `pkg/` still imports nothing from
  `internal/`.
- [x] Rewrite `test/consumer` for the v3 paths, keeping every assertion.
- [x] Give `pkg/doczcore/check` tests of its own for `Document`: a
  case per rule family, a fuzz target, and the runbook-kind tests, with
  the code-family and corpus tests staying in `pkg/docz/validate`
  beside the frontmatter rules. A test there holds
  `validate.Document`'s findings less the `frontmatter.*`,
  `schema.name`, and `file.name` codes equal to `check.Document`'s.
- [x] Rename `test/consumer`'s `consumer_v2_*` files and bring its
  `doc.go` and comments up to the v3 layout.
- [x] Start `docs/migrating-to-v3.md` with a table of every moved package
  and changed name, old beside new. The otel tracer names under
  `internal/` carry the module path and so changed to `/v3` too.
- [x] Update the root `CLAUDE.md` (the module path, the frozen-package
  sentence, the area table), split `pkg/doczcore/CLAUDE.md` so
  `pkg/docz/` has its own, and correct each area's `CLAUDE.md`,
  `README.md`, and `DEVELOPMENT.md` where it names a moved package or
  `/v2`.
- [x] Note in ADR-0001 and ADR-0002 that ADR-0006 supersedes the freeze.
- [x] Bump `charts/docz` to the beta (2.0.0-beta.1, appVersion
  3.0.0-beta.1) and regenerate the changelog last.
- [ ] Merge with `dont-release` and cut `v3.0.0-beta.1` with
  `just release` from the merge commit. **deferred - human required:**
  pushing the branch, opening and merging the pull request, and pushing
  the tag are the maintainer's to do or to ask for.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `go build ./...` and `just ci` pass with no `/v2` import left in the
  tree outside `docs/` and the changelog.
- `just parity` passes with no golden re-captured and no new
  normaliser.
- `docz validate --format json` over this repository's `docs/` is
  byte-identical to v2's.
- The layer test fails when a general package is given an import of
  `config`, shown once by hand.
- `go install .../docz/v3/cmd/docz@v3.0.0-beta.1` works from a clean
  module cache.

Checked 2026-12-30 on `feat/v3-cut`: `just ci` and `just parity` pass with
no `/v2` import outside `docs/`, the changelog, and corpus fixtures that
quote the path as document text; `docz validate --format json` over
`docs/` is byte-identical to the v2.11.0 release binary's (101,883 bytes);
the layer test failed when `toc` was given an import of `config` and
passed when it was removed. The `go install` line waits on the tag.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 1: The schema files, the generator, and the catalogue

Schema files that hold rules only, a generator that reads them, and the
code catalogue as generated Go data and one generated page. No command
behaves differently when this phase ends.

<!--docz:tasks:start-->
#### Tasks

- [x] Add `github.com/donaldgifford/hclkit` at v0.2.0 to `go.mod` and
  `hashicorp/hcl` with it. Run `just license-check` and `govulncheck`.
- [x] Create the generator in `tools/schemagen/`, with the schema's Go
  structs: `Type`, `Status`, `Region`, `Heading`, `Rule`, and the `core`
  file's shape. Decode with hclkit's `LoadDir`.
- [x] The generator takes a schema directory and an output root as
  arguments (`-schema`, `-root`, and `-check`, which writes nothing) and
  names no docz package in its own code: each output path is a
  `go_package` or `page` attribute in the schema files.
- [x] Register a validator for rule codes across files through hclkit's
  `WithValidators` and report every problem with its file and line.
  hclkit's own `UniqueValidator` reads an attribute and a rule's code is
  its label, so the validator is the generator's: a duplicate code, an
  unknown severity, a `since` below 1, an empty summary or fix, and a
  code outside its type's prefix.
- [x] Write `schema/core.hcl` with one `rule` per code that belongs to no
  type: `file.*`, `frontmatter.*`, `marker.*`, `region.*`, `schema.*`,
  `template.*`, `toc.*`, `content.*`, `references.*`, `open-questions.*`,
  `tasks.*`, `steps.*`, and `index.drift`.
- [x] Write `schema/{rfc,adr,design,impl,investigation,runbook}.hcl` with
  that type's statuses and one `rule` per `<type>.*` code.
- [x] Give every rule its severity as the code emits it today, `since = 1`,
  a one-sentence `summary`, and a `fix`. Take the wording from the
  comment above each emit site.
- [x] Generate the catalogue as Go data in the general tree: a `CodeInfo`
  struct, `Codes()`, `LookupCode(code)`, and `SeverityOf(code)`, written
  to `pkg/doczcore/finding/catalogue_gen.go`. Type codes are in it as
  data, so the core still imports no type package.
- [x] Generate the code constants: a `codes_gen.go` in each type package
  replacing its hand-written `Code*` block, and one for the core's codes
  in `pkg/doczcore/finding`, which were string literals (Open Question
  3). A name is the code's words, so six `impl` and eleven `runbook`
  constants rename; `docs/migrating-to-v3.md` lists them.
- [x] Take each finding's severity from the catalogue at the emit site, in
  place of the literal beside it (Open Question 2).
- [x] Generate one file, `docs/reference/codes.md`, with a section per
  code grouped by family: the code as the heading, its severity, the
  version it arrived in, the summary, and the fix. It passes
  markdownlint and fits 80 columns.
- [x] Add it to the wiki nav under a Reference heading (`docz wiki
  update` wrote it), and confirm docz-api serves it as a page: a file
  under `docs_dir` is ingested with no `api.additional_docs` entry,
  which that key refuses for a path under `docs_dir` (Open Question 13).
  Confirmed by reading `internal/ingest/pages.go`'s `classifyDocsDir`:
  `docs/reference/codes.md` is under `docs_dir`, in no type directory,
  and under no `api.exclude` prefix. Not yet seen on a running server.
- [x] Add `just gen-schema` and `just gen-schema-check`. The check
  regenerates in memory (`-check`), writes nothing, and fails on any
  difference or missing file.
- [x] Add `just schema-fmt` and `just schema-lint`, which run
  `hclkit fmt --check` and `hclkit lint` over `schema/` (Open Question
  14). Write the lint schema for docz's schema files:
  `tools/schemagen/lint.hcl`, outside `schema/` so the generator does
  not read it as a schema file.
- [x] Extend the layer test: nothing under `pkg/` imports hclkit,
  `hashicorp/hcl`, or `go-cty`. Prove it by adding an import by hand and
  watching it fail. The third-party allow-list already refused them, so
  the extension is the three modules named in `TestThirdPartyAllowed`;
  a probe file importing `hcl/v2` from `finding` failed the test for
  every package that depends on `finding`, and passed once removed.
- [x] A test that the catalogue is closed both ways: every code a finding
  can carry is in the catalogue, and every catalogue entry is emitted by
  some test in the tree. It is `test/catalogue`: every finding literal
  under `pkg/`, `cmd/`, and `internal/` takes a generated constant and
  `finding.SeverityOf`, the constants and the catalogue are one set, and
  each code is named by a test. `template.render` was named by none and
  got one.
- [x] Wire `gen-schema-check`, `schema-fmt`, and `schema-lint` into
  `just ci` and into CI (the "Docs and repository checks" job, with
  `test/catalogue`), and widen the `go` path filter to `schema/**` and
  `tools/**`.
- [x] Record the generator, the schema directory, and the catalogue in the
  root `CLAUDE.md`'s table and in the general tree's `CLAUDE.md`.
- [x] Bump `charts/docz` to the beta (chart `2.0.0-beta.2`, appVersion
  `3.0.0-beta.2`) and regenerate the changelog last.
- [ ] Merge with `dont-release` and cut `v3.0.0-beta.2` with
  `just release` from the merge commit.
  **deferred - human required:** pushing, the pull request, the merge,
  and the tag are the maintainer's.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just gen-schema-check` passes on a clean tree and fails after a
  hand edit to any generated file.
- `docz validate --format json` over this repository's `docs/` and
  over every parity fixture is byte-identical before and after the
  phase.
- The closed-both-ways test passes with no exemption list.
- `test/consumer`'s `go.sum` gains no line.
- `just ci` passes.

Checked 2026-12-31 on `feat/v3-cut`. `just gen-schema-check` exits 0 on
the clean tree and 1, naming the file, after a line was appended to
`pkg/rfc/codes_gen.go`. `docz validate --format json` over this
repository's `docs/` is byte for byte what the v2.11.0 release binary
prints (101,883 bytes), and the two agree over each of the seven fixture
repositories under `test/parity` and `pkg/` that carry a `.docz.yaml`.
`test/catalogue` passes with no exemption list; it failed first for
`template.render`, which no test named. `test/consumer/go.sum` is
unchanged from `main`. `just ci` passes.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 2: Regions in the schema, `docz schema`, and `docz explain`

The schema files gain their regions, checked against the hand-written
tables they will later replace, and two commands print what the schema
says.

<!--docz:tasks:start-->
#### Tasks

- [x] Add every region to each type's schema file: kind, heading (level,
  and text or prefix), parent (a region nested in its parent's block),
  `required`, `repeat`, and reader, with `columns` for a table and
  `fields` for a field reader.
- [x] Declare docz's frontmatter fields and its marker prefix in the
  schema, where the code assumes them today: `marker_prefix`,
  `toc_marker`, and a `frontmatter` block per key in `schema/core.hcl`,
  held to `document.Frontmatter` and to `docparse` by
  `tools/schemagen/docz_test.go`.
- [x] Declare the reader set in the generator as a closed list (`questions`,
  `checklist`, `items`, `ordered`, `table`, `field`, `references`,
  `decisions`, `text`) with each reader's options, and register hclkit's
  reference validator so a region naming any other reader fails. The
  list is `tools/schemagen/readers.hcl`, embedded and handed to
  `validate.NewRefValidator` beside the schema files' bodies; a table
  with no `columns`, or `fields` on any reader but `field`, fails too.
- [x] A test per type that the schema's regions equal the package's
  hand-written `headings` table, entry for entry.
- [x] A test per type that the skeleton the schema implies equals
  `templates/schema/<type>.md`, line for line.
- [x] A test that each kind's reader and `repeat` agree with the kind
  catalogue's `Check` and `Singleton`. It is in `pkg/doczcore/check`,
  where the catalogue is, and reads the generated JSON; a table's
  columns are held by running its `Check` with and without each one.
- [x] Generate `api/schema/<type>.json` and `api/schema/core.json`, the
  schema model as JSON, and embed them the way `api/cli` embeds its
  schemas (package `api/schema`: `Core`, `Type`, `Names`, `Version`,
  `Shape`). The core's `json_dir` names the directory and its `version`
  is the schema set's version, which no rule's `since` may pass. Done
  before the kind-catalogue test below, which reads these files.
- [x] Write `api/schema/schema.schema.json`, the closed JSON Schema for
  that shape, and a test that every generated file validates against
  it.
- [x] `docz schema [type] [--format json|yaml]`: with no argument, the
  list of types and the schema set's version; with one, that type's
  schema. Unknown type exits 2. YAML is the default, an alias names its
  type, and `core` prints what belongs to no type. The generated files
  carry the set's version as `schema_set_version`, since
  `schema_version` is the shape's major in every other CLI output.
- [x] `docz explain <code>`: prints the page's text from the catalogue. An
  unknown code exits 1 and names the nearest codes: those within three
  edits, then the rest of its family, five at most. `test/catalogue`
  holds the page's sections to the same summary and fix.
- [x] Govern `docz schema --format json` in `api/cli/` and add both
  commands to `cmd/cli_contract_test.go`. `api/cli/schema.schema.json`
  governs the list; with an argument the output is a file of
  `api/schema` and is validated against that package's shape. `explain`
  prints text, so its contract is two committed outputs under
  `cmd/testdata/explain/`.
- [x] Give every reader its unread rule in the schema, and implement the
  ones that do not exist yet as warnings: a `checklist`, `items`,
  `ordered`, `table`, or `field` region with content the reader read
  nothing from. A rule names its reader in an `unread` attribute, and a
  reader with `must_read` needs one. Three existed under other names
  (`open-questions.unread`, `content.not-bullets` for `items`,
  `content.no-table` for `table`); `checklist.unread`,
  `ordered.unread`, and `field.unread` are new. `text`, `references`,
  and `decisions` need not read. `field.unread` is reported only where
  no type rule already says the label is missing, which leaves an
  investigation's conclusion at an unfinished status.
- [x] Run the new unread rules over this repository and the parity
  fixtures and record the counts in this document before deciding any
  severity. Counted 2026-12-31 with the build of this branch.
  `checklist.unread`, `ordered.unread`, and `field.unread` are each
  reported 0 times over this repository's 124 documents and 0 times
  over the seven fixture repositories under `test/parity/fixtures`. The
  type packages' corpora report one: `field.unread` for
  `pkg/investigation/testdata/docz-inv-0006`, an Open investigation
  whose conclusion is prose. For comparison, the three unread rules
  that existed report, over this repository: `content.not-bullets` 1,
  `content.no-table` 1, `open-questions.unread` 0. All three new rules
  stay warnings.
- [x] Document both commands in the README and in `cmd/CLAUDE.md`.
- [x] Bump `charts/docz` to the beta (chart `2.0.0-beta.3`, appVersion
  `3.0.0-beta.3`) and regenerate the changelog last.
- [ ] Merge with `dont-release` and cut `v3.0.0-beta.3` with
  `just release` from the merge commit.
  **deferred - human required:** pushing, the pull request, the merge,
  and the tag are the maintainer's.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The three agreement tests pass for all six types with no entry
  skipped.
- `docz schema impl --format json` validates against
  `schema.schema.json`, and `docz explain open-questions.unread` prints
  the same summary and fix as its section of the page.
- No new unread rule is an error, and the counts for each are written
  in this document.
- `just ci` and `just parity` pass.

Checked 2026-12-31 on `feat/v3-cut`. The regions, skeleton, and kind
catalogue tests run for all six types with no entry skipped, and each
failed when a heading, a required flag, a reader, or a table column was
changed by hand. `cmd`'s contract test validates
`docz schema <type> --format json` for every type and for `core`
against `schema.schema.json`. `docz explain` prints the catalogue's
summary and fix for every code, and `test/catalogue` holds each code's
section of the page to the same two strings. The three new unread
rules are warnings, with their counts under the task above. `just ci`
and `just parity` pass; `just ci` failed first in the frontend, whose
test wants a parser for every committed CLI fixture, and `schema.json`
is now listed there as an output docz-review never reads.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 3: The config under `docz validate`

`.docz.yaml` gets a schema, findings with codes, and one required-block
check that the CLI and the server both run.

<!--docz:tasks:start-->
#### Tasks

- [x] Write `schema/config.hcl`: every key `.docz.yaml` may hold, its
  type, and which blocks a repository must declare (`required` is
  `always` for `docs_dir` and `types`, and `private` for
  `access.scopes`). A test holds the tree to `config.Config`'s yaml
  tags and Go types.
- [x] Generate `api/schema/docz-config.schema.json`, a JSON Schema for the
  file, and a test that the config `docz init` writes validates against
  it, as does every parity fixture's.
- [x] Generate the tree of known keys as Go data.
- [x] Change `Config.Validate` to return findings, every one of them,
  where it returns warning strings and the first error (Open Question
  4). The detail of each warning keeps today's wording.
- [x] Report `config.key.unknown`, a warning, for a key the tree does not
  hold, at its line. It needs the raw bytes, so it is a function beside
  `ParseBytes`.
- [x] Report `config.type.removed` for a `types.plan` block, saying the
  type was removed and is now a custom type. A custom type is no finding
  at all.
- [x] Report each validation error as `config.invalid` and a file that
  does not parse as `config.unparseable`.
- [x] Move the required-block check from `internal/ingest` into `pkg/`
  as `config.block.missing`, taking whether the repository is private as
  an option. `internal/ingest.CheckConfig` calls it and keeps its own
  error codes.
- [x] Set the severities (Open Question 5): no `docs_dir` or no
  `types:` is an error, since docz-api refuses the repository. No
  scope under `access:` is a warning for the CLI, which `--strict`
  fails on like any other, and an error for a caller that knows the
  repository is private, which is the server.
  One code has one severity in the catalogue, so the warning is its own
  code, `config.access.unset`, and `config.block.missing` is always an
  error.
- [x] Every command other than `validate` prints config warnings on
  stderr as it does today, from the findings' details (Open Question
  6).
- [x] `docz validate` prints config findings first, as
  `.docz.yaml:line code detail`, with no flag of their own: plain
  `validate` reports them and `--strict` exits 1 on the warnings.
- [x] Add a `config` array to `docz validate --format json`, count its
  findings in `errors` and `warnings`, bump the `$version` of
  `api/cli/validate.schema.json`, and regenerate the reader's CLI
  types.
- [x] Add the `config.*` rules to `schema/core.hcl`, so they are on the page
  and `docz explain` knows them.
- [x] Tests: an unknown top-level key, an unknown nested key, a key under
  a custom type's block, `plan`, two errors at once, and each required
  block missing.
- [x] Add `Config.Validate`'s change to `docs/migrating-to-v3.md`, and
  update the README's validate section and `internal/CLAUDE.md`.
- [x] Bump `charts/docz` to the beta (chart `2.0.0-beta.4`, appVersion
  `3.0.0-beta.4`) and regenerate the changelog last.
- [ ] Merge with `dont-release` and cut `v3.0.0-beta.4` with
  `just release` from the merge commit.
  **deferred - human required:** pushing, the pull request, the merge,
  and the tag are the maintainer's.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- A config with `typez:`, a `plan` type, and `html.theme: papre`
  reports three findings from `docz validate`, and `--strict` exits 1.
- A config with two errors reports both.
- `internal/ingest`'s tests pass unchanged, and its required-block
  check has no logic of its own left.
- Every command other than `validate` prints what it printed before:
  `just parity` passes with no new normaliser.
- `just ci` passes.

Checked 2026-12-31 on `feat/v3-cut`. A configuration with `typez:`, a
`plan` block, an `html.theme` of `papre`, and a custom type gives
`config.key.unknown`, `config.type.removed`, and `config.theme.unknown`
from `docz validate`, nothing for the custom type, exit 0 plain and
exit 1 under `--strict`; `docz list` on the same file prints the three
stderr warnings it printed before. A file with an empty `docs_dir` and a
`write` scope reports two `config.invalid` findings where `docz list`
stops on the first. `internal/ingest`'s `CheckConfig` tests pass with no
test file changed; two other tests there called `cfg.Validate()`
directly and were moved to its new signature. `just parity` passes with
no new normaliser, and `just ci` passes.

Three things differ from the tasks as written. The missing scope has
two codes, `config.block.missing` for a private repository and
`config.access.unset` otherwise, because a code has one severity in
the catalogue. Today's note for a type that is not built in is still a
finding of `Config.Validate`, `config.type.custom`, since every other
command prints it and parity pins that; `config.Check`, which is what
`docz validate` reports, drops it. An unknown theme has its own code,
`config.theme.unknown`. This repository's `.docz.yaml` now writes its
`access:` block out.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 4: One lenient read, the switch package, and docz-api

A consumer gets a document's model and all of its findings from one
call, and the server starts looking at what it ingests.

<!--docz:tasks:start-->
#### Tasks

- [x] Add `Read(content []byte, opts ReadOptions) (Doc, []Finding)` to
  each of the six type packages. It parses once and returns the generic
  and type findings together, sorted as `cmd/validate.go` sorts them.
- [x] `ReadOptions` carries the schema, the type's config, the filename,
  and the ToC threshold. A zero value reads against the built-in
  schema.
- [x] Make each package's `Validate` a thin call over the same parsed
  document, so nothing parses twice.
- [x] A document `Parse` rejects comes back as a zero `Doc` and the
  findings that say why.
- [x] Add `pkg/doccheck` (Open Question 7) with one function from a
  schema or type name, content, and options to every finding. Its switch
  is generated from the list of schema files.
- [x] Replace `typeValidator` and `applyTypeTier` in `cmd/validate.go`
  with that call. `cmd/validate_test.go` passes unedited.
- [x] Extend the layer test: `pkg/doccheck`, `pkg/layout`, `pkg/export`,
  and `cmd/` are the only importers of a type package.
  `internal/mcp` is allowed by name too: it serves a document's typed
  fields, which `pkg/doccheck` does not return.
- [x] Add `Read` and `pkg/doccheck` to `test/consumer`.
- [x] In docz-api, call `pkg/doccheck` for each document at ingest,
  against the repository's own config. Log one line per document that has
  errors, with the count and the codes, following
  `internal/queue/CLAUDE.md`'s rules for what a log line may hold.
- [x] Add an optional `code` to `LayoutProblem` in `api/openapi.yaml` and
  `api/layout.schema.json` (Open Question 8), bump the `$version`, and
  regenerate the reader's client.
- [x] Where the server builds a document's layout, append each error
  finding to `problems` with its code, detail, and line.
- [x] Measure the layout endpoint's time before and after on the largest
  document in the fixtures, and record both numbers here.
  On `pkg/design/testdata/docz-design-0014.md` (101,687 bytes), Apple M5
  Max, `go test ./internal/httpapi -bench BenchmarkLayout`: 0.69 ms
  before. After, 2.75 ms the first time a version of a document is
  served and 0.75 ms every time after, because the check's result is
  cached by content hash, type, path, and configuration. The check
  alone is about three times the layout, so without the cache every
  request would have been four times as slow.
- [x] A server test over a document with an unread Open Questions
  section: the log line is written and the layout's `problems` holds
  `open-questions.unread`.
- [x] Update `internal/httpapi/CLAUDE.md`, `pkg/CLAUDE.md`, and
  `cmd/CLAUDE.md`.
- [x] Bump `charts/docz` to the beta (chart `2.0.0-beta.5`, appVersion
  `3.0.0-beta.5`) and regenerate the changelog last.
- [ ] Merge with `dont-release` and cut `v3.0.0-beta.5` with
  `just release` from the merge commit.
  **deferred - human required:** pushing, the pull request, the merge,
  and the tag are the maintainer's.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- For every corpus document in every type package, `Read`'s findings
  equal the generic tier's and `Validate`'s together.
- `docz validate --format json` over this repository and the parity
  fixtures is byte-identical before and after the switch replaces
  `typeValidator`.
- The layout endpoint's measured time grows by no more than a fifth.
- A document with no errors has the same layout as before, byte for
  byte.
- `just ci` passes, with `just api test` and the consumer module.

Checked 2026-12-31 on `feat/v3-cut`. `read_test.go` in each type
package holds `Read` to the two tiers together for every corpus
document, marked and unmarked. `docz validate --format json` over this
repository and the seven parity fixtures is byte-identical before and
after the switch (101,883 bytes for the repository). `cmd/validate_test.go`
is unedited. The layout's time is under the measurement task: a
request for a version already served grows by 8%, inside the fifth
allowed, and the first request for a version does not meet it, at four
times. The maintainer accepted the first request's time on
2026-12-31. `layout_findings_test.go` holds the endpoint's layout, with its
coded problems removed, to `layout.Build`'s bytes for all 46 corpus
documents. `just ci` passes, which runs `api::test` and the consumer
module.

The OpenAPI contract is 1.11.0 and `api/cli/inspect.schema.json` 1.4,
since `docz inspect` embeds the same problem shape.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 5: Generated tables and types, ADR first

The generator writes what was hand-written, one type at a time. ADR is
the trial, and the phase may stop after it. A generated type may differ
from the hand-written one where the generator's shape is better; each
difference goes in the migration guide.

<!--docz:tasks:start-->
#### Tasks

- [x] Generate `pkg/adr/headings_gen.go` (the kind constants and the
  `headings` table) and `templates/schema/adr.md`, and delete the
  hand-written ones. A type opts in with `generate_headings` and
  `generate_skeleton`; the skeleton's bytes did not change.
- [x] Extend the schema so a region can name its Go field, its doc
  comment, and whether a hand-written function fills it. A region takes
  `field`, `doc`, `go_type`, `fill`, and `struct` with `struct_doc`; the
  core takes `go_field` on a frontmatter key, `go_import` blocks, and a
  `reader_go` block per reader with the field's type and the expression
  that reads it, so the generator still names no docz package.
- [x] Generate `pkg/adr/doc_gen.go`: the `Doc` struct and the types it
  holds.
- [x] Generate the body of `Parse`'s switch from region kind to reader
  for the regions a plain reader fills. What is left hand-written is a
  function per field the schema marks as such. The switch is
  `fillRegions` in `doc_gen.go`; `Parse` keeps the frontmatter and the
  region resolution and calls it.
- [x] Run the ADR corpus and `FuzzParse`. The golden fact files change
  only where a field was renamed, and every such line is reviewed. No
  golden changed, and `FuzzParse` ran clean for sixty seconds.
- [x] List every difference between the hand-written and the generated
  `pkg/adr` API, from `apidiff`, in `docs/migrating-to-v3.md`. `apidiff`
  reports none; the guide lists the one thing it does not see, that
  `References` and `OpenQuestions` changed places in the struct.
- [x] **Trial gate.** Write the verdict here: the line counts of schema
  plus generated plus hand-written code before and after, how many
  fields needed a hand-written function, and a recommendation to continue
  or to stop (Open Question 9). Stop and ask before the next task.

  **Verdict, 2026-12-31.**

  | `pkg/adr` | Before | After |
  | --- | --- | --- |
  | Hand-written (`doc.go`, `headings.go`, `parse.go`) | 247 | 100 |
  | Hand-written skeleton (`templates/schema/adr.md`) | 20 | 0 |
  | Generated (`doc_gen.go`, `headings_gen.go`, skeleton) | 0 | 164 |
  | Schema lines for ADR (`schema/adr.hcl`) | 0 | 29 |

  Paid once, for every type: 42 lines in `schema/core.hcl` and 491 lines
  of generator (`gen_doc.go` 343, `gen_headings.go` 148), with goldens.

  One field of nine needed a hand-written function: `Alternatives`,
  whose function is one line, because the closed reader set has no
  reader for a labelled subsection. The other eight are read by the
  expression their reader declares. The corpus goldens did not change,
  `apidiff` reports nothing, and `just ci` and `just parity` pass.

  Recommendation: continue, in two steps. The heading table and the
  skeleton are worth generating for all six types now, since that is
  what lets the agreement tests go. The `Doc` struct is worth
  generating for RFC, design, and investigation, which are shaped as
  ADR is. IMPL and runbook are not: their phases, tasks, steps, and
  lookups are walkers, so most of their fields would be `fill`
  functions over hand-written types, and the generator would write
  little more than the struct's outer shell. Decide those two after
  the three plain types are done. ADR is the simplest type, so this
  trial is the best case and says little about the hard ones.

  > **Answered 2026-12-31: continue, as recommended.** Tables and
  > skeletons for all six types, `Doc` for RFC, design, and
  > investigation, and IMPL and runbook decided after those. Phases 0 to
  > 6 ship as one pull request and one beta.
- [x] RFC: the same generated files, corpus, fuzz, and migration notes.
  No golden changed, `apidiff` reports nothing, and sixty seconds of
  `FuzzParse` ran clean. `Risk` and the functions for alternatives,
  risks, and criteria are hand-written.
- [x] Design: the same. No field needed a hand-written function.
- [x] Investigation: the same. A region may now fill more than one
  field (`also` blocks with `fill_doc`), which the context and the
  conclusion do; six of eleven regions use a hand-written function.
- [x] IMPL: the same, including the phase and task grammar's fields.
  Decided 2027-01-01: generate it. `Doc` and the switch are generated;
  `Phases` is a `walked` field, declared by the schema and filled by
  the package's own walk, and `Phase`, `Task`, and `Marker` stay
  hand-written. No golden changed, `apidiff` reports nothing, and sixty
  seconds of `FuzzParse` found nothing.
- [x] Runbook: the same.
  As IMPL: `Procedures` and `Scenarios` are `walked`, and `Parse` hands
  the switch the top-level regions only, as the hand-written one read
  them. No golden changed, `apidiff` reports nothing, and sixty seconds
  of `FuzzParse` found nothing.
- [x] Delete the three agreement tests from Phase 2 for each type as its
  tables become generated, since there is nothing left to agree with.
  The heading-table and skeleton tests are deleted for all six types;
  `gen-schema-check` holds both now. The kind catalogue's test stays
  until the catalogue is generated.
- [x] Generate the kind catalogue's entries (`Singleton` and which `Check`)
  from the schema, leaving the `Check` functions hand-written.
  `check/catalogue_gen.go`, from each region's `repeat` and a new `check`
  attribute; the fifty entries are the hand-written ones. The
  agreement test stays for what is still stated by hand: that a kind's
  reader is the one its check reads.
- [x] Generate the `Layout*` components of `api/openapi.yaml` and
  `api/layout.schema.json` from the schema (Open Question 10), with
  the hand-written ones as the test: the generated files are
  byte-identical to them, or each difference is reviewed and listed.
  Decided 2027-01-01: a schema file for the layout model, now.
  `schema/layout.hcl` declares the top-level object and the twenty-two
  definitions, and the generator writes `api/layout.schema.json` whole
  and the components into `api/openapi.yaml` between two marker
  comments. Both parse to the values the hand-written files held. The
  differences, all reviewed: a description now comes before `type` in
  `count` and `facts`, and after it in `question.resolutions` and
  `card.heading`, as everywhere else; in the YAML, four descriptions
  that were folded at 120 columns are one line each, and the two marker
  lines are new. `api/cli/inspect.schema.json` keeps its hand-written
  copy, held by `TestInspectLayoutSchemasMatch`.
- [x] Follow each changed type through `pkg/layout`, `pkg/export`, the
  server, and the MCP tools, and confirm the HTTP and CLI contracts did
  not move: the contract tests pass with no fixture regenerated.
  No fixture was regenerated for this phase: `pkg/layout`'s and
  `pkg/export`'s goldens, the server's tests, and both contract tests
  pass as they were.
- [x] Update `pkg/CLAUDE.md`: which files in a type package are generated
  and what a new region needs.
- [ ] Bump `charts/docz` to the beta, regenerate the changelog last, merge
  with `dont-release`, and cut `v3.0.0-beta.6` with `just release` from
  the merge commit.
  The chart is at `2.0.0-beta.1`, the one beta Phases 0 to 6 ship as.
  deferred - human required: merging and tagging are the maintainer's.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- For each converted type: the corpus reports the same facts for
  every document, and the fuzz test runs clean for sixty seconds.
- The trial's verdict is written in this document and the maintainer
  has answered it.
- Every API difference is in the migration guide, and
  `cmd/cli_contract_test.go` and the OpenAPI contract test pass with no
  fixture regenerated.
- `just ci` and `just parity` pass after each type.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 6: Schema versions

The schema set gets a number, a repository states the one it is held
to, and a rule newer than that is a warning there.

<!--docz:tasks:start-->
#### Tasks

- [x] Add the schema set's version as a generated constant, 1, and print
  it from `docz schema` and `docz version`. `finding.SchemaVersion`, from `core.hcl`'s `version`; `docz version`
  prints a second line, and `docz schema` already had it.
- [x] Add the config key (Open Question 11) to `config`, to
  `schema/config.hcl`, and to `docz config`'s output. Absent means 1.
- [x] `docz init` writes the key at the current version (Open Question
  12), with a parity normaliser that drops the line, as `access` and
  `html` have.
- [x] Resolve a finding's severity at report time: a rule whose `since`
  is above the repository's version is a warning, with "an error at
  schema version N" appended to its detail. `finding.Resolve`, run last by each caller that knows the version.
- [x] Print one line when any finding was lowered that way, naming the
  key to change.
- [x] Report `config.schema-version.unknown`, a warning, for a version
  above the one this docz knows, and read the repository at the newest
  known version. Zero or less is `config.invalid`.
- [x] Carry the repository's version through `Read`'s options and
  `pkg/doccheck`, so docz-api resolves severities the same way. `ReadOptions.SchemaVersion`; zero lowers nothing.
- [x] Report the version in `docz validate --format json` under a name
  that is not `schema_version`, which that output already uses for its
  own contract. `document_schema_version`, and `lowered` when any;
  `validate.schema.json` is `$version` 1.3.
- [x] Tests with a catalogue built for the test that holds a rule at
  `since = 2`: a repository at 1 gets a warning, at 2 an error, at 3 the
  unknown-version finding and an error. `finding/version_test.go` for the severities and
  `config/schemaversion_test.go` for the unknown version.
- [x] Show each rule's `since` in its section, and write "Schema versions"
  in `docs/migrating-to-v3.md`: what the number is, how to raise it, and
  what a release note says when it moves. The page has had `Since` since Phase 1.
- [x] Record in `.github/CLAUDE.md` that a rule added as an error, or a
  warning made one, needs a new schema version.
- [ ] Bump `charts/docz` to the beta, regenerate the changelog last, merge
  with `dont-release`, and cut `v3.0.0-beta.7` with `just release` from
  the merge commit.
  The chart is at `2.0.0-beta.1`, the one beta Phases 0 to 6 ship as.
  deferred - human required: merging and tagging are the maintainer's.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- No finding in this repository or in any parity fixture changes
  severity: every existing rule is at `since = 1`.
- The three test cases above pass, and docz-api's test reports the
  same severities as the CLI for the same repository.
- `just parity` passes with the one new normaliser and no re-captured
  golden.
- `just ci` passes.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 7: v3.0.0

The release, the records, and the consumers outside this repository.

<!--docz:tasks:start-->
#### Tasks

- [x] Finish `docs/migrating-to-v3.md`: the module path, every moved
  package, every changed shape, the two new commands, config findings,
  and schema versions.
  Each is in the guide as of Phase 6. The generated type packages after
  ADR are added with them, if the trial continues.
- [ ] Walk a real cluster on the last beta: the site and the API behave
  as on v2, one document with an error shows it in its layout, and the
  server's log has the line.
  deferred - human required: a deployment and a promotion are the
  maintainer's.
- [ ] Build one outside consumer of docz's Go packages against the last
  beta, following only the migration guide, and fix the guide where it
  fell short.
  deferred - blocked: needs a pushed beta tag to `go get`.
- [ ] Open the release pull request with the `major` label, which takes
  the last beta to v3.0.0, with `charts/docz` bumped for it.
  deferred - human required: pull requests and labels are the
  maintainer's.
- [ ] Verify the release by hand: the chart and both images are pullable
  at the new version, and `go install .../docz/v3/cmd/docz@v3.0.0`
  works.
  deferred - blocked: there is no release yet.
- [ ] Set DESIGN-0033 to Implemented, or to Approved with a note when the
  trial stopped Phase 5.
  deferred - human required: which status depends on the answer to
  Phase 5's trial gate.
- [ ] Comment on #272 with what shipped and close it, or name what is
  left in a new issue.
  deferred - human required: nothing has shipped yet, and the comment
  is public.
- [ ] File the follow-ups: the ingest screen, the reader showing a
  section's problems, and any reader the unread counts in Phase 2 argue for
  promoting.
  deferred - human required: issues are filed by the maintainer.
- [ ] Resync the docz plugin in the marketplace: its skill names the
  codes and the question grammar, and can now point at `docz explain`.
  deferred - blocked: the plugin is in another repository and follows
  the release.
- [ ] Set this plan to Completed.
  deferred - human required: after the release.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- v3.0.0 is released and installable, and the chart and images are
  verified by hand.
- An outside consumer builds against v3 from the migration guide
  alone.
- `docz validate --strict` over this repository reports nothing new.
- Every follow-up has an issue number written beside its task.

<!--docz:criteria:end-->
<!--docz:phase:end-->

---

<!--docz:file-changes:start-->
## File Changes

| File | Action | Description |
| ---- | ------ | ----------- |
| `go.mod`, every `*.go`, `docz.just`, `api.just` | Modify | The `/v3` module path |
| `pkg/doczcore/` | Modify | The general tree: `docparse`, `kinds`, `finding`, `validate`, `toc`, `docwrite` |
| `pkg/docz/` | Create | docz's own: `config`, `document`, `doctemplate`, `index`, `repo`, `validate` |
| `pkg/doczcore/layer_test.go` | Modify | The rules for the two trees and for hclkit |
| `docs/adr/` | Create | The ADR that ends the freeze |
| `docs/migrating-to-v3.md` | Create | Every moved package and changed shape |
| `schema/*.hcl` | Create | Core, six types, and the config |
| `tools/schemagen/` | Create | The generator |
| `pkg/doczcore/finding/codes_gen.go` | Create | The catalogue and the core's code constants |
| `pkg/docz/config/` | Modify | `Validate` returns findings; the version key |
| `pkg/<type>/codes_gen.go` | Create | Each type's code constants |
| `pkg/<type>/read.go` | Create | `Read` |
| `pkg/<type>/{headings,doc}_gen.go` | Create | Phase 5, replacing hand-written files |
| `pkg/doccheck/` | Create | The switch |
| `cmd/{schema,explain}.go` | Create | Two commands |
| `cmd/validate.go` | Modify | Config findings; the switch; versions |
| `api/schema/` | Create | The schema as JSON and its JSON Schema |
| `api/cli/*.schema.json` | Modify | `validate` gains `config`; `schema` is new |
| `api/openapi.yaml`, `api/layout.schema.json` | Modify | `LayoutProblem.code` |
| `internal/ingest/`, `internal/httpapi/` | Modify | The shared config check; findings at ingest and in the layout |
| `docs/reference/codes.md` | Create | One generated page of every code |
| `docz.just`, `.github/workflows/ci.yml` | Modify | `gen-schema`, its check, and the path filter |
| `test/parity/parity.go` | Modify | One normaliser for the version key |
| `test/consumer/` | Modify | The v3 paths; `Read` and the switch from outside |
| `charts/docz/Chart.yaml` | Modify | Bumped with each beta and for v3.0.0 |

<!--docz:file-changes:end-->

<!--docz:testing:start-->
## Testing Plan

- [x] The layer test holds the two trees apart and fails when shown a
  bad import (Phase 0).
- [x] The catalogue is closed both ways (Phase 1).
- [x] `gen-schema-check` fails on a hand edit (Phase 1).
- [x] `docz validate --format json` is byte-identical across Phases 0,
  1, 2, and 4 for this repository and every parity fixture.
- [x] Schema regions equal the hand-written tables and skeletons until
  those are generated (Phases 2 and 5).
- [x] Config findings: unknown keys at two depths, `plan`, two errors,
  each required block (Phase 3).
- [x] `Read`'s findings equal the two tiers' together for every corpus
  document (Phase 4).
- [ ] The corpus facts and the fuzz test for each generated type
  package, and the contract tests with no fixture regenerated (Phase 5).
- [x] Severity by version with a test catalogue at `since = 2` (Phase
  6).
- [x] `just ci`, `just parity`, and `just test-consumer` at the end of
  every phase.
- [ ] A walk of a real cluster and an outside consumer's build on the
  last beta (Phase 7).
  deferred - human required: see Phase 7.

<!--docz:testing:end-->

<!--docz:dependencies:start-->
## Dependencies

- DESIGN-0033 merged, with its fourteen questions resolved.
- PR #290, which set which findings are errors, is merged and released
  on v2.
- hclkit v0.2.0. Anything the generator needs that it lacks is a change
  there first; the phases do not wait on one today.
- Phase 5 depends on the trial gate's answer, and Phase 6 does not
  depend on Phase 5.
- Outside consumers of docz's Go packages stay on v2 until v3.0.0.

<!--docz:dependencies:end-->

<!--docz:open-questions:start-->
## Open Questions

Decided before these: this is docz v3, a breaking release cut on a beta
line (maintainer, 2026-12-30).

### 1. Where does the generator live?

- a. **`tools/schemagen/` in the root module, run with `go run`.**
  *(recommendation)* `just test` and the linters cover it with no new
  recipe, and the layer test keeps its imports out of `pkg/`.
- b. A nested module with its own `go.mod`, so hclkit never appears in
  docz's. Cleaner for anyone reading `go.mod`, at the cost of its own
  test and lint recipes, as `test/consumer` has.
- c. `cmd/docz-schemagen/`, a third binary beside `docz` and `docz-api`.

> **Resolved 2026-12-30: (a).**

### 2. Where does a finding's severity come from?

- a. **The catalogue, at the emit site.** *(recommendation)* One source,
  and Phase 6 has to resolve severity from the catalogue anyway.
- b. The literal that is there now, with a test that it equals the
  catalogue's.

> **Resolved 2026-12-30: (a).**

### 3. Do the core's codes become exported constants?

- a. **Yes, generated, beside the six that exist.** *(recommendation)*
  A consumer that matches on `tasks.nested-checkbox` gets a name the
  compiler checks.
- b. No. They stay string literals and the catalogue is the list.

> **Resolved 2026-12-30: (a).**

### 4. What does `Config.Validate` become?

Today it returns warning strings and the first error.

- a. **It returns findings, all of them, and nothing else.**
  *(recommendation)* An error is a finding with that severity, as it is
  for a document. This is the design's section 7, which v3 allows.
- b. It returns findings and still an error for the first one, so a
  caller that only wants "is it usable" has one check.
- c. It stays, and a second method returns findings.

> **Resolved 2026-12-30: (a).**

### 5. How does the CLI check what docz-api requires of a private repository?

The server knows a repository is private. The CLI does not.

- a. **`docz validate --private` checks as the server would for a
  private repository, and without it a missing `access:` is not
  reported.** *(recommendation)*
- b. Always report a missing `access:` as a warning.
- c. Never: that check stays the server's.

> **Resolved 2026-12-30: (b).** A missing scope is always a warning
> from the CLI, with no flag: `--strict` fails on it as on any warning.
> `docs_dir` and `types:`, which the server refuses any repository
> for, are errors.

### 6. What happens to the config warnings on stderr?

- a. **Every other command prints them as today. `docz validate`
  reports them as findings and does not also print the lines.**
  *(recommendation)* Parity pins the other commands' stderr, and
  validate did not exist in v1.2.2.
- b. `docz validate` prints both.
- c. Remove the stderr lines everywhere, with a parity normaliser.

> **Resolved 2026-12-30: (a).**

### 7. What is the switch package, and what does it return?

- a. **`pkg/doccheck`, with one function that returns findings. A
  consumer that wants the typed model calls that type's `Read`.**
  *(recommendation)* A function returning any type's model would need
  an interface or `any`, which the library does not use.
- b. The same package, also returning the model as `any`.
- c. A different name: say which.

> **Resolved 2026-12-30: (a).**

### 8. Does a layout problem carry the finding's code?

- a. **Yes, as an optional `code` field.** *(recommendation)* The reader
  can then link to the code's page. It is additive to both schemas.
- b. No. The code goes at the front of the message.

> **Resolved 2026-12-30: (a).**

### 9. What decides the ADR trial?

- a. **The maintainer, reading the diff, with the measures written
  down: the corpus reporting the same facts, the line counts before and
  after, and how many `Doc` fields needed a hand-written function.**
  *(recommendation)* More than a third of the fields is my signal to
  recommend stopping.
- b. The measures alone, with a fixed threshold and no review.
- c. No gate: convert all six.

> **Resolved 2026-12-30: (a).**

### 10. Are the contract's document parts generated in this plan?

DESIGN-0033 section 4 lists the `Layout*` components of
`api/openapi.yaml` and `api/layout.schema.json` as generated. They
describe the layout model's facts, which a type's schema does not
declare.

- a. **Not in this plan. File it as a follow-up once the types are
  generated and it is clear what the layout could take from the
  schema.** *(recommendation)* This amends section 4.
- b. Yes, as a last task of Phase 5.
- c. Yes, by adding the layout's facts to the schema files first.

> **Resolved 2026-12-30: (b).** Section 4 of DESIGN-0033 stands as written.
>
> **Revised 2027-01-01: (b), by way of (c).** The layout model has a
> schema file of its own, `schema/layout.hcl`, since a type's schema
> declares none of it.

### 11. What is the config key for the version called?

`schema_version` is already the name of the contract version in every
JSON output of the CLI.

- a. **`schema_version` in `.docz.yaml`, reported in the CLI's JSON as
  `document_schema_version`.** *(recommendation)* It is the design's
  word, and the two never sit in one file.
- b. `ruleset`, everywhere.
- c. A block: `schema: { version: 1 }`.

> **Resolved 2026-12-30: (a).**

### 12. Does `docz init` write the version key?

- a. **Yes, at the current version.** *(recommendation)* A new
  repository is then held to the rules of the docz that created it. It
  costs one parity normaliser.
- b. No. Absent means 1 until someone adds it.

> **Resolved 2026-12-30: (a).**

### 13. Do the pages for codes belong in the wiki and the site?

- a. **In the wiki nav under Reference, and excluded from docz-api's
  pages.** *(recommendation)* They are this repository's reference, and
  about seventy generated pages would crowd the site's page list.
- b. In both.
- c. In neither: `docz explain` only.

> **Resolved 2026-12-30: (b).** As one generated file with a section
> per code, `docs/reference/codes.md`, in place of a file per code. The
> wiki and docz-api both serve it. This amends DESIGN-0033's question
> 11.

### 14. How does CI get the hclkit binary for `fmt` and `lint`?

- a. **`go run github.com/donaldgifford/hclkit/cmd/hclkit` at the
  version `go.mod` pins.** *(recommendation)* One version to bump.
- b. A mise tool, pinned separately.
- c. No formatter or lint step; the generator's own decode is the check.

> **Resolved 2026-12-30: (a).**

### 15. How is v3 released?

- a. **One pull request per phase, each a beta, and v3.0.0 after
  Phase 6 from a `major`-labelled pull request.** *(recommendation)*
  It is how v2.0.0 was cut.
- b. v3.0.0 after Phase 4, with Phases 5 and 6 as v3 minors. The
  generated types would then have to match Phase 4's, which gives back
  part of what v3 buys.
- c. One long-lived branch and a single release at the end.

> **Resolved 2026-12-30: (a).**

### 16. How are the packages laid out?

- a. **A general tree at `pkg/core/` (`docparse`, `kinds`, `finding`,
  `check`, `toc`, `docwrite`) and docz's own staying at `pkg/doczcore/`
  (`config`, `document`, `doctemplate`, `index`, `repo`, `validate`).
  The type packages stay at `pkg/<type>`.** *(recommendation)* The
  least churn that still makes the line a directory.
- b. Keep `pkg/doczcore/` as the general tree and move docz's own
  packages to `pkg/docz/`.
- c. Other names: say which.

> **Resolved 2026-12-30: (b).** A new major is the time to make the
> line a directory with the right names: the general tree keeps
> `doczcore`, and what is docz's own says so.

### 17. What happens to v2 while v3 is in beta, and after?

- a. **Fixes only, from `release/v2`, until v3.0.0, and security
  fixes for six months after.** *(recommendation)*
- b. Nothing after the v3 line starts.
- c. Features too, forward-ported.

> **Resolved 2026-12-30: (a).**
<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [DESIGN-0033](../design/0033-a-versioned-schema-per-document-type-and-a-generator.md):
  the design this implements
- [INV-0042](../investigation/0042-docz-validate-as-a-lint-what-it-checks-what-it-misses-and-the.md):
  the investigation behind it
- [PR #290](https://github.com/donaldgifford/docz/pull/290): which
  findings are errors
- [#272](https://github.com/donaldgifford/docz/issues/272): a versioned
  schema for `.docz.yaml`
- [hclkit](https://github.com/donaldgifford/hclkit): the HCL loader
- [DESIGN-0015](../design/0015-structured-regions-and-docz-validate.md):
  the kind catalogue and the three tiers
- [ADR-0001](../adr/0001-pkgdoczcore-as-the-single-public-core-cmd-as-a-thin-cli-shell.md)
  and
  [ADR-0002](../adr/0002-docz-is-an-api-package-whose-first-consumer-is-the-cli.md):
  the freeze this release ends, a package per type, and no registry

<!--docz:references:end-->
