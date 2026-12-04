---
id: INV-0039
title: "Windows support for the client side"
status: Concluded
author: Donald Gifford
created: 2026-12-03
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0039: Windows support for the client side

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
- [Environment](#environment)
- [Findings](#findings)
  - [1. The CLI builds for Windows, and no release carries it](#1-the-cli-builds-for-windows-and-no-release-carries-it)
  - [2. docz refuses every document Git for Windows checks out](#2-docz-refuses-every-document-git-for-windows-checks-out)
  - [3. Paths: the config is ready, the JSON is half ready](#3-paths-the-config-is-ready-the-json-is-half-ready)
  - [4. The tests have never run on Windows](#4-the-tests-have-never-run-on-windows)
  - [5. docz-review cannot start on Windows](#5-docz-review-cannot-start-on-windows)
  - [6. Claude Code on Windows does not need bash, and prefers PowerShell](#6-claude-code-on-windows-does-not-need-bash-and-prefers-powershell)
  - [7. The plugins: the skills are portable, the hooks are not](#7-the-plugins-the-skills-are-portable-the-hooks-are-not)
  - [8. Install paths](#8-install-paths)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
  - [1. A Windows test job, before anything else](#1-a-windows-test-job-before-anything-else)
  - [2. docz reads CRLF and writes LF](#2-docz-reads-crlf-and-writes-lf)
  - [3. One separator in everything docz reports](#3-one-separator-in-everything-docz-reports)
  - [4. A Windows release of the CLI](#4-a-windows-release-of-the-cli)
  - [5. The plugins](#5-the-plugins)
  - [6. What is not being done](#6-what-is-not-being-done)
- [Open Questions](#open-questions)
  - [1. How does docz meet CRLF checkouts?](#1-how-does-docz-meet-crlf-checkouts)
  - [2. What is supported on native Windows?](#2-what-is-supported-on-native-windows)
  - [3. Which architectures?](#3-which-architectures)
  - [4. Where do paths become forward-slashed?](#4-where-do-paths-become-forward-slashed)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

Can a person on native Windows (not WSL) use docz's client side today:
the `docz` CLI, the `docz-review` binary, and the three plugins (`docz`,
`docz-html`, `docz-review`)? Where the answer is no, what has to change
in each?

docz-api, docz-site, and the chart run in Kubernetes on Linux and are
out of scope.

<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

The CLI is close: it is portable Go with no system calls of its own, so
it should build, and its problems will be line endings and path
separators. docz-review is further away, because its state lock is
`flock` reached through libc. The plugins depend on `bash` for their
hooks and will work only where Claude Code has one.

<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

docz has never been built, tested, or released for Windows. Nothing in
the repository says it is unsupported, and nothing says it works.

**Triggered by:** a request from the maintainer on 2026-12-03; no issue
yet.

Four things are part of the client side besides the three named in the
request, and this investigation covers them:

- **Releases and install.** A CLI that builds is no use without a
  Windows asset on the release and an install path (`mise`, a manual
  download).
- **CI.** No job runs on Windows, so nothing would keep it working.
- **The repositories docz manages.** Git for Windows changes line
  endings on checkout, which decides whether docz can read a document
  at all.
- **The library.** `pkg/` is the product (ADR-0002), and a consumer may
  compile it on Windows whether or not the CLI ships there.

Two things are left out. WSL is Linux, and the Linux builds are what a
WSL user installs. Contributing to docz from Windows (the `just`
recipes are bash) is a separate question from using it.

<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

Nothing here ran on Windows: no Windows machine or runner was
available. Every finding is from a cross-compile, from reading the
code, or from Claude Code's documentation, and each one says which.

1. Cross-compile `./cmd/docz` for `windows/amd64` and `windows/arm64`,
   and run `go vet` over `./cmd/...` and `./pkg/...` with
   `GOOS=windows`, which type-checks the tests too.
2. Search `cmd/` and `pkg/` for everything that touches the operating
   system: `os/exec`, signals, home and config directories, symlinks,
   file modes, path separators, and carriage returns.
3. Read `.goreleaser.yml`, the workflows, and `ui.just`'s
   `build-review` for what is built and where it runs.
4. Read docz-review's server (`ui/review/*.ts`) for the same
   operating-system surface, and compile a one-line program with the
   pinned Bun for `bun-windows-x64` and `bun-windows-arm64`.
5. Read the plugins' hooks and skills for anything that needs a Unix
   shell or a Unix path.
6. Read Claude Code's documentation for how hooks and the shell tools
   behave on native Windows.

<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

| Component | Version / Value |
| --------- | --------------- |
| docz | `main` at `dababd6` (after v2.7.0) |
| Host | macOS, `darwin/arm64` |
| Go | 1.26.11 |
| Bun | 1.4.4 |
| Claude Code docs | as published on 2026-12-03 |
| Windows | none; nothing was executed on Windows |

<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

### 1. The CLI builds for Windows, and no release carries it

Cross-compiled on the host:

```text
GOOS=windows GOARCH=amd64 go build ./cmd/docz   exit 0  (PE32+ x86-64)
GOOS=windows GOARCH=arm64 go build ./cmd/docz   exit 0  (PE32+ Aarch64)
GOOS=windows go vet ./cmd/... ./pkg/...         exit 0
```

`cmd/` and `pkg/` have no `syscall` import, no `golang.org/x/sys`, and
no build tag besides the Confluence live test. The operating system is
reached in three places, and all three are portable: `cmd/git.go` runs
`git` through `os/exec`, `cmd/root.go` listens for `os.Interrupt`, and
`config.Load` reads the global config through `os.UserHomeDir`, which
is `%USERPROFILE%` on Windows.

`.goreleaser.yml` builds `docz` for `linux` and `darwin` only, and the
one archive format is `tar.gz`. The release notes' install section is
headed "Linux/macOS".

### 2. docz refuses every document Git for Windows checks out

Read from the code. Every reader and writer rejects a carriage return,
on purpose (DESIGN-0005 Decision 7):

| Where | What a `\r` does |
| ----- | ---------------- |
| `validate/file.go` | `file.crlf`, an error, on every document |
| `docwrite` status and task writers | `ErrUnsupportedLineEndings` |
| `repo/regions.go` (`validate --fix`) | refuses to write |
| each type package's `Parse` | fails |
| `export/html`, `export/confluence` | `ErrLineEndings` |

Git for Windows' installer sets `core.autocrlf=true` by default, so a
clone has CRLF in every text file in the working tree. docz's own
repository has no `.gitattributes`, and `docz init` writes none. On a
default Windows checkout of any docz repository, `docz validate` fails
on every document, `docz status set` exits 2, and `docz export html`
renders nothing. `docz create` still works, because it writes LF, until
the file is committed and checked out again.

This is the finding that decides whether the CLI is usable, and it is
independent of everything else here.

### 3. Paths: the config is ready, the JSON is half ready

Read from the code. `config/paths.go` already judges repo-relative
paths by docz's own rules and not the host's: backslashes are refused,
a Windows volume name counts as absolute, and a segment ending in a
space or a period is refused because Win32 trims both. `looksLikePath`
accepts either separator. The MkDocs nav and both exporters convert to
forward slashes before writing.

The CLI's JSON is not consistent:

| Output | `path` on Windows |
| ------ | ----------------- |
| `docz create --format json` | forward slashes (`filepath.ToSlash`) |
| `docz inspect --format json` | forward slashes |
| `docz export html --format json` | forward slashes |
| `docz validate --format json` | backslashes |
| `docz status set --format json` | backslashes |

The last two print `repo.RelPath`'s result as it comes, and
`filepath.Rel` returns the host's separator. The same value is in the
library's reports (`repo.Entry.Path`, `DocFindings.Path`,
`IndexDrift.Path`, every hook event), which the package documents as
"repo-relative" without saying which separator.

Text output with backslashes is correct for a Windows terminal. The
JSON is a contract (`api/cli/`), and one consumer already depends on
the two spellings agreeing (finding 5).

### 4. The tests have never run on Windows

Every job in every workflow is `ubuntu-latest`. The tests compile for
Windows (finding 1), and that is all that is known. Eight test files
use a Unix path, a symlink, or `chmod`:

- `cmd/inspect_test.go`
- `pkg/doczcore/config/{changelog,parity_baseline,paths,api}_test.go`
- `pkg/doczcore/repo/document_test.go`
- `test/parity/{parity,parity_norm}_test.go`

246 golden files under `cmd/testdata` and `test/parity` contain a
`docs/` path, so any test that compares text output with a path in it
would differ. The parity suite replays goldens captured from the v1.2.2
binary, which has no Windows build, so it stays a Linux check whatever
is decided.

A Windows runner's git also has `core.autocrlf=true`, and docz's
repository has no `.gitattributes`, so the fixtures and goldens
themselves would be checked out with CRLF and fail on finding 2's
rule before any real difference showed.

How many tests fail is not known until the suite runs on a Windows
runner. That run is the cheapest next step.

### 5. docz-review cannot start on Windows

Read from `ui/review/`. Five things stop it, in the order a run would
meet them:

1. **No state directory.** `stateRoot` takes `DOCZ_REVIEW_STATE_DIR`,
   then `XDG_STATE_HOME`, then `HOME`, and throws without one. Windows
   sets `USERPROFILE` and `LOCALAPPDATA`. Git Bash sets `HOME`, so a run
   from a bash hook might pass here and a run from PowerShell would
   not.
2. **The lock is libc's.** `state.ts` opens `libc.dylib` or `libc.so.6`
   through `bun:ffi` and calls `flock` around every read-modify-write.
   Neither library exists on Windows, so the first arm fails.
3. **The atomic write syncs a directory.** `writeAtomic` opens the
   parent directory read-only and calls `fsync` on it. Windows does not
   allow opening a directory that way. (Expected from Node's behaviour;
   not run under Bun.)
4. **The browser opener is `xdg-open`.** Anything that is not macOS
   gets it. `DOCZ_REVIEW_BROWSER` and `BROWSER` override it.
5. **The two paths never match.** `docz.ts` finds a document's findings
   with `report.docs.find((d) => d.path === inspect.path)`. On Windows
   `inspect` prints `docs/rfc/0001-x.md` and `validate` prints
   `docs\rfc\0001-x.md` (finding 3), so every round ends in
   `no report for …`.

Three more are weaker on Windows than the design promises, without
stopping a run:

- `0700` and `0600` modes do nothing; the state directory's privacy
  would rest on the user profile's ACL.
- `O_NOFOLLOW` is not defined on Windows, so the refusal to follow a
  symlink is silently off unless it is replaced.
- `SIGHUP` and `SIGTERM` are never delivered; only ctrl-C is.

The binary itself is not the problem. The pinned Bun compiles for both
Windows targets (a one-line program, on the host):

```text
bun build --compile --target=bun-windows-x64     exit 0  (115 MB .exe)
bun build --compile --target=bun-windows-arm64   exit 0  (100 MB .exe)
```

`build-review` lists four targets and names its outputs without `.exe`;
it finds the host with `uname` and checksums with `shasum`, which is
fine while the build stays on Linux. `.goreleaser.yml`'s `extra_files`
globs are `docz-review_linux_*` and `docz-review_darwin_*`. The smoke
test runs the host's binary only, so a Windows binary built on Linux
would ship without ever having started.

### 6. Claude Code on Windows does not need bash, and prefers PowerShell

From Claude Code's documentation (References), not from a run.

- Git for Windows is optional. Without it there is no Bash tool, and
  commands run through a separate tool named `PowerShell`.
- With Git Bash installed, the PowerShell tool is still on by default
  for claude.ai and Console accounts, and Claude treats it as the
  primary shell, keeping Bash for POSIX scripts.
- A command hook has a `shell` field, `bash` or `powershell`. The
  default is `bash`, or `powershell` when Git Bash is not installed.
  The documentation recommends the exec form (`command` plus `args`)
  for Windows.
- A matcher of `Bash` never fires for a PowerShell command. The
  documented matcher is `Bash|PowerShell`, and an `if` rule for the
  second tool is `PowerShell(docz *)` in its own handler.
- `${CLAUDE_PLUGIN_ROOT}` has forward slashes in a Git Bash hook and
  backslashes in an exec-form or PowerShell hook.
- Not documented: what `cwd` looks like in a hook's input on Windows,
  how line endings of a cloned plugin's files are handled, and the
  largest `timeout` a hook may have.

### 7. The plugins: the skills are portable, the hooks are not

Read from `plugins/`, against finding 6.

**Hooks (docz-review).** `hooks.json` runs
`bash "${CLAUDE_PLUGIN_ROOT}/hooks/arm.sh"` and `…/stop.sh`. Four
things fail on Windows:

1. Without Git Bash the command runs in PowerShell, where there is no
   `bash`.
2. With Git Bash, a plugin cloned under `core.autocrlf=true` has
   `set -euo pipefail\r` in each script, which bash rejects. The
   repository has no `.gitattributes` to prevent it.
3. Both `PostToolUse` entries match `Bash` and are conditioned on
   `Bash(docz *)` and `Bash(docz-review *)`. Where PowerShell is the
   primary shell, which is the default, `docz-review arm` run by the
   agent arms nothing.
4. `arm.ts` drops any request whose `tool_name` is not `Bash`, so the
   binary would ignore a PowerShell request even if the hook fired.

Each script does one thing when the binary is installed, `exec
docz-review arm --from-hook` and `exec docz-review --pending --hook`;
the rest is the message for when it is not. The `Stop` hook's timeout
is 86400 seconds, and whether Windows honours a day-long hook is not
documented.

**Skills (docz, docz-html, docz-review).** Almost every instruction is
a `docz …` command, which is the same in either shell. What is
Unix-only:

- `docz-html`'s skill allows `Bash(open build/html/*)` and says
  `open … on macOS`. Its other `allowed-tools` entries are `Bash(…)`
  rules too, so under PowerShell each `docz` call would ask for
  permission.
- The install line everywhere is
  `mise use github:donaldgifford/docz@latest`, which needs a Windows
  asset on the release to resolve.
- The global config is written `~/.docz.yaml`. It works (finding 1);
  the wording is Unix.
- `docz:wiki` generates `scripts/sync-wiki.sh`, which runs in CI and
  not on the author's machine, so it is unaffected.

**Agents.** `doc-recommender` and `doc-reviewer` read and write
markdown and call nothing platform-specific.

### 8. Install paths

From the release configuration and general knowledge of the tools; not
tested.

- `mise`'s GitHub backend picks an asset by operating system and
  architecture from its name, so `docz_windows_amd64.zip` would follow
  the existing `{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}` template. A
  `zip` is what Windows users and tools expect; `tar.gz` works for
  `mise` and is awkward by hand.
- docz-review is a bare executable on the release, so its Windows
  assets need `.exe` in the name.
- Neither binary is code-signed for Windows. The GPG signature covers
  the checksum files and does nothing for SmartScreen, which warns on
  an unsigned download.

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** No. Nothing on the client side can be installed on Windows
today. The CLI is a few small changes away; docz-review is not, and
will not be supported there.

| Piece | Today | On Windows after this |
| ----- | ----- | --------------------- |
| `docz` CLI | builds, not released | supported |
| `pkg/` library | compiles | supported, tested in CI |
| `docz`, `docz-html` plugins | work once the CLI does | supported |
| `docz-review` binary and plugin | cannot start | WSL only |

The hypothesis held for the CLI and for docz-review. It was wrong in
two places. The CLI's real problem is not its code, which is already
careful about Windows paths, but the line-ending rule meeting Git for
Windows' default. And the plugins' problem is larger than needing a
bash: on Windows the agent's commands mostly do not go through the
Bash tool at all.

**The CLI** needs four things, none of them a redesign: reading CRLF
(finding 2), one separator in what it reports (finding 3), a
Windows test job with whatever it turns up (finding 4), and a Windows
asset on the release (findings 1 and 8).

**docz-review stays off native Windows**, decided by the maintainer on
2026-12-03. Findings 5 to 7 are the reason: a second lock, a second
state directory, a second opener, a second hook matcher and tool name,
two more build targets, and a Windows runner in the release path,
none of which can be checked without a Windows machine, for a tool
nobody needs in order to use docz. A Windows user who wants it runs
Claude Code, docz, and docz-review inside WSL, where all three are the
Linux builds. That path has not been tested either; the one known gap
is the browser opener, which is `xdg-open` unless `BROWSER` or
`DOCZ_REVIEW_BROWSER` names something WSL has.

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

Support the CLI, the library, and the `docz` and `docz-html` plugins
on native Windows, and document docz-review as WSL-only. The work is
one IMPL, in this order. Item 2 reverses DESIGN-0005 Decision 7, so
that document is amended in the same pull request.

### 1. A Windows test job, before anything else

A `windows-latest` job running `go test ./cmd/... ./pkg/...`, not
required at first. Two things have to be true before its result means
anything:

- **docz's own checkout must be LF.** The runner's git has
  `core.autocrlf=true`, so every fixture and golden would arrive with
  CRLF, and a byte comparison against a golden fails whatever the
  parsers accept. A root `.gitattributes` with
  `* text=auto eol=lf` fixes it for the runner and for a Windows
  contributor, and changes nothing on Linux or macOS.
- **The parity suite stays on Linux.** It replays a v1.2.2 binary
  that has no Windows build.

What fails after that is the real task list and replaces finding 4's
guess. Expect path text in goldens (item 3 removes most of it), the
tests that write a symlink or call `chmod`, and temporary-directory
comparisons. The job becomes required once it is green, and the `go`
path filter in `ci.yml` covers it.

### 2. docz reads CRLF and writes LF

Question 1, answered c. A document with CRLF endings works everywhere
an LF one does, and a managed repository needs no `.gitattributes`.

- **Reading.** Every entry point that rejects `\r` today converts
  `\r\n` to `\n` on a copy of its input first and carries on. The
  input is never modified, which is already each function's contract.
  Line numbers do not move, so every `Line` in a finding, a region, or
  a task is the line an editor shows.
- **Writing.** `SetStatusBytes`, `SetTaskStateBytes`, the ToC and
  index splices, and `InsertRegions` return the whole document in LF.
  A CRLF file becomes an LF file the first time docz writes it. Under
  `core.autocrlf` git stores LF either way, so the commit shows the
  one line that changed.
- **A lone `\r`**, with no `\n` after it, stays what it is today: the
  `file.crlf` finding and `ErrUnsupportedLineEndings`. Nothing writes
  such a file by accident, and the sentinels stay exported.
- **Templates.** A `templates/<type>.md` override saved with CRLF is
  converted when it is read, so `docz create` never writes a mixed
  file.
- **One helper, many callers.** The conversion is one unexported
  function per package boundary, not a rule each parser restates. The
  sites are finding 2's table: `validate`, `docwrite`, `repo`, the six
  type packages' `Parse`, `export/html`, and `export/confluence`.
- **Tests.** Each type package's corpus gets a CRLF twin generated in
  the test, never committed, asserting the same facts as the LF
  original; the writers get a CRLF-in, LF-out golden; and the fuzz
  targets already feed `\r`.

Three details for the IMPL to settle:

- What `content_sha256` in `inspect` and `validate` covers. DESIGN-0030
  settled it as the hash of the LF document, so it agrees with the
  `content` printed beside it and is the same on every host.
- The package documentation that says `Parse` "fails for exactly two
  things, no frontmatter and CR line endings" changes, in the six
  packages and in `pkg/CLAUDE.md`.
- docz-api gets the same behaviour for free, for a repository that
  committed CRLF. It needs a test and no code.

### 3. One separator in everything docz reports

Question 4, answered a. `repo.RelPath`, and so every path in a report
or a hook event, is forward-slashed on every host, the way git names a
file and the way `.docz.yaml` already has to spell one.

- `docz validate --format json` and `docz status set --format json`
  then agree with `create`, `inspect`, and `export html` with no change
  in `cmd/`.
- Text output on Windows prints `docs/rfc/0001-x.md`, which PowerShell
  and `cmd.exe` both accept as an argument, and which is what the
  goldens already hold, so the Windows job needs no second set.
- `api/cli/`'s schemas say in each `path` description that it is
  slash-separated, and the contract test pins it with a case that
  feeds a backslashed path through the DTOs.
- An argument is still accepted in either spelling (`looksLikePath`
  and `filepath` already do that).

It is a behaviour change in a semver-governed package only on Windows,
where nothing has shipped.

### 4. A Windows release of the CLI

- `.goreleaser.yml`: `windows` added to the `docz` build's `goos`, for
  `amd64` and `arm64` (question 3). `docz-api` is left alone.
- A `format_overrides` entry so the Windows archive is a `zip`:
  `docz_windows_amd64.zip`, holding `docz.exe`. The SBOM, checksum,
  and GPG signature steps cover it as they cover the others.
- The release notes' header gets a Windows section, and says
  docz-review has no Windows build.
- Install is `mise use github:donaldgifford/docz@latest`, the same
  line as elsewhere, checked once on a real Windows machine after the
  first beta carries the asset. A manual install is "unzip, put
  `docz.exe` on `PATH`".
- The binary is not code-signed, so SmartScreen warns on a browser
  download. Say so in the README; a `mise` install does not meet it.
  Signing is not worth a certificate for now.

### 5. The plugins

- **`docz`**: the install wording, and `~/.docz.yaml` described as
  "`.docz.yaml` in your home directory".
- **`docz-html`**: `allowed-tools` gains the `PowerShell(docz …)`
  twins of its `Bash(docz …)` rules, so the skill does not ask on every
  call, and "open the page" names `start` beside `open`.
- **`docz-review`**: its README and the marketplace description say
  native Windows is not supported and point at WSL. On native Windows
  its hooks would fail on every tool call and turn end, so the README
  says not to install it there.

### 6. What is not being done

- Nothing in `ui/review/`, the hooks, or `build-review` changes.
- CRLF is never written, and a managed repository gets no
  `.gitattributes` from docz.
- No installer, `winget`, or Scoop manifest. `mise` and the zip are
  the two paths.

<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. How does docz meet CRLF checkouts?

- a. Keep the LF-only rule and make the repository say so: `docz init`
  writes a `.gitattributes` line, `docz validate` warns when it is
  missing, and `--fix` converts a file. No parser or writer changes,
  and an editor that saves CRLF still breaks docz until someone fixes
  the file.
- b. Read CRLF and write back what was read. Every writer that splices
  bytes learns two line endings; the most code and the most risk.
- **c. Read CRLF and always write LF, converting the whole file on a
  write.** No `.gitattributes` is needed in a managed repository, and
  a file an editor saved with CRLF still works. Under `core.autocrlf`
  git stores LF either way, so the commit shows no line-ending change;
  only a repository that committed CRLF on purpose sees whole-file
  diffs. Seventeen readers and writers stop rejecting `\r`, and
  DESIGN-0005 Decision 7 is amended.
- d. Other.

> **Resolved 2026-12-03: (c).** It has to work for everyone without
> setup, and a rule the user must configure git to satisfy does not.

### 2. What is supported on native Windows?

- a. The CLI and the `docz` and `docz-html` plugins first, docz-review
  in a later release.
- b. Everything in one release.
- **c. The CLI, the library, and the two skill plugins; docz-review
  documented as WSL-only.**
- d. Other.

> **Resolved 2026-12-03: (c).** docz-review is optional, and its
> Windows work cannot be checked without a Windows machine. The three
> questions that followed from supporting it (the lock, the hooks, the
> state directory) are dropped.

### 3. Which architectures?

- **a. `amd64` and `arm64`.** *(recommendation)* Both compile today,
  and the other platforms ship both. Only `amd64` is tested, since the
  hosted Windows runners are x64.
- b. `amd64` only, since Windows on ARM runs it under emulation.
- c. Other.

> **Resolved 2026-12-03: (a).** Both are released; `amd64` is the one
> CI tests.

### 4. Where do paths become forward-slashed?

- **a. In the library: `repo.RelPath` and every report.**
  *(recommendation)* One rule, the same on every host, the JSON
  agrees without touching `cmd/`, and the existing goldens hold on
  Windows.
- b. In `cmd/` only, on the JSON DTOs. The library and the text output
  keep the host's separator, a library consumer converts for itself,
  and the Windows job needs its own text goldens or a normaliser.
- c. Other.

> **Resolved 2026-12-03: (a).** A path docz reports is slash-separated
> on every host.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [ADR-0002](../adr/0002-docz-is-an-api-package-whose-first-consumer-is-the-cli.md):
  docz is a library whose first consumer is its CLI
- [DESIGN-0005](../design/0005-status-set-cli-primitive.md) Decision 7:
  writers reject CR line endings
- [DESIGN-0024](../design/0024-docz-review-a-blocking-review-page-for-agent-written-documents.md)
  and
  [IMPL-0027](../impl/0027-docz-review-the-cli-contract-the-review-page-the-binary-and-the.md):
  docz-review, its state directory and lock
- [`pkg/doczcore/config/paths.go`](../../pkg/doczcore/config/paths.go):
  the repo-relative path rules
- [`pkg/doczcore/validate/file.go`](../../pkg/doczcore/validate/file.go):
  `file.crlf`
- [`pkg/doczcore/repo/repo.go`](../../pkg/doczcore/repo/repo.go):
  `RelPath`
- [`ui/review/`](../../ui/review/): `state.ts`, `main.ts`, `docz.ts`,
  and `arm.ts`, the server's operating-system surface
- [`plugins/docz-review/hooks/`](../../plugins/docz-review/hooks/):
  `hooks.json`, `arm.sh`, `stop.sh`
- [`.goreleaser.yml`](../../.goreleaser.yml) and
  [`ui.just`](../../ui.just) (`build-review`)
- [Claude Code setup](https://code.claude.com/docs/en/setup.md): Git
  for Windows is optional (read 2026-12-03, as are the four below)
- [Claude Code tools reference](https://code.claude.com/docs/en/tools-reference.md):
  the PowerShell tool
- [Claude Code hooks](https://code.claude.com/docs/en/hooks.md):
  `shell`, matchers, `if`, `timeout`
- [Claude Code plugins reference](https://code.claude.com/docs/en/plugins-reference.md):
  `${CLAUDE_PLUGIN_ROOT}`
- [Claude Code plugin troubleshooting](https://code.claude.com/docs/en/plugins/troubleshooting.md):
  hooks on Windows, the exec form

<!--docz:references:end-->
