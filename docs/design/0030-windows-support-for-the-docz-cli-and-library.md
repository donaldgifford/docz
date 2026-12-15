---
id: DESIGN-0030
title: "Windows support for the docz CLI and library"
status: Implemented
author: Donald Gifford
created: 2026-12-03
---

<!-- markdownlint-disable-file MD025 MD041 -->

# DESIGN-0030: Windows support for the docz CLI and library

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Overview](#overview)
- [Goals and Non-Goals](#goals-and-non-goals)
  - [Goals](#goals)
  - [Non-Goals](#non-goals)
- [Background](#background)
- [Detailed Design](#detailed-design)
  - [1. Line endings: CRLF in, LF through, LF out](#1-line-endings-crlf-in-lf-through-lf-out)
    - [1.1 The rule](#11-the-rule)
    - [1.2 The helper](#12-the-helper)
    - [1.3 Where it is called](#13-where-it-is-called)
    - [1.4 A lone carriage return](#14-a-lone-carriage-return)
    - [1.5 Content and its hash](#15-content-and-its-hash)
    - [1.6 What else is read](#16-what-else-is-read)
    - [1.7 Documentation that changes with it](#17-documentation-that-changes-with-it)
  - [2. Paths: one separator in everything docz reports](#2-paths-one-separator-in-everything-docz-reports)
    - [2.1 The rule](#21-the-rule)
    - [2.2 Paths coming in](#22-paths-coming-in)
    - [2.3 Text output on Windows](#23-text-output-on-windows)
    - [2.4 The contract](#24-the-contract)
  - [3. The Windows test job](#3-the-windows-test-job)
    - [3.1 docz's own checkout](#31-doczs-own-checkout)
    - [3.2 The job](#32-the-job)
    - [3.3 The round trip](#33-the-round-trip)
    - [3.4 Tests that need a guard](#34-tests-that-need-a-guard)
  - [4. The release](#4-the-release)
    - [4.1 GoReleaser](#41-goreleaser)
    - [4.2 Install](#42-install)
    - [4.3 Version](#43-version)
  - [5. Plugins and documentation](#5-plugins-and-documentation)
- [API / Interface Changes](#api--interface-changes)
  - [Library (pkg/)](#library-pkg)
  - [CLI](#cli)
  - [Contract (api/cli/)](#contract-apicli)
  - [Configuration](#configuration)
- [Data Model](#data-model)
- [Testing Strategy](#testing-strategy)
- [Migration / Rollout Plan](#migration--rollout-plan)
- [Open Questions](#open-questions)
  - [1. Where does the line-ending helper live?](#1-where-does-the-line-ending-helper-live)
  - [2. What do content and content_sha256 describe?](#2-what-do-content-and-content_sha256-describe)
  - [3. What is a lone carriage return called?](#3-what-is-a-lone-carriage-return-called)
  - [4. Should docz ever convert a file it has no other reason to write?](#4-should-docz-ever-convert-a-file-it-has-no-other-reason-to-write)
  - [5. How is the Windows install verified before the minor?](#5-how-is-the-windows-install-verified-before-the-minor)
  - [6. When does the Windows job run?](#6-when-does-the-windows-job-run)
  - [7. Does the docz-review plugin refuse to load on native Windows?](#7-does-the-docz-review-plugin-refuse-to-load-on-native-windows)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:overview:start-->
## Overview

docz has never been built, tested, or released for Windows. This design
makes the `docz` CLI, the `pkg/` library, and the `docz` and `docz-html`
plugins work on native Windows with no setup: docz reads CRLF documents
and writes LF, every path it reports is forward-slashed, the Go tests
run on a Windows runner, and each release carries a Windows build.
docz-review stays off native Windows and is documented as WSL-only.

<!--docz:overview:end-->

## Goals and Non-Goals

<!--docz:goals:start-->
### Goals

- A person who installs docz on Windows and clones a repository with
  Git for Windows' defaults can run every `docz` command without
  touching `.gitattributes` or `core.autocrlf`.
- A document with CRLF line endings gives the same facts, findings, and
  exports as the same document with LF.
- docz never writes a file with two kinds of line ending. Today it can
  (Background).
- A path in docz's JSON, in a library report, or in a hook event is the
  same string on every host.
- The Go tests for `cmd/`, `pkg/`, and `api/` run on Windows in CI.
- Each release has `docz` for `windows/amd64` and `windows/arm64`,
  installable with `mise` or by unzipping.
- The `docz` and `docz-html` skills work whether Claude Code runs their
  commands through Bash or PowerShell.

<!--docz:goals:end-->

<!--docz:non-goals:start-->
### Non-Goals

- docz-review on native Windows: the binary, its hooks, and its build
  (INV-0039, question 2). Nothing under `ui/review/` or
  `plugins/docz-review/hooks/` changes.
- Writing CRLF, or preserving a file's line endings on a write.
- docz-api, docz-site, and the chart on Windows.
- Developing docz on Windows. The `just` recipes stay bash.
- Code signing, an installer, or a `winget` or Scoop manifest.
- Changing what `.docz.yaml` accepts. Its path rules are already
  host-independent.

<!--docz:non-goals:end-->

<!--docz:background:start-->
## Background

INV-0039 asked whether docz's client side works on Windows and found
that nothing can be installed there, that the CLI is close, and that
docz-review is not. Its four questions are answered: CRLF is read and
LF is written; the CLI, the library, and the two skill plugins are
supported; both architectures are released; and paths are
forward-slashed in the library.

What the investigation established, and this design builds on:

- `./cmd/docz` cross-compiles for `windows/amd64` and `windows/arm64`,
  and `go vet` passes over `cmd/` and `pkg/` with `GOOS=windows`.
- `cmd/` and `pkg/` reach the operating system through `os/exec` (git),
  `os.Interrupt`, and `os.UserHomeDir` only.
- Eleven entry points reject any carriage return (DESIGN-0005
  Decision 7), and Git for Windows checks text out with CRLF by
  default.
- `repo.RelPath` returns the host's separator, so `validate` and
  `status set` would print backslashes in JSON where `create`,
  `inspect`, and `export html` print forward slashes.
- Every CI job is `ubuntu-latest`.

One thing found while writing this design, run against docz 2.6.2 on
macOS with a document converted to CRLF:

```text
before:        85 of 85 lines end in CRLF
docz update    exit 0
after:         72 of 86 lines end in CRLF
docz validate  file.crlf "…status, task, and ToC updates would be
               refused"
```

`docz update` is not refused. The ToC and index splices have no
carriage-return check, so they write LF lines into a CRLF file and
leave it with both endings, which is the outcome Decision 7 exists to
prevent. The rule is enforced by some writers and not others. This
design replaces it with one that every reader and writer shares.

<!--docz:background:end-->

<!--docz:detailed-design:start-->
## Detailed Design

Five parts: line endings, paths, the Windows test job, the release,
and the plugins and documentation. The first two are library changes;
the rest are configuration and prose.

### 1. Line endings: CRLF in, LF through, LF out

#### 1.1 The rule

Document bytes are converted once, where they enter docz, and every
layer below sees LF only.

```mermaid
flowchart TD
    disk[("file on disk<br/>LF or CRLF")]
    api["bytes from a caller<br/>(docz-api, a library consumer)"]
    norm["document.NormalizeLineEndings<br/>CRLF to LF, on a copy"]
    lone{"a CR is left?"}
    err["ErrUnsupportedLineEndings<br/>file.crlf finding"]
    core["parse, validate, inspect, export<br/>LF only, line numbers unchanged"]
    write{"docz has a<br/>change to write?"}
    out[("file on disk<br/>LF")]
    keep[("file untouched")]

    disk --> norm
    api --> norm
    norm --> lone
    lone -- yes --> err
    lone -- no --> core
    core --> write
    write -- yes --> out
    write -- no --> keep
```

Three consequences follow from doing it at the boundary:

- **Line numbers do not move.** `\r\n` to `\n` removes a byte from a
  line and never a line, so every `Line` in a finding, a region, a
  heading, or a task is the line an editor shows.
- **A file is converted only when docz writes it.** A read-only
  command (`list`, `validate`, `inspect`, `export`) leaves a CRLF file
  as it found it. A command with nothing to change (`update` on a
  document whose ToC is current) compares LF to LF, sees no change,
  and writes nothing.
- **A write is whole-file LF.** The bytes a writer returns are the
  normalised document with its change applied, so a CRLF file becomes
  an LF file the first time docz changes it. Under `core.autocrlf` git
  stores LF either way, and the commit shows only the changed lines.

#### 1.2 The helper

One function, in `pkg/doczcore/document`, where the sentinel already
lives and which every affected package already imports:

```go
// NormalizeLineEndings returns b with every CRLF pair replaced by LF.
// A lone CR is left in place for the caller to reject. The input is
// never modified: b itself is returned when it holds no CR, and a new
// slice otherwise.
func NormalizeLineEndings(b []byte) []byte
```

- The no-CR path is one `bytes.IndexByte` and no allocation, so an LF
  repository pays nothing.
- It is exported because the type packages, `validate`, `docwrite`,
  `repo`, and both exporters all need the same rule, and a consumer
  holding fetched bytes may want it too (question 1).
- A file with both endings, such as one the splice bug produced,
  comes out LF throughout.

#### 1.3 Where it is called

The eleven entry points that reject `\r` today, and the readers and
writers that never checked:

| Package | Entry point | Today | After |
| ------- | ----------- | ----- | ----- |
| `rfc`, `adr`, `design`, `impl`, `investigation`, `runbook` | `Parse` | error | normalise |
| `validate` | `Document` | `file.crlf` | normalise |
| `docwrite` | `SetStatusBytes`, `SetTaskStateBytes` | error | normalise |
| `docwrite` | `Render` (a CRLF template override) | CRLF written | normalise |
| `repo` | `InsertRegions`, `InsertRegionsIn` | error | normalise |
| `repo` | `ValidateDocument`, `Validate` (file reads) | raw bytes on | normalise |
| `toc` | `UpdateToC`, `UpdateFiles` | mixed file written | normalise |
| `index` | `Splice` (an existing README) | mixed file written | normalise |
| `document` | `LoadFrontmatter`, `ScanDocuments` | raw `Content` | normalise |
| `export/html` | `Render` | error | normalise |
| `export/confluence` | `Render` | error | normalise |

Two layers, on purpose:

- **Bytes-in functions normalise their own input.** A library consumer
  that calls `rfc.Parse` or `docwrite.SetStatusBytes` with bytes it
  fetched gets the same behaviour as the CLI, without knowing the rule
  exists.
- **File reads normalise once.** `document.LoadFrontmatter` and
  `repo`'s reads hand LF down, so `DocEntry.Content`,
  `DocumentReport.Content`, and everything computed from them (the ToC
  pass, `inspect`'s headings and open questions, the per-type tier in
  `cmd/validate.go`) are LF without each caller converting again. A
  second call on LF bytes is the no-allocation path.

`docparse` and `kinds` do not change. `docparse` already trims a
trailing `\r` with the rest of a line's whitespace, and after this
design neither is handed one by docz.

#### 1.4 A lone carriage return

A `\r` with no `\n` after it is not a line ending docz or git
understands, and nothing produces one by accident. It stays an error:

- The functions that return `ErrUnsupportedLineEndings` or
  `html.ErrLineEndings` today still return them, now for a CR that
  survives normalisation.
- `validate.Document` still reports it under the code `file.crlf`,
  with a message that says a bare carriage return was found
  (question 3).
- `cmd/status.go` keeps mapping the sentinel to exit 2.

The sentinels and the code keep their names, so a consumer matching on
either keeps working and simply sees them far less often.

#### 1.5 Content and its hash

`inspect --format json` prints `content` and `content_sha256`, and
`validate --format json` prints the hash. Both become facts about the
normalised document: `content` is LF, and the hash is of those bytes
(question 2).

- The two fields agree with each other, which a consumer checking one
  against the other needs.
- The hash is the same on every host for the same commit, and equals
  the hash of the blob git stores under `core.autocrlf`.
- It no longer equals `sha256sum` of a CRLF working-tree file. Nothing
  in the repository computes that; docz-review compares `inspect`'s
  hash to `validate`'s, and both move together.

#### 1.6 What else is read

- **`.docz.yaml` and `mkdocs.yml`** go through yaml.v3, which accepts
  CRLF. `pkg/wiki` re-marshals `mkdocs.yml` on a write, so it is LF
  after one.
- **Template and index-header overrides** under `docs/templates/` are
  normalised when `doctemplate` reads them, so `docz create` never
  writes what a CRLF override would otherwise put in a new document.
- **`CHANGELOG.md`** is read by `document.ParseChangelog`, which
  already trims `\r` per line and is not written by docz.
- **docz-api** calls the same `Parse` and `validate.Document` on bytes
  from GitHub, so a repository that committed CRLF on purpose is
  ingested instead of failing. No server code changes.

#### 1.7 Documentation that changes with it

- `document.ErrUnsupportedLineEndings`'s comment, and DESIGN-0005
  Decision 7, which is amended in place with a pointer here.
- Each type package's "fails for exactly two things, no frontmatter
  and CR line endings", in the six `parse.go` files and in
  `pkg/CLAUDE.md`.
- `docparse.Markers`' note that refusing CRLF is the write side's job.
- `DocEntry.Content`'s "verbatim file contents".

### 2. Paths: one separator in everything docz reports

#### 2.1 The rule

A path docz reports is repo-relative and forward-slashed on every
host, the way git names a file and the way `.docz.yaml` already has to
spell one. `repo.RelPath` ends in `filepath.ToSlash`, and everything
that reports through it follows:

| Surface | Fields |
| ------- | ------ |
| `repo` reports | `Entry.Path`, `DocFindings.Path`, `IndexDrift.Path`, `TypeReport.Dir`, index and ToC outcomes, `InitFile`, template results |
| `repo` errors | `WriteError.Path`, `PathError.Path`, `ExistsError.Path` |
| `repo` hooks | `FileWritten`, `FileSkipped`, `ScanStart`, `ScanDone` |
| CLI JSON | `validate`, `status set` (and `create`, `inspect`, `export html`, which already convert) |
| CLI text | every `path:line code detail` line, `Created …`, `Updated …` |

A path outside the repository root is the one exception. `RelPath`
returns it unchanged, as today, so it stays an absolute path in the
host's own form.

#### 2.2 Paths coming in

Nothing changes, and both spellings work:

- `Repo.Path` joins with `filepath.Join`, which accepts a
  forward-slashed relative path on Windows, so a reported path can be
  handed straight back to the library.
- A command-line argument is resolved through `filepath`, and
  `looksLikePath` already accepts either separator, so
  `docz validate docs\rfc\0001-x.md` and the forward-slashed form name
  the same file.
- `.docz.yaml` keeps refusing a backslash.

#### 2.3 Text output on Windows

`docz validate` prints `docs/rfc/0001-x.md:12 …` on Windows.
PowerShell, `cmd.exe`, and every editor's go-to-file accept that
spelling, and it is what the goldens under `cmd/testdata` hold, so the
Windows job compares against the same files as Linux.

The `filepath.ToSlash` calls in `cmd/create.go` and `cmd/inspect.go`
wrap `RelPath`, become no-ops, and are removed, so there is one place
the rule lives. The two in `cmd/export_html.go` convert the `--out`
directory, which does not come from `RelPath`, and stay.

#### 2.4 The contract

Each `path` in `api/cli/*.schema.json` gains "forward-slashed on every
host" in its description. That is prose, not shape, so `$version`
moves and `schema_version` stays 1. `repo`'s package documentation
says the same where it says "repo-relative".

### 3. The Windows test job

#### 3.1 docz's own checkout

The runner's git has `core.autocrlf=true`. Fixtures and goldens are
compared byte for byte, and several fixtures are CRLF or LF on purpose,
so docz's repository gets a root `.gitattributes`:

```text
* text=auto eol=lf
```

It changes nothing on Linux or macOS, and it gives a Windows
contributor the same bytes CI has. This is for docz's repository only;
a repository docz manages needs nothing (part 1).

#### 3.2 The job

A new job in `ci.yml`, `Test Go (Windows)`, on `windows-latest`, with
the same `needs: changes` and `go` filter as `Test Go`:

```yaml
- uses: actions/checkout@…
- uses: actions/setup-go@…
  with:
    go-version-file: go.mod
- name: Run unit tests
  run: go test ./cmd/... ./pkg/... ./api/...
- name: Round trip through a CRLF checkout
  shell: pwsh
  run: ./test/windows/roundtrip.ps1
```

- It calls `go test` directly. The `just` recipes are bash and are not
  part of what is being supported.
- `./internal/...` is left out: the server is not a Windows target.
- `test/parity` is left out: it replays a v1.2.2 binary that has no
  Windows build. `test/consumer` and `test/archive` stay Linux-only
  too; neither tests anything host-specific.
- The `Build` job needs no change. It runs
  `goreleaser build --snapshot`, which builds the Windows targets as
  soon as part 4 adds them.

#### 3.3 The round trip

The unit tests prove CRLF bytes are handled. The round trip proves the
thing a user does, with the real git and the built binary:

```mermaid
sequenceDiagram
    participant S as roundtrip.ps1
    participant G as git (core.autocrlf=true)
    participant D as docz.exe

    S->>D: go build ./cmd/docz
    S->>G: git init in a temp directory
    S->>D: docz init, docz create rfc "Probe"
    S->>G: git add, git commit
    S->>G: delete docs/, git checkout -- docs/
    Note over S,G: every document is now CRLF
    S->>D: docz validate --strict
    D-->>S: exit 0
    S->>D: docz status set, docz update
    S->>D: docz inspect --format json
    D-->>S: path has no backslash
    S->>D: docz export html
    S->>G: git status --porcelain, git diff --stat
    G-->>S: only the lines docz changed
```

The script fails on the first non-zero exit, on a backslash in a JSON
`path`, and on a diff larger than the status line and the ToC.

#### 3.4 Tests that need a guard

Known from reading; the job's first run finds the rest.

| Test | Why | Guard |
| ---- | --- | ----- |
| `repo/document_test.go`, `cmd/inspect_test.go` | `os.Symlink` may need a privilege | skip when `os.Symlink` fails with a privilege error |
| `config/parity_baseline_test.go` | `os.Chmod` cannot make a file unreadable | skip on `windows` |
| Tests asserting a CRLF rejection (about 30 files) | the behaviour is reversed | rewritten in part 1, on every host |

The config tests that use `/etc/passwd` are judged by docz's own rule
and pass unchanged.

### 4. The release

#### 4.1 GoReleaser

```yaml
builds:
  - id: docz
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]

archives:
  - id: default
    ids: [docz]
    name_template: "{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}"
    formats: ["tar.gz"]
    format_overrides:
      - goos: windows
        formats: ["zip"]
```

- Two new assets: `docz_windows_amd64.zip` and
  `docz_windows_arm64.zip`, each holding `docz.exe`.
- The `docz-api` build is untouched, and docz-review's `extra_files`
  globs still name `linux` and `darwin` only.
- The SBOM, `checksums.txt`, and the GPG signature cover the new
  archives through the existing steps.
- The release header gains a Windows block: unzip, put `docz.exe` on
  `PATH`, and a line saying docz-review has no Windows build and runs
  under WSL.

#### 4.2 Install

- **`mise`**: `mise use github:donaldgifford/docz@latest`, the same
  line as on other platforms. Its GitHub backend chooses an asset by
  operating system and architecture in the name, which the template
  above provides. This is the one thing in the design that cannot be
  shown without a release, so a beta carries the asset first and the
  Windows job installs from it (question 5).
- **Manual**: download the zip, unzip, add the directory to `PATH`.
- The binary is unsigned, so SmartScreen warns on a browser download.
  The README says so. A `mise` install does not meet it.

#### 4.3 Version

A minor release. Nothing is removed from the library or the CLI, and
the behaviour changes are a failure becoming a success (CRLF) and a
separator that only ever differed on a host docz did not ship for.
`charts/docz` is unaffected beyond its usual version bump.

### 5. Plugins and documentation

| Where | Change |
| ----- | ------ |
| `README.md` | a Windows install section; docz-review is WSL-only |
| `plugins/docz` skills | install wording; `~/.docz.yaml` described as "`.docz.yaml` in your home directory" |
| `plugins/docz-html` skill | `allowed-tools` gains `PowerShell(docz export html *)` and `PowerShell(docz validate *)`; "open the page" names `start` beside `open` |
| `plugins/docz-review` README and marketplace entry | native Windows is unsupported; use WSL; do not install the plugin on native Windows, where its hooks fail on every turn |
| `pkg/CLAUDE.md`, `pkg/doczcore/CLAUDE.md`, `.github/CLAUDE.md` | the line-ending rule, the path rule, the Windows job |

Each changed plugin gets its own `plugin.json` version bump, and the
copy into claude-skills follows as usual.

The WSL path for docz-review is documented, not tested. The README
says what is known: Claude Code, docz, and docz-review all run inside
WSL as the Linux builds, and the browser opener needs `BROWSER` or
`DOCZ_REVIEW_BROWSER` set to something WSL can run.

<!--docz:detailed-design:end-->

<!--docz:api-changes:start-->
## API / Interface Changes

### Library (`pkg/`)

| Change | Kind |
| ------ | ---- |
| `document.NormalizeLineEndings(b []byte) []byte` | new, exported |
| Six `Parse` functions accept CRLF | a failure becomes a success |
| `validate.Document` reports no `file.crlf` for CRLF | fewer findings |
| `docwrite.SetStatusBytes`, `SetTaskStateBytes` accept CRLF and return LF | a failure becomes a success |
| `repo.InsertRegions`, `InsertRegionsIn` accept CRLF | a failure becomes a success |
| `toc.UpdateToC`, `index.Splice` return LF for CRLF input | fixes mixed endings |
| `document.LoadFrontmatter`, `ScanDocuments` return LF `Content` | documented change |
| `html.Render`, `confluence.Render` accept CRLF | a failure becomes a success |
| `repo.RelPath` and every reported path are forward-slashed | changes on Windows only |
| `ErrUnsupportedLineEndings`, `html.ErrLineEndings`, `file.crlf` | kept; lone CR only |

`config`, `docparse`, `kinds`, and `doctemplate`'s exported shapes do
not change. No function gains or loses a parameter.

### CLI

| Command | Change |
| ------- | ------ |
| every command | works on a CRLF document |
| `docz status set` | no longer exits 2 for CRLF; still 2 for a lone CR |
| `docz update` | writes LF throughout where it wrote mixed endings |
| `docz validate`, `docz status set` `--format json` | `path` forward-slashed on Windows |
| `docz inspect`, `docz validate` `--format json` | `content` and `content_sha256` describe the LF document |

No flag, command, or exit code is added.

### Contract (`api/cli/`)

Descriptions only: each `path` says it is forward-slashed, and
`content_sha256` says which bytes it covers. `$version` bumps;
`schema_version` stays 1.

### Configuration

None. `.docz.yaml` gains no key.

<!--docz:api-changes:end-->

<!--docz:data-model:start-->
## Data Model

There is no stored data. Two values change meaning on some inputs:

- `content_sha256` is the hash of the normalised document (part 1.5).
  docz-api stores a content hash per document from the same library
  call, so a repository with committed CRLF gets a new value on its
  next ingest, once, and a repository with LF gets the same one.
- A stored path from a report is forward-slashed. docz-api runs on
  Linux, where it already was.

<!--docz:data-model:end-->

<!--docz:testing:start-->
## Testing Strategy

**Line endings**, on every host:

- `document`: `NormalizeLineEndings` over LF, CRLF, mixed, a lone CR,
  a CR at the end of input, and empty input; the input slice is
  unchanged, and the LF case returns the same slice. A fuzz target
  holds "no CRLF in the output, and LF count preserved".
- **CRLF twins.** Each type package's corpus test converts every
  fixture to CRLF in memory and asserts `Parse` returns the same `Doc`
  as the LF original, line numbers included. Nothing is committed, so
  the corpus cannot drift from its twin. `validate.Document`,
  `html.Render`, and `confluence.Render` get the same treatment
  against their existing goldens.
- **Writers.** For `SetStatusBytes`, `SetTaskStateBytes`, `UpdateToC`,
  `index.Splice`, and `InsertRegions`: the output for the CRLF twin
  equals the output for the LF original, byte for byte. That one
  assertion covers "accepts CRLF", "writes LF", and "no mixed file".
- **No needless write.** `repo.Update` over a CRLF document whose ToC
  is current reports it unchanged and leaves the file's bytes alone.
- **Lone CR.** Each entry point still returns its sentinel or finding.
- The tests that assert a CRLF rejection today are rewritten to assert
  the lone-CR case.

**Paths**, on every host:

- `repo.RelPath` is tested with the host's separator built by
  `filepath.Join`, so the Windows job exercises the real conversion
  and Linux exercises the no-op.
- The CLI contract test asserts no `path` in any governed output
  contains a backslash.

**Windows**, in the new job:

- `go test ./cmd/... ./pkg/... ./api/...`.
- The round trip in part 3.3.

**Release**:

- `goreleaser build --snapshot` in the `Build` job builds both Windows
  targets on every Go pull request.
- After the first beta, a step installs that beta with `mise` on the
  Windows runner and runs `docz version` (question 5).

<!--docz:testing:end-->

<!--docz:rollout:start-->
## Migration / Rollout Plan

Five pull requests, each green on its own. The order puts the
measurement first, so the later ones are sized by what it finds.

| Step | Pull request | Label |
| ---- | ------------ | ----- |
| 1 | Root `.gitattributes`; the Windows job with `continue-on-error`; the symlink and `chmod` guards | `dont-release` |
| 2 | `NormalizeLineEndings` and its callers; the CRLF tests; DESIGN-0005 amended | `dont-release` |
| 3 | `RelPath` forward-slashed; the `cmd/` `ToSlash` calls removed; schema descriptions | `dont-release` |
| 4 | Whatever the Windows job still fails; the round-trip script; `continue-on-error` removed | `dont-release` |
| 5 | GoReleaser's Windows targets; the README, the release header, the plugins | a beta, then `minor` |

- Steps 2 and 3 do not depend on each other and can swap.
- No check is required on `main` (`.github/CLAUDE.md`), so "the job is
  enforced" means it no longer carries `continue-on-error` and a red
  run is treated like any other.
- Step 5's beta is where `mise` on Windows is first tried. If its
  asset matching wants a different name, the archive template changes
  before the minor.

**Existing repositories need nothing.** An LF document is read and
written exactly as before. A CRLF document, which `validate`,
`status set`, and both exporters refused, starts working. A file left with mixed
endings by an earlier `docz update` validates, and becomes LF the next
time docz writes it.

**Rolling back** is reverting the pull request in question. Nothing is
migrated and no file format changes, so an older docz reads whatever a
newer one wrote.

<!--docz:rollout:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. Where does the line-ending helper live?

- **a. Exported, in `pkg/doczcore/document`.** *(recommendation)*
  Every affected package imports `document` already, the sentinel it
  pairs with is there, and a consumer holding fetched bytes can call
  it. It is an addition to a package frozen at its v1 shape, which
  semver allows.
- b. Unexported, one copy in each package that needs it. Nothing is
  added to a frozen package, and seven packages each carry the rule.
- c. A new package, `pkg/doczcore/lineending`. Keeps `document`
  untouched and adds a package to the public surface for one function.
- d. Other.

> **Resolved 2026-12-03: (a).** The helper is `document.NormalizeLineEndings`, exported.

### 2. What do `content` and `content_sha256` describe?

- **a. The normalised document: LF content and the hash of it.**
  *(recommendation)* The two fields agree, the hash is the same on
  every host, and it matches what git stores. INV-0039 leaned the
  other way before `inspect`'s `content` field was considered.
- b. LF `content`, and the hash of the bytes on disk. The hash matches
  `sha256sum` of the file and no longer matches the `content` beside
  it.
- c. Both raw: `content` keeps its CRLF and the hash is of the file.
  The JSON is the one place CRLF survives, and every consumer handles
  it.
- d. Other.

> **Resolved 2026-12-03: (a).** `content` is LF and `content_sha256` is the hash of it.

### 3. What is a lone carriage return called?

- **a. Keep `file.crlf` and `ErrUnsupportedLineEndings`, reworded.**
  *(recommendation)* Consumers filter on the code, so a rename breaks
  them for a case almost nobody will meet.
- b. Add `file.cr` for it and retire `file.crlf`. An accurate name,
  and a code change in a governed family.
- c. Stop reporting it. A lone CR is treated as ordinary text.
- d. Other.

> **Resolved 2026-12-03: (a).** `file.crlf` and `ErrUnsupportedLineEndings` keep their names
> and mean a lone carriage return.

### 4. Should docz ever convert a file it has no other reason to write?

- **a. No. A file becomes LF only when docz writes it for another
  reason.** *(recommendation)* A read stays a read, and nobody gets a
  surprising diff from `docz validate`.
- b. `docz validate --fix` also converts CRLF documents to LF.
- c. `docz update` converts every document it scans.
- d. Other.

> **Resolved 2026-12-03: (a).** docz converts a file only when it writes it for another
> reason.

### 5. How is the Windows install verified before the minor?

- **a. A beta carries the asset, and the Windows job installs it with
  `mise` and runs `docz version`.** *(recommendation)* It is the only
  part that needs a published release, and a hosted runner is the
  Windows machine available.
- b. As a, and the minor also waits for a person to walk the README's
  steps on a real Windows machine.
- c. No beta: ship the minor and fix forward if `mise` does not match
  the asset.
- d. Other.

> **Resolved 2026-12-03: (a).** A beta carries the Windows asset, and the Windows job
> installs it with `mise`.

### 6. When does the Windows job run?

- **a. On every pull request the `go` filter matches, like `Test
  Go`.** *(recommendation)* A separator or line-ending regression is
  caught in the pull request that makes it.
- b. On pushes to `main` only. Windows runner minutes bill at twice
  the Linux rate, and a regression is found one merge late.
- c. As a, plus a `windows-11-arm` leg so `arm64` is tested and not
  only built.
- d. Other.

> **Resolved 2026-12-03: (a).** The Windows job runs on every pull request the `go` filter
> matches.

### 7. Does the `docz-review` plugin refuse to load on native Windows?

- **a. No change to the plugin: the README and marketplace entry say
  not to install it there.** *(recommendation)* It keeps the non-goal
  intact, and its hooks stay as they are.
- b. The hooks gain an exec-form guard that exits 0 on Windows with a
  one-time message, so a mistaken install is quiet. This touches the
  hooks, which the non-goal rules out.
- c. Other.

> **Resolved 2026-12-03: (a).** The plugin is unchanged; its README and marketplace entry
> say not to install it on native Windows.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [INV-0039](../investigation/0039-windows-support-for-the-client-side.md):
  the findings and the four decisions this design implements
- [DESIGN-0005](0005-status-set-cli-primitive.md): Decision 7, the
  LF-only rule this design amends
- [ADR-0002](../adr/0002-docz-is-an-api-package-whose-first-consumer-is-the-cli.md):
  the library is the product
- [DESIGN-0024](0024-docz-review-a-blocking-review-page-for-agent-written-documents.md):
  docz-review, out of scope here
- [`pkg/doczcore/document/document.go`](../../pkg/doczcore/document/document.go):
  `ErrUnsupportedLineEndings`
- [`pkg/doczcore/repo/repo.go`](../../pkg/doczcore/repo/repo.go):
  `RelPath`
- [`pkg/doczcore/toc/update.go`](../../pkg/doczcore/toc/update.go) and
  [`pkg/doczcore/index/index.go`](../../pkg/doczcore/index/index.go):
  the two splices with no carriage-return check
- [`.goreleaser.yml`](../../.goreleaser.yml) and
  [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml)
- [`api/cli/`](../../api/cli/): the CLI's JSON contract
- [Claude Code hooks](https://code.claude.com/docs/en/hooks.md) and
  [tools reference](https://code.claude.com/docs/en/tools-reference.md):
  the PowerShell tool and its permission rules
- [GoReleaser archives](https://goreleaser.com/customization/archive/):
  `format_overrides`

<!--docz:references:end-->
