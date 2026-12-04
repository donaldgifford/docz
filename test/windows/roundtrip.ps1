#!/usr/bin/env pwsh
#
# The round trip through a CRLF checkout (DESIGN-0030 part 3.3,
# IMPL-0034 Phase 4).
#
# The unit tests prove docz handles CRLF bytes. This proves the thing a
# person on Windows does, with the real git and the built binary: a
# repository docz scaffolded is committed, checked out again by a git with
# core.autocrlf=true, and every command still works on what comes back.
#
# It fails on the first command that exits non-zero, on a checkout that is
# not CRLF, on a reported path holding a backslash, on a document docz wrote
# that still holds a carriage return, and on a diff larger than the two
# lines the status change is.
#
# Usage, from anywhere:
#
#   pwsh test/windows/roundtrip.ps1                  # builds ./cmd/docz
#   pwsh test/windows/roundtrip.ps1 -Docz C:\bin\docz.exe
#
# It needs git and, unless -Docz names a binary, Go. It writes only under a
# temporary directory, which it removes.

[CmdletBinding()]
param(
    # A docz binary to test in place of one built from this checkout.
    [string]$Docz = ''
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

# Invoke-Step runs a native command, echoes it, and throws when it exits
# non-zero. PowerShell does not stop on a native command's exit code by
# itself, so every git and docz call goes through here.
function Invoke-Step {
    param(
        [Parameter(Mandatory)][string]$Exe,
        [Parameter(Mandatory)][string[]]$Arguments
    )

    Write-Host "> $(Split-Path -Leaf $Exe) $($Arguments -join ' ')"

    & $Exe @Arguments

    if ($LASTEXITCODE -ne 0) {
        throw "$(Split-Path -Leaf $Exe) $($Arguments -join ' ') exited $LASTEXITCODE"
    }
}

# Assert-ForwardSlashed fails when a path docz reported in JSON holds a
# backslash. It reads the text and not the decoded value: in JSON a
# backslash is always written as an escape, so one inside a path, dir, or
# out value is a backslash docz reported.
function Assert-ForwardSlashed {
    param(
        [Parameter(Mandatory)][string]$Json,
        [Parameter(Mandatory)][string]$From
    )

    $found = [regex]::Matches($Json, '"(path|dir|out)"\s*:\s*"[^"\\]*\\[^"]*"')

    if ($found.Count -gt 0) {
        $found | ForEach-Object { Write-Host "  $($_.Value)" }

        throw "$From reported a path holding a backslash"
    }

    Write-Host "ok: no path in $From holds a backslash"
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..' '..')).Path
$temp = Join-Path ([IO.Path]::GetTempPath()) ('docz-roundtrip-' + [Guid]::NewGuid().ToString('N'))
$work = Join-Path $temp 'repo'
$html = Join-Path $temp 'html'

New-Item -ItemType Directory -Path $work | Out-Null

try {
    if ($Docz -eq '') {
        $Docz = Join-Path $temp 'docz.exe'

        Push-Location $repoRoot

        try {
            Invoke-Step 'go' @('build', '-o', $Docz, './cmd/docz')
        }
        finally {
            Pop-Location
        }
    }
    else {
        $Docz = (Resolve-Path $Docz).Path
    }

    Push-Location $work

    try {
        # A repository as Git for Windows leaves one: autocrlf on. It is set
        # here and not assumed, so the script means the same thing on a
        # machine configured otherwise. safecrlf is off only to keep git's
        # "LF will be replaced by CRLF" warnings out of the log.
        Invoke-Step 'git' @('init', '--quiet', '.')
        Invoke-Step 'git' @('config', 'core.autocrlf', 'true')
        Invoke-Step 'git' @('config', 'core.safecrlf', 'false')
        Invoke-Step 'git' @('config', 'user.name', 'roundtrip')
        Invoke-Step 'git' @('config', 'user.email', 'roundtrip@example.invalid')
        Invoke-Step 'git' @('config', 'commit.gpgsign', 'false')

        Invoke-Step $Docz @('init')

        $createdJson = (Invoke-Step $Docz @('create', 'rfc', 'Probe', '--format', 'json')) -join "`n"
        Assert-ForwardSlashed -Json $createdJson -From 'docz create'

        $rfc = ($createdJson | ConvertFrom-Json).path

        # A new RFC has an empty alternatives section, which is a warning and
        # so a failure under --strict on any host. Write one, and refresh the
        # table of contents for its heading, so that the committed document
        # is clean and anything validate reports after the checkout is about
        # the checkout.
        $placeholder = '<!-- What other approaches were evaluated and why were they rejected? -->'
        $alternative = "### Do nothing`n`nRejected: the round trip needs a document to carry through a checkout."
        $text = [IO.File]::ReadAllText((Join-Path $work $rfc))

        if (-not $text.Contains($placeholder)) {
            throw "$rfc has no alternatives placeholder; the RFC template changed and this script must follow it"
        }

        [IO.File]::WriteAllText((Join-Path $work $rfc), $text.Replace($placeholder, $alternative))

        Invoke-Step $Docz @('update')
        Invoke-Step $Docz @('validate', '--strict')

        Invoke-Step 'git' @('add', '--all')
        Invoke-Step 'git' @('commit', '--quiet', '--message', 'probe')

        # The checkout a Windows user gets: every file under docs/ written
        # again by git, with CRLF.
        Remove-Item -Recurse -Force (Join-Path $work 'docs')
        Invoke-Step 'git' @('checkout', '--', 'docs')

        # Asserted before anything below runs, so that a git that stopped
        # converting cannot make the rest pass by accident.
        $eol = @(Invoke-Step 'git' @('ls-files', '--eol', '--', 'docs'))
        $notCRLF = @($eol | Where-Object { $_ -notmatch '^i/lf\s+w/crlf\s' })

        if ($eol.Count -eq 0) {
            throw 'git tracks nothing under docs/'
        }

        if ($notCRLF.Count -gt 0) {
            $notCRLF | ForEach-Object { Write-Host "  $_" }

            throw 'the checkout is not CRLF; core.autocrlf did not convert these files'
        }

        Write-Host "ok: all $($eol.Count) files under docs/ are checked out CRLF"

        Invoke-Step $Docz @('validate', '--strict')
        Invoke-Step $Docz @('status', 'set', 'rfc', 'RFC-0001', 'Proposed')
        Invoke-Step $Docz @('update')

        $inspectJson = (Invoke-Step $Docz @('inspect', 'RFC-0001', '--format', 'json')) -join "`n"
        Assert-ForwardSlashed -Json $inspectJson -From 'docz inspect'

        Invoke-Step $Docz @('export', 'html', 'RFC-0001', '--out', $html)

        if (-not (Test-Path (Join-Path $html 'rfc' '0001-probe.html'))) {
            throw 'docz export html wrote no page for RFC-0001'
        }

        # CRLF in, LF out: the document docz changed is written whole in LF.
        if ([IO.File]::ReadAllBytes((Join-Path $work $rfc)) -contains 13) {
            throw "$rfc still holds a carriage return after docz wrote it"
        }

        Write-Host "ok: $rfc is LF after docz wrote it"

        # What git sees is the status line in the document and its row in
        # the index, one line each. The table of contents was current, so
        # it is not in the diff; a whole file here would mean docz changed
        # lines it had no reason to.
        Invoke-Step 'git' @('diff', '--stat')

        $numstat = @(Invoke-Step 'git' @('diff', '--numstat')) -join "`n"
        $want = @("1`t1`t$rfc", "1`t1`tdocs/rfc/README.md") -join "`n"

        if ($numstat -ne $want) {
            throw "git diff --numstat is:`n$numstat`nwant:`n$want"
        }

        Write-Host 'ok: the diff is the status line and its index row'
    }
    finally {
        Pop-Location
    }

    Write-Host 'round trip passed'
}
finally {
    # git's object files are read-only on Windows, which -Force covers.
    Remove-Item -Recurse -Force $temp -ErrorAction SilentlyContinue
}
