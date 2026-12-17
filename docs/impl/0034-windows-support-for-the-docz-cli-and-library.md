---
id: IMPL-0034
title: "Windows support for the docz CLI and library"
status: Completed
author: Donald Gifford
created: 2026-12-04
---

<!-- markdownlint-disable-file MD024 MD025 MD041 -->

# IMPL-0034: Windows support for the docz CLI and library

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Objective](#objective)
- [Scope](#scope)
  - [In Scope](#in-scope)
  - [Out of Scope](#out-of-scope)
- [Implementation Phases](#implementation-phases)
  - [Phase 1: Measure](#phase-1-measure)
    - [Tasks](#tasks)
    - [Success Criteria](#success-criteria)
    - [Phase 1 results](#phase-1-results)
  - [Phase 2: CRLF in, LF out](#phase-2-crlf-in-lf-out)
    - [Tasks](#tasks-1)
    - [Success Criteria](#success-criteria-1)
    - [Phase 2 results](#phase-2-results)
  - [Phase 3: Forward-slashed paths](#phase-3-forward-slashed-paths)
    - [Tasks](#tasks-2)
    - [Success Criteria](#success-criteria-2)
    - [Phase 3 results](#phase-3-results)
  - [Phase 4: Windows green and enforced](#phase-4-windows-green-and-enforced)
    - [Tasks](#tasks-3)
    - [Success Criteria](#success-criteria-3)
    - [Phase 4 results](#phase-4-results)
  - [Phase 5: The Windows build, the docs, and a beta](#phase-5-the-windows-build-the-docs-and-a-beta)
    - [Tasks](#tasks-4)
    - [Success Criteria](#success-criteria-4)
    - [Phase 5 results](#phase-5-results)
  - [Phase 6: The install check and the minor](#phase-6-the-install-check-and-the-minor)
    - [Tasks](#tasks-5)
    - [Success Criteria](#success-criteria-5)
    - [Phase 6 results](#phase-6-results)
- [File Changes](#file-changes)
- [Testing Plan](#testing-plan)
- [Dependencies](#dependencies)
- [Open Questions](#open-questions)
  - [1. Which label does each phase's pull request carry?](#1-which-label-does-each-phases-pull-request-carry)
  - [2. Where does the install check run?](#2-where-does-the-install-check-run)
  - [3. What if Phase 1 finds a failure DESIGN-0030 does not cover?](#3-what-if-phase-1-finds-a-failure-design-0030-does-not-cover)
  - [4. Is Phase 2 one pull request?](#4-is-phase-2-one-pull-request)
  - [5. What happens to the thirty-odd tests that assert CRLF is refused?](#5-what-happens-to-the-thirty-odd-tests-that-assert-crlf-is-refused)
  - [6. When do the three documents change status?](#6-when-do-the-three-documents-change-status)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:objective:start-->
## Objective

Make the `docz` CLI, the `pkg/` library, and the `docz` and `docz-html`
plugins work on native Windows with no setup, and release a Windows
build. docz reads CRLF and writes LF, every reported path is
forward-slashed, the Go tests run on a Windows runner, and each release
carries `docz` for `windows/amd64` and `windows/arm64`.

**Implements:** DESIGN-0030, from INV-0039

<!--docz:objective:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- `document.NormalizeLineEndings` and its callers in `document`,
  `validate`, `docwrite`, `repo`, `toc`, `index`, `doctemplate`, the
  six type packages, and both exporters.
- The mixed-ending file `docz update` writes today for a CRLF document.
- `repo.RelPath` and every reported path forward-slashed.
- A root `.gitattributes` for docz's own repository.
- A `Test Go (Windows)` job and a PowerShell round trip through a CRLF
  checkout.
- GoReleaser's Windows targets for `docz`, a beta that carries them,
  and an install check on a Windows runner.
- The README, the release header, the `docz` and `docz-html` skills,
  docz-review's README and marketplace entry, and the affected
  `CLAUDE.md` files.
- DESIGN-0005 Decision 7 amended.

<!--docz:in-scope:end-->

<!--docz:out-of-scope:start-->
### Out of Scope

- docz-review on native Windows: nothing under `ui/review/`,
  `plugins/docz-review/hooks/`, or `build-review` changes.
- `docz-api`, docz-site, and the chart on Windows. `./internal/...` is
  not tested there.
- Writing CRLF or preserving a file's endings.
- Converting a file docz has no other reason to write.
- A Windows `arm64` test leg, code signing, an installer, `winget`, and
  Scoop.
- The `just` recipes on Windows.
- A `.gitattributes` in the repositories docz manages.

<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

## Implementation Phases

Each phase builds on the previous one. A phase is complete when all its tasks
are checked off and its success criteria are met.

Each phase is one pull request into `main`. Every pull request runs
`just ci` green before it merges, carries one semver label (question 1
below), and ends with the regenerated `CHANGELOG.md` commit. Those
three are not repeated in each phase's list.

Phases 2 and 3 do not depend on each other and may swap. Phase 4 needs
both.

| Phase | What it delivers | Label |
| ----- | ---------------- | ----- |
| 1 | The Windows job, reporting and not yet enforced | `dont-release` |
| 2 | CRLF in, LF out | `dont-release` |
| 3 | Forward-slashed paths | `dont-release` |
| 4 | The Windows job green and enforced | `dont-release` |
| 5 | The Windows build, the docs, and a beta | `dont-release`, then a hand-cut beta |
| 6 | The install check and the minor | `minor` |

---

<!--docz:phase:start-->
### Phase 1: Measure

A Windows job that runs and reports. Nothing in the library changes, so
its failures are the size of Phases 2 to 4.

<!--docz:tasks:start-->
#### Tasks

- [x] Add a root `.gitattributes` holding `* text=auto eol=lf`. No
  tracked text file contains a carriage return today (checked
  2026-12-04), so the rule rewrites nothing.
- [x] Run `git add --renormalize .` and confirm `git status` is clean.
- [x] Run `go test ./test/archive/...` and fix whatever it says about
  the new tracked file.
- [x] `ci.yml`: add the job `test-go-windows`, named
  `Test Go (Windows)`, on `windows-latest`, with the same `needs` and
  `if` as `test-go`. Steps: checkout, `setup-go` from `go.mod`, then
  `go test ./cmd/... ./pkg/... ./api/...`.
- [x] Mark the job `continue-on-error: true`, with a comment naming
  this document and Phase 4 as where it comes off.
- [x] Confirm the checkout on the runner is LF: add a step that fails
  when `git ls-files --eol` reports any `w/crlf`.
- [x] `pkg/doczcore/repo/document_test.go` and `cmd/inspect_test.go`:
  skip the symlink case when `os.Symlink` fails with a privilege error,
  and only then.
- [x] `pkg/doczcore/config/parity_baseline_test.go`: skip the
  unreadable-file case on `windows`, where `os.Chmod` cannot make one.
- [x] Record the job's failures in the table under "Phase 1 results"
  below: the test, the package, and which of line endings, path
  separator, or something else caused it.
- [x] `.github/CLAUDE.md`: the job, what it leaves out (`internal/`,
  `test/parity`, `test/consumer`, `test/archive`), and why it calls
  `go test` and not `just`.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `Test Go (Windows)` runs on the pull request and on `main`, and a red
  run does not fail the workflow.
- The runner's working tree has no CRLF file.
- Every failing test is listed in this document with a cause.
- `just ci` is green and no existing job's result changed.
- If a failure is caused by something DESIGN-0030 does not cover, it is
  named here and handled by question 3 before Phase 2 starts.

<!--docz:criteria:end-->

#### Phase 1 results

From the job's first run, on pull request #242 on 2026-12-04, with
Phases 2 and 3 already on the branch. Seven tests failed in three
packages; thirty packages passed. None was a line-ending failure, and
every one was the test assuming a host, not the code. The round trip
did not run, because the unit tests failed first.

| Test | Package | Cause | Fixed in |
| ---- | ------- | ----- | -------- |
| `TestInit_CreatesEverything` | `pkg/doczcore/repo` | Path separator: the expected reported paths were built with `filepath.Join` | `dffd932` |
| `TestInit_FiresHooks` | `pkg/doczcore/repo` | The same, through the same helper | `dffd932` |
| `TestExportTemplate_ExplicitDest` | `pkg/doczcore/repo` | Path separator: expected `filepath.Join("out", "adr.md")` | `dffd932` |
| `TestExportTemplate_ExistingDest` | `pkg/doczcore/repo` | The same | `dffd932` |
| `TestPathHelpers/Path` | `pkg/doczcore/repo` | Something else: `/elsewhere/docs` is not an absolute path on Windows, so `Path` joined it under the root, correctly | `dffd932` |
| `TestUnderRoot` | `pkg/wiki` | The same, with `\elsewhere\docs` | `dffd932` |
| `TestParseBytes_ReadsNoFilesystem` | `pkg/doczcore/config` | Something else: the test set `HOME`, and `os.UserHomeDir` reads `USERPROFILE` on Windows | `dffd932` |

<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 2: CRLF in, LF out

DESIGN-0030 part 1. After this phase a CRLF document behaves as its LF
twin on every host, and no writer produces a mixed file.

<!--docz:tasks:start-->
#### Tasks

- [x] `pkg/doczcore/document`: add
  `NormalizeLineEndings(b []byte) []byte`. It returns `b` itself when
  it holds no `\r`, and a new slice with every `\r\n` replaced by `\n`
  otherwise. A lone `\r` is left in place.
- [x] Unit tests: LF, CRLF, mixed, a lone CR, a CR as the last byte,
  empty and nil input; the input is unchanged; the LF case returns the
  same backing array.
- [x] `FuzzNormalizeLineEndings`: the output holds no `\r\n`, and its
  `\n` count equals the input's.
- [x] `document.LoadFrontmatter` returns normalised content, so
  `ScanDocuments`' `DocEntry.Content` is LF. Update both doc comments,
  which say "verbatim" and "raw".
- [x] The six type packages (`rfc`, `adr`, `design`, `impl`,
  `investigation`, `runbook`): `Parse` normalises first and returns
  `ErrUnsupportedLineEndings` only when a `\r` remains.
- [x] `validate.Document` normalises first. `checkFile` reports
  `file.crlf` only for a remaining `\r`, with a message that names a
  bare carriage return.
- [x] `docwrite.SetStatusBytes` and `SetTaskStateBytes` normalise
  first, so their output is the whole document in LF.
- [x] `docwrite.Render` normalises the resolved template, so a CRLF
  override under `docs/templates/` renders an LF document.
- [x] `doctemplate`: normalise what `ResolveIndexHeader` and
  `ResolveSchema` read from disk.
- [x] `repo`: `InsertRegions` and `InsertRegionsIn` normalise in
  place of the refusal in `insertRegionsInDoc`; `ValidateDocument` and
  the README read in `Validate` normalise what they read.
- [x] `toc.UpdateToC` normalises its input. This is the fix for the
  mixed-ending file in DESIGN-0030's Background.
- [x] `index.Splice` normalises an existing README.
- [x] `html.Render` and `confluence.Render` normalise first and keep
  their sentinels for a remaining `\r`.
- [x] `content_sha256` is the hash of the normalised bytes. Confirm
  `repo`'s `ContentSHA256` is computed after the read normalises, and
  say so in its doc comment.
- [x] CRLF twins: in each type package's corpus test, convert every
  fixture to CRLF in memory and assert `Parse` returns a `Doc` equal to
  the LF original's. The same for `validate.Document`, `html.Render`,
  and `confluence.Render` against their existing goldens.
- [x] Writer twins: for `SetStatusBytes`, `SetTaskStateBytes`,
  `UpdateToC`, `index.Splice`, and `InsertRegions`, assert the output
  for the CRLF twin equals the output for the LF original, byte for
  byte.
- [x] `repo.Update` over a CRLF document whose ToC is current: it is
  reported unchanged and the file's bytes are untouched.
- [x] `repo.Update` over a CRLF document whose ToC is stale: the file
  is LF afterwards, with no `\r` anywhere.
- [x] Rewrite the tests that assert a CRLF rejection (about thirty
  files across `pkg/` and `cmd/`) to assert the lone-CR case. The
  `cmd/` tests are not frozen any more; change only the CRLF cases.
- [x] `cmd/status.go`: update `docz status set`'s help text, which
  says exit 2 covers "a file with unsupported line endings".
- [x] Regenerate goldens with `go test ./... -update` and read the
  diff: only messages that named CRLF may change.
- [x] `api/cli/inspect.schema.json` and `validate.schema.json`: say in
  `content` and `content_sha256`'s descriptions that they describe the
  LF document; bump `$version`.
- [x] `just build && just ui gen-review-fixture`, and confirm
  `ui/e2e/fixtures/review-session.json` does not change (its
  documents are LF).
- [x] Amend DESIGN-0005 Decision 7 in place, with a pointer to
  DESIGN-0030.
- [x] Doc comments: `document.ErrUnsupportedLineEndings`,
  `docparse.Markers`' note about the write side, each type package's
  "fails for exactly two things", and `docwrite`'s package doc.
- [x] `pkg/CLAUDE.md` and `pkg/doczcore/CLAUDE.md`: the rule, the
  helper, and what a lone CR still does.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just ci` is green.
- The probe from DESIGN-0030's Background, run with the build: after
  `docz update` on an all-CRLF document with a stale ToC, the file has
  no `\r`; `docz validate` reports nothing about line endings; `docz
  status set` exits 0; `docz export html` writes the page.
- A CRLF document and its LF twin give byte-identical output from
  `docz inspect --format json`, `docz validate --format json`, and
  `docz export html --stdout`.
- `docz validate` on a CRLF document writes nothing: the file's bytes
  are the same before and after.
- A document with a lone `\r` still gets `file.crlf`, and `docz status
  set` on it still exits 2.
- No test asserts that CRLF is refused.
- The Windows job's failures attributed to line endings in Phase 1 are
  gone.
- `go test ./internal/...` is green with no server code changed.

<!--docz:criteria:end-->

#### Phase 2 results

Checked on 2026-12-04, on macOS, against the branch's build.

| Criterion | Result |
| --------- | ------ |
| `just ci` | Every gate but the `ui::` chain is green locally: `lint`, `test`, `test-consumer`, `parity`, `lint-generated`, `validate`, `build`, `license-check`, `api::lint`, `api::test`, `chart::lint`. `ui::install` needs `NPM_TOKEN`, which this checkout does not have, so the frontend chain ran on pull request #242 instead, where the `UI` and `UI e2e` jobs are green. No file under `ui/` changed |
| The Background probe | After `docz update` on an all-CRLF document with a stale ToC the file has no `\r` and equals the LF document's result; `docz validate` reports nothing about line endings; `docz status set` exits 0; `docz export html` writes the page |
| Byte-identical output | `inspect --format json` and `validate --format json` are identical for a CRLF document and its LF twin. `export html --stdout` is identical too once both repositories have the same directory name, which is where the page's site name comes from |
| `docz validate` writes nothing | The CRLF file's SHA-256 is the same before and after `inspect`, `validate`, and `export html`, and after `docz update` when its ToC is current |
| A lone `\r` | Still `file.crlf`, and `docz status set` still exits 2 |
| No test asserts that CRLF is refused | True: each such case now asserts the lone CR, with a CRLF success case beside it |
| The Windows job's line-ending failures | The job first ran with this phase already on the branch, so there is no before to compare. That run had no line-ending failure |
| `go test ./internal/...` | Green, and no file under `internal/` changed |

One thing found on the way, and left alone: `go test ./pkg/rfc -update`
fails about one run in eight, in tests this phase did not touch. Under
`-update` the golden test rewrites the fixtures the corpus tests are
reading in parallel. A second run passes, and a run without `-update`
is not affected.

<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 3: Forward-slashed paths

DESIGN-0030 part 2. On Linux and macOS this phase changes no output.

<!--docz:tasks:start-->
#### Tasks

- [x] `repo.RelPath` returns `filepath.ToSlash` of the relative path.
  A path outside the root is still returned unchanged.
- [x] Unit test `RelPath` with inputs built by `filepath.Join`, so the
  Windows job runs the conversion and Linux the no-op. Add one case
  with a literal backslash-separated relative path that runs only on
  `windows`.
- [x] Read every `RelPath` caller in `pkg/doczcore/repo` (about
  twenty-five sites) and confirm none passes the result to the
  filesystem without going through `Repo.Path`.
- [x] Find paths the library reports without `RelPath`:
  `pkg/wiki`'s `InitReport` and `NavReport`, and the two exporters'
  reports. Convert any that are repo-relative and host-separated, and
  list in this document any left as they are, with the reason.
- [x] Remove the `filepath.ToSlash` calls around `RelPath` in
  `cmd/create.go` and `cmd/inspect.go`. Leave the two in
  `cmd/export_html.go`, which convert the `--out` directory.
- [x] `cmd/cli_contract_test.go`: assert no `path`, `dir`, or `out`
  value in any governed output contains a backslash.
- [x] `repo`'s package documentation and the `Entry.Path`,
  `DocFindings.Path`, `WriteError.Path`, and `PathError.Path` comments:
  "repo-relative, forward-slashed on every host".
- [x] `api/cli/*.schema.json`: the same words in each `path`
  description; bump each changed file's `$version`.
- [x] `just ui gen-cli-check` is green after the schema edits.
- [x] `pkg/doczcore/CLAUDE.md` and `cmd/CLAUDE.md`: the rule, and that
  an argument is accepted in either spelling.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `just ci` is green, and no golden under `cmd/testdata` or
  `test/parity` changed.
- `just parity` is green: the v1.2.2 goldens still replay.
- On the Windows job, the failures Phase 1 attributed to the path
  separator are gone.
- `grep -rn ToSlash cmd/` shows only `export_html.go` and `export.go`.
- Every path the library reports is either forward-slashed or listed
  in this document as a deliberate exception.

<!--docz:criteria:end-->

#### Phase 3 results

The caller audit (2026-12-04): all twenty-five `RelPath` sites in
`pkg/doczcore/repo` use the result for a report field, an error, or a
hook event. Every filesystem call beside them takes the absolute path
the result was computed from. `validate.Options.Filename` receives the
relative path and takes `filepath.Base` of it, which reads either
separator on Windows.

Nothing outside `repo` needed converting. `pkg/wiki`'s `NavEntry.Path`
and both exporters' `Source` and page paths were already
forward-slashed.

Paths the library reports that are left as they are:

| Path | Form | Why |
| ---- | ---- | --- |
| A path outside the repository root, from `RelPath` | absolute, the host's spelling | There is no repo-relative form of it (DESIGN-0030 part 2.1) |
| `repo.PathError.Path` | the caller's argument, as given | The error says the repository does not own the path, so it names what was asked for. Its comment says so rather than "repo-relative" |
| `wiki.InitReport.MkDocsPath` and `IndexPath`, `wiki.NavReport.Path` | absolute, the host's spelling | They are the paths the write used, with the root joined on. `docz wiki` prints them as given, which the v1.2.2 goldens pin |
| `repo.TypeReport.ToC`'s file paths and `TypeReport.Index.Path` | absolute, the host's spelling | They are `toc`'s and `index`'s own reports, passed through verbatim. A consumer calls `Repo.RelPath` on them, as `cmd/create.go` does |
| `repo.CreateResult.FilePath` | absolute, the host's spelling | `docwrite.Create`'s result, the path it wrote. `cmd/create.go` reports `RelPath` of it |
| `html.Report.Out` | absolute, the host's spelling | The output directory as the run resolved it, which may be outside the root. `cmd/export_html.go` makes it relative and forward-slashed for the JSON report |

The criteria, checked on 2026-12-04, on macOS, against the branch's
build:

| Criterion | Result |
| --------- | ------ |
| `just ci` | Every gate but the `ui::` chain is green locally: `lint`, `test`, `test-consumer`, `parity`, `lint-generated`, `validate`, `build`, `api::lint`, `api::test`, `chart::lint`. The `ui::` chain ran on pull request #242, as in Phase 2, and is green there; `just ui gen-cli-check` also runs locally without `ui/node_modules` and is green after the schema edits |
| No golden changed | `git diff --stat` over `cmd/testdata` and `test/parity` for this phase's commits prints nothing |
| `just parity` | Green |
| The Windows job's path-separator failures | The job first ran with this phase already on the branch. Its four path-separator failures were tests still expecting `filepath.Join` spellings, fixed in `dffd932`; the code reported forward slashes |
| `grep -rn ToSlash cmd/` | Two lines, both in `export_html.go`. `export.go` has none |
| Every reported path is forward-slashed or listed | The table above |

`$version` moved to 1.1 for `create` and `review` and to 1.2 for
`export-html`. `inspect` (1.2) and `validate` (1.1) were bumped in
Phase 2 and have not been released since, so they keep those numbers.
`list` reports a file name and no path, and did not change.

<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 4: Windows green and enforced

DESIGN-0030 part 3. What Phases 2 and 3 did not fix is fixed here, and
the round trip proves the case a user meets.

<!--docz:tasks:start-->
#### Tasks

- [x] Fix each remaining failure from the Phase 1 table, in the test
  when the test assumed a host and in the code when the code did.
  Mark each row with the commit that fixed it.
- [x] A test skipped on Windows carries a comment saying why, and is
  listed in this document. None is skipped to make the job pass.
- [x] Add `test/windows/roundtrip.ps1`, following DESIGN-0030 part
  3.3: build `docz.exe`; `git init` a temporary directory with
  `core.autocrlf=true`; `docz init`; `docz create rfc "Probe"`;
  commit; delete `docs/` and check it out again.
- [x] The script asserts the checkout is CRLF before it goes on, so a
  runner that stops converting cannot make it pass by accident.
- [x] The script then runs `docz validate --strict`, `docz status set
  rfc RFC-0001 Proposed`, `docz update`, `docz inspect RFC-0001
  --format json`, and `docz export html RFC-0001`, failing on the
  first non-zero exit.
- [x] The script fails when a JSON `path` contains a backslash, and
  when `git diff --stat` shows more than the status line and the ToC.
- [x] `ci.yml`: run the script as a `pwsh` step after the unit tests.
- [x] Add `test/windows/**` to the `go` path filter.
- [x] Remove `continue-on-error` from the job.
- [x] `test/CLAUDE.md`: the script, what it proves that the unit
  tests do not, and how to run it on a Windows machine.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `Test Go (Windows)` is green on the pull request with no
  `continue-on-error`.
- The round trip is green, and its log shows the CRLF assertion
  passing before any docz command runs.
- Every row in the Phase 1 table is marked fixed or is a documented
  skip.
- `just ci` is green.

<!--docz:criteria:end-->

#### Phase 4 results

Checked on 2026-12-04, on macOS and then on pull request #242's
Windows job.

Tests that skip on Windows, each with a comment at the skip saying why:

| Test | Skips when | Why |
| ---- | ---------- | --- |
| `TestInspect_RefusesWhatItDoesNotOwn`, the symlink case (`cmd`) | `os.Symlink` fails with `ERROR_PRIVILEGE_NOT_HELD` | A process without the symlink privilege cannot make the link the case is about. Any other failure fails the test |
| The symlink case in `pkg/doczcore/repo/document_test.go` | the same | the same |
| `TestLoad_UnreadableRepoConfigReturnsError` (`pkg/doczcore/config`) | `GOOS` is `windows` | A file mode holds only the read-only bit there, so nothing makes a file unreadable to its owner |

Fixing the Phase 1 table added no skip.

The round trip differs from the task list in two places, both found by
running it:

- A new RFC is not clean under `docz validate --strict` on any host:
  its empty alternatives section is `rfc.alternatives.empty`, a
  warning. The script writes one alternative over the template's
  placeholder and runs `docz update` before the commit, so the
  committed document is clean and `--strict` after the checkout is
  about the checkout.
- The diff it accepts is exact: one line in the RFC (the status) and
  one in `docs/rfc/README.md` (the index row). The ToC is current when
  the document is committed, so it is not in the diff. It reads
  `git diff --numstat`, because `git status --porcelain` lists a file
  whose endings alone changed.

It also fails when the RFC still holds a carriage return after docz
wrote it, and checks `docz create --format json` for a backslash as
well as `docz inspect`.

The `go` path filter needed no edit: its `test/**` entry covers
`test/windows/**`.

| Criterion | Result |
| --------- | ------ |
| `Test Go (Windows)` green with no `continue-on-error` | Green on #242's second run with the line still in place; the line is removed in the commit after, and that run is the one to read |
| The round trip is green, and logs the CRLF assertion first | Green under PowerShell 7.4 in a Linux container, against a Linux build, where git converts the same way: `ok: all 6 files under docs/ are checked out CRLF` is logged before the first command on the checkout. On Windows, in #242's second run: green, with `ok: all 6 files under docs/ are checked out CRLF` logged before the first command on the checkout |
| Every Phase 1 row is fixed or a documented skip | All seven rows are fixed in `dffd932`; none is a skip |
| `just ci` | As Phase 3: every gate but the `ui::` chain is green locally. `actionlint` passes on `ci.yml` |

<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 5: The Windows build, the docs, and a beta

DESIGN-0030 parts 4 and 5. The pull request is `dont-release`; the
beta is cut by hand from its merge commit.

<!--docz:tasks:start-->
#### Tasks

- [x] `.goreleaser.yml`: add `windows` to the `docz` build's `goos`.
  Leave `docz-api`'s alone.
- [x] `.goreleaser.yml`: add `format_overrides` to the `default`
  archive so `goos: windows` is a `zip`.
- [x] Run `goreleaser release --snapshot --clean --skip=sign,publish`
  locally and confirm `dist/` holds `docz_windows_amd64.zip` and
  `docz_windows_arm64.zip`, each with `docz.exe` and nothing else, and
  that `checksums.txt` lists both.
- [x] Confirm the `sboms` step writes an SPDX file for each zip.
- [x] `.goreleaser.yml` release header: a Windows block (unzip, put
  `docz.exe` on `PATH`), and a line that docz-review has no Windows
  build and runs under WSL.
- [x] `README.md`: a Windows install section with the `mise` line and
  the manual steps, the SmartScreen note, and docz-review as WSL-only.
- [x] `plugins/docz` skills: the install wording, and `~/.docz.yaml`
  described as "`.docz.yaml` in your home directory". Bump
  `plugin.json` from 2.1.0.
- [x] `plugins/docz-html` skill: add
  `PowerShell(docz export html *)` and `PowerShell(docz validate *)`
  to `allowed-tools`; name `start` beside `open` for opening the page.
  Bump `plugin.json` from 0.3.1.
- [x] `plugins/docz-review/README.md` and its entry in
  `.claude-plugin/marketplace.json`: native Windows is not supported;
  run Claude Code, docz, and docz-review inside WSL; set `BROWSER` or
  `DOCZ_REVIEW_BROWSER` there. Bump `plugin.json` from 0.2.0. The
  hooks do not change.
- [x] Run `just plugin-eval docz-html` locally after the skill edit
  and record the result here.
- [x] `plugins/CLAUDE.md` and `.github/CLAUDE.md`: the Windows
  targets, and that docz-review's `extra_files` stay Linux and macOS.
- [x] Bump `charts/docz/Chart.yaml`'s `version` and `appVersion` to
  the beta, per the beta rule.
- [x] After the merge, cut the beta with `just release
  v<next>-beta.1` from the merge commit, and confirm the GitHub
  release lists both Windows zips.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- The `Build` job's `goreleaser build --snapshot` builds
  `windows/amd64` and `windows/arm64` on the pull request.
- The beta's release page has `docz_windows_amd64.zip` and
  `docz_windows_arm64.zip`, both in `checksums.txt`, and no
  `docz-api` or docz-review Windows asset.
- `prerelease.yml` is green end to end for the beta tag.
- The `plugin` job is green with the three version bumps.
- The README's Windows section names no step that has not been run by
  the Windows job or by Phase 6's install check.

<!--docz:criteria:end-->

#### Phase 5 results

Checked on 2026-12-04, on macOS.

`goreleaser release --snapshot --clean --skip=sign,publish` (GoReleaser
2.14.3) wrote `docz_windows_amd64.zip` and `docz_windows_arm64.zip`.
Each holds `docz.exe` and nothing else, both are in `checksums.txt`,
and syft wrote an SPDX 2.3 document beside each. No `docz-api` Windows
archive was built.

Plugin versions: `docz` 2.1.0 to 2.2.0, `docz-html` 0.3.1 to 0.3.2,
`docz-review` 0.2.0 to 0.2.1. The next docz release is `v2.8.0`, so the
beta is `v2.8.0-beta.1` and `charts/docz` carries `1.6.0-beta.1` with
`appVersion` `2.8.0-beta.1`.

| Criterion | Result |
| --------- | ------ |
| The `Build` job builds `windows/amd64` and `windows/arm64` | Both are built by the `Build` job on pull request #242 (`docz_windows_amd64_v1`, `docz_windows_arm64_v8.0`), and by the local snapshot |
| The beta's release page has both zips and no `docz-api` or docz-review Windows asset | `v2.8.0-beta.1`, cut from `820443a` on 2026-12-06, has `docz_windows_amd64.zip` and `docz_windows_arm64.zip`, each with an SPDX file, all four in `checksums.txt`, and no other Windows asset |
| `prerelease.yml` is green for the beta tag | Green: [run 47658822007](https://github.com/donaldgifford/docz/actions/runs/47658822007) |
| The `plugin` job is green with the three bumps | Locally the three manifests and the marketplace parse, and `bun test plugins/docz-review/tests/` passes (13 tests). The `Plugin` job is green on pull request #242 |
| `just plugin-eval docz-html` | Run on 2026-12-04 against plugin 0.3.2: eight cases, three runs each with the plugin and three without (48 runs). With the plugin six cases scored 1.00, `ctx-001` 0.89 and `exp-001` 0.92; the mean gain over no plugin was +0.17. **The recipe exited 1**, because those two cases each had one run below 1.00: in `ctx-001` the judge split on `html-is-generated` (one pass, two fails), and in `exp-001` the page was missing after one run that had validated first and reported the path. A run without the plugin missed the same page. Whether either predates the skill edit is not known: no earlier score is recorded to compare with, and it was not looked into |
| The README names no step that has not been run | Its `mise` line and its zip steps are both what `verify-windows-install.yml` runs (Phase 6), and both passed on the beta |

<!--docz:phase:end-->

---

<!--docz:phase:start-->
### Phase 6: The install check and the minor

The one thing that needs a published release is checked against the
beta, and then the release is cut.

<!--docz:tasks:start-->
#### Tasks

- [x] Add a `verify-windows-install` job to `prerelease.yml` and
  `release.yml`, on `windows-latest`, after the job that publishes the
  release (question 2). It installs `mise`, runs
  `mise use -g github:donaldgifford/docz@<tag>`, and fails unless
  `docz version` prints the tag's version.
- [x] The job also runs `docz init` and `docz create rfc "Probe"` in
  a temporary directory, so the installed binary is shown to run and
  not only to exist.
- [x] Run the job against the Phase 5 beta with `workflow_dispatch`
  or a second beta, and record the run here.
- [ ] If `mise` does not match the asset, change the archive's
  `name_template` or format, cut another beta, and run again. Record
  what `mise` wanted.
  Not needed: `mise` matched `docz_windows_amd64.zip` as it is named.
- [x] Bump `charts/docz/Chart.yaml` to the release version.
- [x] Label the pull request `minor`.
- [x] After the release: confirm the release page has both Windows
  zips and that `verify-windows-install` passed on the release tag.
  Done on 2026-12-15, after a fix to the check; see the results.
- [x] Copy the three plugins into `donaldgifford/claude-skills`, in a
  pull request there.
  Done on 2026-12-17 in two pull requests there: #175 resynced `docz`
  and `docz-review` (claude-skills `v3.6.0`), and #176 added
  `docz-html`, which had never been copied before.
- [x] Set INV-0039 to `Concluded`, DESIGN-0030 to `Implemented`, and
  this document to `Completed`, in a follow-up pull request.
  Done on 2026-12-15. INV-0039 was `Concluded` already.

<!--docz:tasks:end-->

<!--docz:criteria:start-->
#### Success Criteria

- `verify-windows-install` is green on the beta and on the release.
- The minor is published with both Windows zips.
- `mise use github:donaldgifford/docz@latest` on a Windows runner
  installs the release and `docz version` prints it.
- The three statuses are flipped and `just validate` is green.

<!--docz:criteria:end-->

#### Phase 6 results

Written on 2026-12-04, and run against the beta on 2026-12-06.

The job's first run was on `v2.8.0-beta.1`, called by `prerelease.yml`
([run 47658822007](https://github.com/donaldgifford/docz/actions/runs/47658822007)), and it passed.
`mise use -g github:donaldgifford/docz@2.8.0-beta.1` chose
`docz_windows_amd64.zip` by its name, with no asset pattern, and
`docz version` printed `docz 2.8.0-beta.1 (commit: 820443a4)`.
`docz init` and `docz create rfc "Probe"` ran, and the zip downloaded
by hand held `docz.exe` alone and printed the same line. The archive's
`name_template` stays as it is.

The release pull request sets `charts/docz` to `1.6.0` and `2.8.0` and
carries `minor`.

The check is one reusable workflow, `verify-windows-install.yml`, that
`prerelease.yml` and `release.yml` each call after their `release` job,
and that `workflow_dispatch` runs against any tag. A job in each file
would have been the same forty lines twice. It installs the tag with
`mise use -g github:donaldgifford/docz@<version>`, holds `docz version`
to `docz <version> (commit: ...)`, and runs `docz init` and
`docz create rfc "Probe"`.

It does one thing the task list does not ask for: it downloads
`docz_windows_amd64.zip` with `gh release download`, unzips it, checks
it holds `docz.exe` alone, and holds that binary's version line too.
That is the README's manual path, and Phase 5's last criterion wants
every step the README names to have been run.

`actionlint` passes on the three workflows.

**The release, 2026-12-15.** Pull request #252 merged as `d936d7ff` and
`release.yml` cut `v2.8.0`, which is the latest release and carries
`docz_windows_amd64.zip` and `docz_windows_arm64.zip`, each with its
SBOM.

The install check **failed on the tag**
([run 49613190464](https://github.com/donaldgifford/docz/actions/runs/49613190464)),
and a second run by hand failed the same way. The fault was in the
check and not in docz: the `windows-latest` image no longer carries
`unzip`, which `jdx/mise-action@v4` uses to unpack mise, so the job
stopped at `Set up mise` before it installed anything. `mise-action`
v5 unpacks with `Expand-Archive`. With the workflow on `@v5`, run by
`workflow_dispatch` from the fix's branch against `v2.8.0`
([run 49615537910](https://github.com/donaldgifford/docz/actions/runs/49615537910)),
every step passed: mise chose `docz_windows_amd64.zip`, and
`docz version` printed `docz 2.8.0 (commit: d936d7ff)` from the mise
install and from the zip.

The other workflows still pin `mise-action@v4`. They run on Linux,
where the action does not use `unzip`.

| Criterion | Result |
| --------- | ------ |
| `verify-windows-install` is green on the beta and on the release | Green on the beta. On the release: red in `release.yml`'s own run, from the check's `mise-action@v4`; green by hand against `v2.8.0` with `@v5` |
| The minor is published with both Windows zips | Met: `v2.8.0`, 2026-12-15 |
| `mise use` on a Windows runner installs the release | It installs `2.8.0`, pinned to its version. `@latest` itself was not run; `v2.8.0` is the release GitHub marks latest |
| The three statuses are flipped and `just validate` is green | Met on 2026-12-15 |

<!--docz:phase:end-->

---

<!--docz:file-changes:start-->
## File Changes

| File | Action | Description |
| ---- | ------ | ----------- |
| `.gitattributes` | Create | `* text=auto eol=lf` for docz's own checkout |
| `.github/workflows/ci.yml` | Modify | `Test Go (Windows)`; `test/windows/**` in the `go` filter |
| `.github/workflows/prerelease.yml`, `release.yml` | Modify | `verify-windows-install` |
| `test/windows/roundtrip.ps1` | Create | the CRLF checkout round trip |
| `pkg/doczcore/document/document.go` | Modify | `NormalizeLineEndings`; `LoadFrontmatter` |
| `pkg/doczcore/document/*_test.go` | Modify | the helper's tests and fuzz target |
| `pkg/{rfc,adr,design,impl,investigation,runbook}/parse.go` | Modify | normalise before parsing |
| `pkg/doczcore/validate/{document,file}.go` | Modify | normalise; `file.crlf` for a lone CR |
| `pkg/doczcore/docwrite/{status,checktask,create}.go` | Modify | normalise; LF output |
| `pkg/doczcore/doctemplate/template.go` | Modify | normalise overrides read from disk |
| `pkg/doczcore/toc/toc.go` | Modify | normalise; no mixed file |
| `pkg/doczcore/index/index.go` | Modify | normalise an existing README |
| `pkg/doczcore/repo/{regions,validate}.go` | Modify | normalise reads; drop the refusal |
| `pkg/doczcore/repo/repo.go` | Modify | `RelPath` forward-slashed |
| `pkg/export/html/render.go`, `pkg/export/confluence/render.go` | Modify | normalise before rendering |
| `cmd/create.go`, `cmd/inspect.go` | Modify | remove the redundant `ToSlash` |
| `cmd/status.go` | Modify | help text |
| `cmd/cli_contract_test.go` | Modify | no backslash in a path |
| `api/cli/*.schema.json` | Modify | descriptions; `$version` |
| `.goreleaser.yml` | Modify | Windows targets, zip, release header |
| `README.md` | Modify | Windows install; docz-review under WSL |
| `plugins/docz/**`, `plugins/docz-html/**` | Modify | wording, `allowed-tools`, versions |
| `plugins/docz-review/README.md`, `.claude-plugin/marketplace.json` | Modify | not on native Windows |
| `charts/docz/Chart.yaml` | Modify | version bumps for the beta and the release |
| `docs/design/0005-status-set-cli-primitive.md` | Modify | Decision 7 amended |
| `pkg/CLAUDE.md`, `pkg/doczcore/CLAUDE.md`, `cmd/CLAUDE.md`, `test/CLAUDE.md`, `plugins/CLAUDE.md`, `.github/CLAUDE.md` | Modify | the two rules and the job |

<!--docz:file-changes:end-->

<!--docz:testing:start-->
## Testing Plan

- [x] `NormalizeLineEndings`: table-driven unit tests and a fuzz
  target.
- [x] A CRLF twin, generated in the test, for every fixture in the six
  type packages, `validate`, and both exporters.
- [x] A CRLF-in, LF-out equality test for every writer.
- [x] No write for a CRLF document with nothing to change.
- [x] A lone CR still fails at every entry point that failed before.
- [x] `RelPath` tested through `filepath.Join`, on both hosts.
- [x] The CLI contract test: no backslash in a governed path.
- [x] `go test ./cmd/... ./pkg/... ./api/...` on `windows-latest`.
- [x] The PowerShell round trip through a real CRLF checkout.
- [x] `goreleaser build --snapshot` for both Windows targets on every
  Go pull request.
- [x] `mise` installing a published release on a Windows runner.
- [x] `just parity` unchanged: the v1.2.2 goldens still replay.

<!--docz:testing:end-->

<!--docz:dependencies:start-->
## Dependencies

- DESIGN-0030 approved. Its seven questions are resolved.
- GitHub-hosted `windows-latest` runners, which the repository's
  Actions plan already includes.
- `mise`'s GitHub backend on Windows, first exercised in Phase 6.
- No new Go module, and no Go version change.
- Nothing here waits on DESIGN-0029 (projects) or DESIGN-0027 (docz
  view). If either lands first and adds a path to a report, Phase 3's
  rule applies to it.

<!--docz:dependencies:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. Which label does each phase's pull request carry?

- **a. `dont-release` on Phases 1 to 5, a hand-cut beta after Phase 5,
  and `minor` on Phase 6.** *(recommendation)* One release carries the
  whole change, and the beta exists to try the one thing a pull
  request cannot.
- b. `patch` on Phase 2 as well. The mixed-ending file `docz update`
  writes is a bug on every host today, and this ships its fix without
  waiting for the Windows build.
- c. `minor` on Phase 5 with no beta, and Phase 6 becomes a `patch`
  if `mise` needs a different asset name.
- d. Other.

> **Resolved 2026-12-04: (a).** `dont-release` on Phases 1 to 5, a hand-cut beta after
> Phase 5, and `minor` on Phase 6.

### 2. Where does the install check run?

- **a. A `verify-windows-install` job in `prerelease.yml` and
  `release.yml`, after the release is published.** *(recommendation)*
  It tests the tag that was just cut, runs only when there is a
  release, and a failure is tied to that release.
- b. A step in `ci.yml`'s Windows job that installs the latest
  release. It runs on every pull request, tests a release the pull
  request did not make, and fails when GitHub's API is slow.
- c. A scheduled workflow, weekly, against `latest`.
- d. Other.

> **Resolved 2026-12-04: (a).** A `verify-windows-install` job in `prerelease.yml` and
> `release.yml`.

### 3. What if Phase 1 finds a failure DESIGN-0030 does not cover?

- **a. A small one is fixed in Phase 4 and listed there; one that
  needs a new rule stops the work until DESIGN-0030 is amended.**
  *(recommendation)* "Small" means the fix is in a test, or is a
  host-specific call replaced with its portable form.
- b. Everything is fixed in Phase 4 and the design is amended
  afterwards to match.
- c. Any uncovered failure stops the work.
- d. Other.

> **Resolved 2026-12-04: (a).** A small failure is fixed in Phase 4; one that needs a new
> rule waits for DESIGN-0030 to be amended.

### 4. Is Phase 2 one pull request?

- **a. Yes.** *(recommendation)* The readers and writers change
  together: a `Parse` that accepts CRLF beside a writer that refuses
  it is a worse state than either. It is large, and most of it is
  tests.
- b. Two: readers and the helper first, then writers and the two
  splices. Each is easier to review, and `main` sits between them with
  a document that validates and cannot have its status set.
- c. Other.

> **Resolved 2026-12-04: (a).** Phase 2 is one pull request.

### 5. What happens to the thirty-odd tests that assert CRLF is refused?

- **a. Each becomes a lone-CR test, and a CRLF case is added beside it
  asserting success.** *(recommendation)* The lone-CR path keeps its
  coverage and nothing is deleted.
- b. They are deleted, and the new twin tests are the coverage.
- c. Other.

> **Resolved 2026-12-04: (a).** Each becomes a lone-CR test with a CRLF success case beside
> it.

### 6. When do the three documents change status?

- **a. INV-0039 is Concluded and DESIGN-0030 Approved in the pull
  request that adds these documents; this document goes In Progress
  with Phase 1; DESIGN-0030 goes Implemented and this one Completed
  after the minor.** *(recommendation)*
- b. Everything stays as it is until the minor, then all three flip
  at once.
- c. Other.

> **Resolved 2026-12-04: (a).** INV-0039 is Concluded and DESIGN-0030 Approved with these
> documents; the rest follow the phases.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [DESIGN-0030](../design/0030-windows-support-for-the-docz-cli-and-library.md):
  the design this implements
- [INV-0039](../investigation/0039-windows-support-for-the-client-side.md):
  the findings and the first four decisions
- [DESIGN-0005](../design/0005-status-set-cli-primitive.md): Decision
  7, amended in Phase 2
- [`.github/CLAUDE.md`](../../.github/CLAUDE.md): path filters, betas,
  and releases by label
- [`.goreleaser.yml`](../../.goreleaser.yml)
- [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml)
- [`pkg/doczcore/document/document.go`](../../pkg/doczcore/document/document.go)
- [`pkg/doczcore/repo/repo.go`](../../pkg/doczcore/repo/repo.go)
- [`api/cli/`](../../api/cli/): the CLI's JSON contract

<!--docz:references:end-->
