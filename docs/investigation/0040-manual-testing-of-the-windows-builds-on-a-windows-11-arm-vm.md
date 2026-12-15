---
id: INV-0040
title: "Manual testing of the Windows builds on a Windows 11 Arm VM"
status: Open
author: Donald Gifford
created: 2026-12-15
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0040: Manual testing of the Windows builds on a Windows 11 Arm VM

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
  - [What this does and does not prove](#what-this-does-and-does-not-prove)
  - [1. The VM](#1-the-vm)
  - [2. Git](#2-git)
  - [3. Both builds](#3-both-builds)
  - [4. The pass, once per build](#4-the-pass-once-per-build)
  - [5. What to look at by hand](#5-what-to-look-at-by-hand)
  - [6. The mise install](#6-the-mise-install)
  - [7. The plugins in Claude Code](#7-the-plugins-in-claude-code)
- [Environment](#environment)
- [Findings](#findings)
  - [What CI had already shown](#what-ci-had-already-shown)
  - [What is still unknown](#what-is-still-unknown)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

Does `docz` `v2.8.0-beta.1` work for a person on a real Windows desktop, in
the ways CI on a Windows runner cannot show: the arm64 build, both shells, an
install with mise on Arm, and the `docz` and `docz-html` plugins in Claude
Code?

<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

Yes. Everything CI could check passed on an x64 Windows runner, and nothing
in the Windows work depends on the architecture or the shell. The two places
most likely to surprise are the ones nothing has exercised at all: the arm64
binary, which has never been run, and docz-html's `PowerShell(...)`
permissions in Claude Code.

<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

**Triggered by:** IMPL-0034, DESIGN-0030, and the open release pull
request #252.

Windows support for the CLI and the library merged in pull request #242 and
shipped in the pre-release `v2.8.0-beta.1` on 2026-12-06. What that work
showed, all of it on GitHub's `windows-latest` runner, which is x64:

- `go test ./cmd/... ./pkg/... ./api/...` is green.
- `test/windows/roundtrip.ps1` is green: a repository docz scaffolded,
  checked out again under `core.autocrlf=true`, with `validate --strict`,
  `status set`, `update`, `inspect`, and `export html` run on the result.
- `verify-windows-install.yml` is green on the beta: mise chose
  `docz_windows_amd64.zip` by its name, and the zip downloaded by hand held
  `docz.exe` alone.

What nobody has done is use it. This investigation is the plan for that, on
a Windows 11 Arm virtual machine in UTM on an Apple Silicon Mac.

**The plan has not been run.** It was written on 2026-12-06 and set aside on
2026-12-15. The release pull request, #252, is open and labelled `minor`;
merging it cuts `v2.8.0`. Whether to merge it before this is run is a
decision for whoever picks either one up.

<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

The UTM and Windows setup steps come from UTM's own guide and were not run
while writing this. The docz commands were checked against the CLI's help,
and the expected results come from what CI showed. About an hour, most of it
the ISO download and Windows setup.

### What this does and does not prove

**It proves** Windows behaviour: paths, CRLF line endings, file handling,
PowerShell and `cmd`, and the `.exe` starting and running.

**It does not prove** the amd64 build on x64 hardware. On an Arm VM that
build runs under Windows' x64 emulation, which is a fair functional test for
a Go CLI. CI already covers the amd64 build on real x64.

### 1. The VM

1. Install UTM: `brew install --cask utm`.
2. Download the **Windows 11 Enterprise evaluation, Arm64** ISO from
   Microsoft. It runs for 90 days and needs a short registration form. The
   consumer Arm64 ISO also works; avoid Home, which insists on a Microsoft
   account.
3. In UTM: **+**, **Virtualize**, **Windows**. Tick **Install Windows 10 or
   higher** and **Install drivers and SPICE tools**, and browse to the ISO.
   8 GB of memory, 4 cores, a 64 GB disk, no shared directory.
4. Run it and press a key at **Press any key to boot from CD or DVD**. Go
   through the installer with **I don't have a product key** and a
   **Custom** install onto the one empty disk.
5. For a local account, choose **Sign-in options**, then **Domain join
   instead**, at the sign-in screen. Reported to work on Pro and Enterprise;
   not tested here. Set a password.
6. Install the UTM guest tools from the mounted CD if they did not install at
   first login, and restart. They carry the network driver.
7. Shut down and take a snapshot named `clean` (`utmctl snapshot --help`), so
   each pass starts from a known state.

Known problems from UTM's guide: Windows may claim to be offline until the
guest tools are in, and a black screen during install is cured by ejecting
the guest tools ISO, finishing the install, and mounting it again.

### 2. Git

In PowerShell in the VM:

```powershell
winget install --id Git.Git -e
```

Open a new PowerShell, then set `user.name` and `user.email` with
`git config --global`. docz uses `user.name` as a new document's author.

**Leave `core.autocrlf` at Git for Windows' default of `true`.** It is what a
Windows user has, and CRLF in, LF out is the behaviour under test. Confirm
it with `git config --get core.autocrlf`.

### 3. Both builds

```powershell
mkdir C:\docz-test
cd C:\docz-test

$base = "https://github.com/donaldgifford/docz/releases/download/v2.8.0-beta.1"
curl.exe -LO "$base/docz_windows_arm64.zip"
curl.exe -LO "$base/docz_windows_amd64.zip"
curl.exe -LO "$base/checksums.txt"

foreach ($f in "docz_windows_arm64.zip", "docz_windows_amd64.zip") {
  $hash = (Get-FileHash $f -Algorithm SHA256).Hash.ToLower()
  if (Select-String -Path checksums.txt -Pattern "$hash  $f" -SimpleMatch -Quiet) {
    "OK    $f"
  } else {
    "FAIL  $f  $hash"
  }
}

Expand-Archive .\docz_windows_arm64.zip -DestinationPath .\arm64
Expand-Archive .\docz_windows_amd64.zip -DestinationPath .\amd64

.\arm64\docz.exe version
.\amd64\docz.exe version
```

Both should print `docz 2.8.0-beta.1 (commit: 820443a4)`. It is `version`,
a subcommand: `docz --version` fails with `unknown flag`.

1. Use `curl.exe`, with the `.exe`. Plain `curl` in older PowerShell is an
   alias for a different command.
2. Call each build by its full path, and put neither on the `PATH` yet, so it
   is always clear which one ran.
3. The `.exe` files are not Authenticode signed. After a download with a
   browser, SmartScreen may block one; **More info**, then **Run anyway**.
   Note the prompt, since users will see it.

### 4. The pass, once per build

Each build gets a fresh repository, so one build's output cannot hide the
other's bugs.

```powershell
foreach ($arch in "arm64", "amd64") {
  $docz = "C:\docz-test\$arch\docz.exe"
  $repo = "C:\docz-test\repo-$arch"

  mkdir $repo | Out-Null
  cd $repo
  git init

  & $docz version
  & $docz init
  & $docz config
  & $docz create adr "Use Windows for testing"
  & $docz create rfc "A proposal with spaces in the title"
  & $docz create inv "An investigation"
  & $docz list
  & $docz update
  & $docz validate
  & $docz validate --strict
  & $docz status set adr ADR-0001 Accepted
  & $docz inspect ADR-0001 --format json
  & $docz export html ADR-0001
  git status
}
```

What to expect:

1. **`validate --strict` exits non-zero** on new documents, on any operating
   system. A new RFC's empty alternatives section is a warning
   (`rfc.alternatives.empty`), and `--strict` fails on warnings. Run the same
   commands on a Mac and compare the findings, not the exit code.
2. **`Created ADR: C:\docz-test\...`** is an absolute path in Windows
   spelling, on purpose. Every other path docz reports, in text or in JSON,
   is relative to the repository and forward-slashed.
3. **`export html`** writes
   `build\html\adr\0001-use-windows-for-testing.html` under the repository.
   Open it with `start` and check it renders with no network.

### 5. What to look at by hand

1. **Paths.** Output shows `docs/adr/...`, never `docs\adr\...`, apart from
   the `Created` line. Check the `path` in `inspect --format json` and the
   links in the README index tables.
2. **Arguments in Windows spelling.** `docz inspect` given
   `docs\adr\0001-use-windows-for-testing.md` finds the document, and the
   `path` it reports is still forward-slashed.
3. **Line endings.** Commit, delete `docs\`, and run `git checkout -- docs`.
   `git ls-files --eol docs` should then read `i/lf w/crlf` on every line.
   After that:
   - `docz list`, `docz validate`, and `docz inspect` work, and leave every
     file's bytes alone, still CRLF.
   - `docz status set`, and a `docz update` with something to change, rewrite
     the file whole in LF.
   - No file ever holds both endings; `git ls-files --eol docs` would show
     `w/mixed`. That was the bug before 2.8.0.
   - `git diff --stat` after a status change shows one line in the document
     and one in its README.
4. **Idempotence.** Run `docz update` twice. The second run changes nothing.
5. **A path with a space.** Repeat in `C:\docz-test\my repo`.
6. **Both shells.** Repeat a few commands in `cmd.exe`. docz prints no colour
   and no escape codes, so the part worth checking is Unicode: create a
   document with an accented or non-Latin title and read `docz list` in both
   shells.
7. **The author default.** `docz create` with no `--author` uses
   `git config user.name`.
8. **The global config.** docz reads `.docz.yaml` from the home directory,
   `%USERPROFILE%\.docz.yaml` on Windows. Set an author default there and
   check `docz config` shows it.
9. **On the `PATH`.** Last, put one `docz.exe` in a directory on the `PATH`
   and run plain `docz` from another drive or directory.

### 6. The mise install

```powershell
mise use -g github:donaldgifford/docz@2.8.0-beta.1
mise exec -- docz version
```

The version is pinned because `@latest` does not give a beta. What to look
at is whether mise chooses `docz_windows_arm64.zip` on this VM; it prints the
asset it downloaded. On the x64 runner it chose the amd64 zip by name, with
no asset pattern. Install mise first by whatever its install page gives for
Windows.

### 7. The plugins in Claude Code

With Claude Code installed in the VM and docz on the `PATH`:

```text
/plugin marketplace add donaldgifford/docz
/plugin install docz@docz
/plugin install docz-html@docz
```

1. **docz** (2.2.0): ask it to create a document and to list them. The skills
   run the `docz` binary, so this mostly shows the binary is found.
2. **docz-html** (0.3.2): ask for an HTML page of one document. Its
   permissions name `PowerShell(docz export html *)` and
   `PowerShell(docz validate *)`, and that spelling has never been exercised.
   Note whether Claude Code asks permission for those two commands or runs
   them.
3. **Do not install docz-review** in the VM. It has no Windows build and its
   hooks would fail on every turn. It is WSL only.

<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

Planned, not yet stood up.

| Component | Version / Value |
| --------- | --------------- |
| Host | An Apple Silicon Mac |
| Hypervisor | UTM, from Homebrew's cask |
| Guest | Windows 11 Enterprise evaluation, Arm64 |
| Guest hardware | 8 GB memory, 4 cores, 64 GB disk |
| Git | Git for Windows, `core.autocrlf=true` |
| docz | `v2.8.0-beta.1`, commit `820443a4`: `docz_windows_arm64.zip` and `docz_windows_amd64.zip` |
| Plugins | `docz` 2.2.0, `docz-html` 0.3.2 |

<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

None yet: the plan has not been run. What is recorded here is what was
already known when it was written.

### What CI had already shown

On pull request #242 and on the `v2.8.0-beta.1` tag, on an x64 Windows
runner:

- The Windows job's first run failed seven tests in `config`, `repo`, and
  `wiki`. Each was a test assuming a Unix host, and none was a fault in the
  code. IMPL-0034's Phase 1 table lists them.
- After those were fixed the job was green, the round trip included, and it
  is now enforced.
- The install check passed on the beta, by mise and from the zip.

### What is still unknown

- Whether the arm64 build runs at all. It is built and released, and has
  never been executed.
- Whether mise picks the arm64 asset on Windows on Arm.
- How docz reads in `cmd.exe`, and with a Unicode title in either shell.
- Whether the two plugins work in Claude Code on Windows, and whether
  docz-html's `PowerShell(...)` permissions match what Claude Code runs.

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Inconclusive. The plan is written and has not been run.

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

Run sections 3 to 7 before `v2.8.0` is cut, or decide to cut it on CI's
evidence and run this afterwards. The first is safer for the arm64 build,
which is the one asset with no evidence behind it.

- A bug found here is fixed in a `dont-release` pull request, and a second
  beta carries it for a re-test.
- If the arm64 build cannot be shown to work and nobody will test it, drop
  it from `.goreleaser.yml` instead of shipping it unrun.
- Record what is found under Findings, and set this document to `Concluded`.

<!--docz:recommendation:end-->

<!--docz:references:start-->
## References

- [IMPL-0034](../impl/0034-windows-support-for-the-docz-cli-and-library.md),
  the implementation plan, with the Windows job's results
- [DESIGN-0030](../design/0030-windows-support-for-the-docz-cli-and-library.md),
  the design
- [INV-0039](0039-windows-support-for-the-client-side.md), the investigation
  that started the work
- [Pull request #242](https://github.com/donaldgifford/docz/pull/242), the
  Windows work
- [Pull request #252](https://github.com/donaldgifford/docz/pull/252), the
  open release pull request for `v2.8.0`
- [The `v2.8.0-beta.1` release](https://github.com/donaldgifford/docz/releases/tag/v2.8.0-beta.1)
- [UTM's Windows guide](https://docs.getutm.app/guides/windows/)
- [UTM scripting with `utmctl`](https://docs.getutm.app/scripting/scripting/)
- [Windows 11 Enterprise evaluation](https://www.microsoft.com/en-us/evalcenter/evaluate-windows-11-enterprise)

<!--docz:references:end-->
