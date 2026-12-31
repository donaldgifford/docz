# docz — library and CLI recipes
#
# The Go half of the repository: build, test, the parity and consumer
# suites, corpus validation, lint, docs, licences, and release plumbing.
# Imported by the root justfile (ADR-0004 Decision 4). The api/ and ui/
# halves land as api.just and ui.just when those services move in.

## Project

project_name  := "docz"
project_owner := "donaldgifford"
go_package    := "github.com/" + project_owner + "/" + project_name

# module_path is the import path with its major-version suffix. The v3 line
# ships as .../docz/v3 (ADR-0006), and ldflags must name that path
# or the version injection silently no-ops — a `-X` on a path no package has
# is ignored without a word.
module_path := go_package + "/v3"

## Directories

build_dir := "build"
bin_dir   := build_dir + "/bin"

# bin is the binary the parity suite drives. Override it to replay the
# goldens against a release build instead of the local one:
#   just bin=/path/to/docz parity
bin := bin_dir / project_name

coverage_out := "coverage.out"

## Version injection

commit_hash := `git rev-parse --short HEAD 2>/dev/null || echo unknown`
version     := `git describe --tags --always --dirty 2>/dev/null || echo dev`

## Tooling

goimports_local  := "github.com/" + project_owner
allowed_licenses := "Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause,ISC,MPL-2.0"
# segmentio/asm (the MCP SDK's JSON codec's dependency) is MIT No Attribution,
# a licence go-licenses' classifier does not know, so it reports no licence at
# all. Keep the ignore in step with license-check.yml.
license_ignore := "github.com/segmentio/asm"

# ─── Build ──────────────────────────────────────────────────────────

# Build everything (core)
[group('build')]
build: build-core

# Build the CLI binary into build/bin/docz
[group('build')]
build-core:
    @mkdir -p {{ bin_dir }}
    @go build -ldflags "-X {{ module_path }}/cmd.Version={{ version }} -X {{ module_path }}/cmd.Commit={{ commit_hash }}" \
        -o {{ bin_dir }}/{{ project_name }} ./cmd/{{ project_name }}
    @echo "✓ Core binaries built"

# Remove build artifacts and the Go build cache
[group('build')]
clean:
    @rm -rf {{ bin_dir }}/
    @rm -f {{ coverage_out }}
    @go clean -cache
    @find . -name "*.test" -delete
    @echo "✓ Build artifacts cleaned"

# ─── Run ────────────────────────────────────────────────────────────

# Build then run the CLI: just run list adr
[group('run')]
run *args: build
    @{{ bin }} {{ args }}

# ─── Test ───────────────────────────────────────────────────────────

# Run all tests with the race detector
[group('test')]
test:
    @go test -v -race ./...

# Run all tests (alias of test)
[group('test')]
test-all: test

# Run tests for a single package: just test-pkg ./pkg/impl
[group('test')]
test-pkg pkg:
    @go test -v -race {{ pkg }}

# Run tests with a coverage profile written to coverage.out
[group('test')]
test-coverage:
    @go test -v -race -coverprofile={{ coverage_out }} ./...

# Run tests and open the HTML coverage report
[group('test')]
test-report:
    @go test -coverprofile={{ coverage_out }} ./...
    @go tool cover -html={{ coverage_out }}

# Run the external-module consumer smoke test (separate go.mod)
[group('test')]
test-consumer:
    @cd test/consumer && go test ./...

# ─── Confluence export, live (IMPL-0023 Open Question 9) ───────────

# Round trip a page against the real site in ~/.config/docz/atlassian.env
[group('test')]
export-live:
    #!/usr/bin/env bash
    set -euo pipefail
    env_file="${DOCZ_ATLASSIAN_ENV:-$HOME/.config/docz/atlassian.env}"
    if [ ! -r "$env_file" ]; then
        echo "no credentials at $env_file" >&2
        exit 2
    fi
    set -a; source "$env_file"; set +a
    export DOCZ_LIVE_SPACE="${DOCZ_LIVE_SPACE:-${CONFLUENCE_SPACE_KEY:-}}"
    go test -tags live -count=1 -run TestLive -v ./pkg/export/confluence/
    echo "✓ Confluence live round trip"

# Force-push the Confluence live fixtures to their GitHub repositories (all, or the ones named)
[group('test')]
confluence-fixtures-push *repos:
    #!/usr/bin/env bash
    set -euo pipefail
    root=test/live/confluence/fixtures
    owner="${DOCZ_FIXTURE_OWNER:-donaldgifford}"
    repos="{{ repos }}"
    if [ -z "$repos" ]; then
        repos=$(find "$root" -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | sort)
    fi
    sha=$(git rev-parse --short HEAD)
    for r in $repos; do
        if [ ! -d "$root/$r" ]; then
            echo "no fixture $root/$r" >&2
            exit 2
        fi
        tmp=$(mktemp -d)
        cp -R "$root/$r/." "$tmp/"
        git -C "$tmp" init -q -b main
        git -C "$tmp" add -A
        git -C "$tmp" commit -q -m "fixture: reset from docz@$sha"
        git -C "$tmp" push -q --force "https://github.com/$owner/$r.git" main
        rm -rf "$tmp"
        echo "✓ $r"
    done

# ─── Functional parity (IMPL-0018 Phase 0) ─────────────────────────

# The release the goldens are captured from. Goldens come from this tag and
# from nowhere else: regenerating them from a v2 build would make the suite
# agree with whatever it happens to be measuring.
parity_tag := "v1.2.2"

# Deliberately the unversioned path: the capture installs the v1.2.2 binary,
# and v1 tags live at github.com/donaldgifford/docz, not at /v2.
parity_pkg := go_package + "/cmd/" + project_name

# Replay the parity goldens (bin=<path> to drive another binary)
[group('parity')]
parity: build
    @DOCZ_PARITY_BIN="{{ absolute_path(bin) }}" go test -tags parity -count=1 ./test/parity/...
    @echo "✓ Parity goldens replay against {{ bin }}"

# Capture parity goldens from the v1.2.2 release binary
[group('parity')]
parity-capture:
    #!/usr/bin/env bash
    set -euo pipefail
    bin="${DOCZ_PARITY_BIN:-}"; tmp=""
    if [ -z "$bin" ]; then
        tmp=$(mktemp -d)
        echo "  installing {{ parity_pkg }}@{{ parity_tag }}"
        GOBIN="$tmp" GOFLAGS= go install {{ parity_pkg }}@{{ parity_tag }}
        bin="$tmp/{{ project_name }}"
    fi
    echo "  capturing from $bin ($("$bin" version))"
    DOCZ_PARITY_BIN="$bin" go test -tags parity -count=1 ./test/parity/... -update
    [ -n "$tmp" ] && rm -rf "$tmp" || true
    echo "✓ Goldens captured into test/parity/testdata (record provenance in test/parity/README.md)"

# ─── Plugin evals ──────────────────────────────────────────────────
#
# Runs a plugin's eval suite (plugins/<name>/evals/) with `claude plugin
# eval`, against this checkout's docz: build/bin goes first on PATH for the
# scaffold scripts, which copy docz to where the sandboxed agent finds it
# (plugins/docz-html/evals/fixture/setup.sh says why). Every run is a
# claude child on your own credential, so this is local only and not in
# `ci`. Extra arguments pass through: --case, --runs, --ablation none, -j 4.

# Run a plugin's eval suite against this checkout's docz
[group('test')]
plugin-eval plugin *args: build
    @PATH="{{ absolute_path(bin_dir) }}:$PATH" claude plugin eval plugins/{{ plugin }} --scaffold --trust-plugin --no-publish --allow-tools "Bash(docz *)" Edit {{ args }}

# Check that Codex installs every plugin and lists every skill (needs codex)
[group('test')]
plugin-codex:
    @bun test ./plugins/tests/codex.test.ts

# ─── Corpus validation (IMPL-0018 Phase 5) ─────────────────────────
#
# Non-strict on purpose (DESIGN-0015, IMPL-0018 Open Question 7): errors fail
# the build, warnings print and do not. The older hand-written documents carry
# warnings this repository has not finished paying down, and gating on them
# would make every unrelated change wait for that work.

# Validate this repository's own docs against their schemas
[group('validate')]
validate: build
    @{{ bin }} validate
    @echo "✓ docs/ validates against its schemas"

# Lint the markdown docz writes: a scaffolded repository under default rules and this repository's config
[group('lint')]
lint-generated: build
    #!/usr/bin/env bash
    set -euo pipefail
    root="$PWD"
    docz="$root/{{ bin }}"
    # Resolved here: mise picks a tool's version by working directory, and
    # the scaffold below is outside this repository's mise.toml.
    if command -v mise >/dev/null; then
        mdl="$(mise which markdownlint-cli2)"
    else
        mdl="$(command -v markdownlint-cli2)"
    fi
    work="$(mktemp -d)"
    repo="$work/repo"
    mkdir "$repo"
    cd "$repo"
    # docz warns about the custom type on every command; show its output
    # only when a command fails.
    run() { "$docz" "$@" >"$work/docz.out" 2>&1 || { cat "$work/docz.out" >&2; exit 1; }; }
    git init -q .
    run init
    # A repository docz init just wrote passes docz's strictest check (#112).
    run validate --strict
    # Every type that writes markdown: the runbook on, and a custom type with
    # no template, which resolves the generic template and index header.
    awk '/^  runbook:$/ { rb = 1 } rb && /enabled: false/ { sub(/false/, "true"); rb = 0 } { print }
        /^types:$/ { print "  frameworks:\n    enabled: true\n    dir: frameworks\n    id_prefix: \"FW\"\n    id_width: 4\n    statuses: [Draft, Active]" }' \
        .docz.yaml > "$work/docz.yaml"
    mv "$work/docz.yaml" .docz.yaml
    # Titles long enough that every index row and ToC entry passes 80
    # characters, short enough that the H1 does not (IMPL-0025 question 3).
    for t in rfc adr design impl investigation runbook frameworks; do
        run create "$t" "A sample $t document for the markdownlint gate"
    done
    # docparse's anchors.md, filed as an RFC with a ToC region, so the ToC
    # docz writes for every slug case is what MD051 checks.
    {
        printf -- '---\nid: RFC-0002\ntitle: "Anchors"\nstatus: Draft\nauthor: lint-generated\ncreated: 2026-01-01\n---\n\n'
        awk '/^# / && !done { print; print ""; print "<!--toc:start-->"; print "<!--toc:end-->"; done = 1; next } { print }' \
            "$root/pkg/doczcore/docparse/testdata/anchors.md"
    } > docs/rfc/0002-anchors.md
    run update
    run wiki init
    run template override impl
    echo '{}' > "$work/defaults.markdownlint.json"
    for config in "$work/defaults.markdownlint.json" "$root/.markdownlint.yaml"; do
        if ! "$mdl" --config "$config" 'docs/**/*.md' >"$work/lint.out" 2>&1; then
            cat "$work/lint.out" >&2
            echo "✗ docz output fails markdownlint with $config; scaffold kept at $repo" >&2
            exit 1
        fi
    done
    rm -rf "$work"
    echo "✓ docz output passes markdownlint (default rules and .markdownlint.yaml)"

# ─── Lint & format ─────────────────────────────────────────────────

# Run golangci-lint
[group('lint')]
lint:
    @golangci-lint run ./...

# Run golangci-lint with --fix
[group('lint')]
lint-fix:
    @golangci-lint run --fix ./...

# Format code with gofmt and goimports
[group('lint')]
fmt:
    @gofmt -s -w .
    @goimports -w -local {{ goimports_local }} .

# ─── Documentation ─────────────────────────────────────────────────

# Initialize docz in the repository
[group('docs')]
docs-init: build
    @{{ bin }} init

# Update all document indexes
[group('docs')]
docs-update: build
    @{{ bin }} update

# List all documents
[group('docs')]
docs-list: build
    @{{ bin }} list

# Show the resolved configuration
[group('docs')]
docs-config: build
    @{{ bin }} config

# Vendor mermaid for docz export html from ui/node_modules, at the
# version ui/bun.lock pins (IMPL-0028 question 1). Run `just ui install`
# first; gzip -n keeps the file byte-stable across runs.
[group('build')]
vendor-mermaid:
    #!/usr/bin/env bash
    set -euo pipefail
    src=ui/node_modules/mermaid/dist/mermaid.min.js
    if [ ! -f "$src" ]; then
        echo "✗ $src is missing; run: just ui install" >&2
        exit 1
    fi
    gzip -9 -n -c "$src" > pkg/export/html/assets/mermaid.min.js.gz
    echo "✓ mermaid $(sed -n 's/.*"version": "\(.*\)".*/\1/p' ui/node_modules/mermaid/package.json | head -1) vendored"

# Generate pkg/theme's charcoal and docz themes from the design system in
# ui/node_modules, at the version ui/bun.lock pins (DESIGN-0028 §11).
# Run `just ui install` first. A bump of the package is the lockfile,
# this recipe, and the export's goldens (go test ./... -update) in one
# pull request; `just ui gen-charcoal-check` and a Go test in pkg/theme
# hold the file to it.
[group('build')]
gen-charcoal:
    #!/usr/bin/env bash
    set -euo pipefail
    src=ui/node_modules/@donaldgifford/design-system/tokens.json
    if [ ! -f "$src" ]; then
        echo "✗ $src is missing; run: just ui install" >&2
        exit 1
    fi
    cd ui && bun scripts/gen-charcoal.ts

# Generate everything tools/schemagen writes from schema/: the code
# catalogue and the core's constants in pkg/doczcore/finding, each type
# package's codes_gen.go, and docs/reference/codes.md (IMPL-0038). Run it
# after any edit to a schema file and commit the result.
[group('build')]
gen-schema:
    @go run ./tools/schemagen -schema schema -root .

# Fail when a generated file differs from what schema/ says it should be.
# The generator builds every file in memory and compares; it writes nothing.
[group('lint')]
gen-schema-check:
    @go run ./tools/schemagen -schema schema -root . -check

# hclkit's CLI at the version go.mod pins, run from the module (IMPL-0038
# Open Question 14): there is no second pin to keep in step.
hclkit := "go run github.com/donaldgifford/hclkit/cmd/hclkit"

# Fail when a schema file is not in hclkit's canonical format. To
# rewrite: go run github.com/donaldgifford/hclkit/cmd/hclkit fmt schema/*.hcl
[group('lint')]
schema-fmt:
    @{{ hclkit }} fmt --check schema/*.hcl tools/schemagen/lint.hcl

# Lint the schema files' top-level shape against tools/schemagen/lint.hcl
[group('lint')]
schema-lint:
    @{{ hclkit }} lint --schema tools/schemagen/lint.hcl schema/*.hcl

# ─── License compliance ────────────────────────────────────────────

# Check dependency licenses against the allow list
[group('license')]
license-check:
    @go-licenses check ./... --allowed_licenses={{ allowed_licenses }} --ignore={{ license_ignore }}

# Generate a CSV report of all dependency licenses
[group('license')]
license-report:
    @go-licenses report ./... --template=.github/licenses-csv.tpl --ignore={{ license_ignore }}

# ─── Release ───────────────────────────────────────────────────────

# Validate the goreleaser config
[group('release')]
release-check:
    @goreleaser check

# Snapshot release locally (no publish, no sign)
[group('release')]
release-local:
    @goreleaser release --snapshot --clean --skip=publish --skip=sign

# Betas are cut by hand from a main merge commit (ADR-0002 Decision 6), and
# prerelease.yml triggers on the v*-beta.* tag. A release is cut by label
# (release.yml); a non-beta tag pushed here triggers no workflow.

# Tag and push a beta: just release v2.1.0-beta.1
[group('release')]
release tag:
    @git tag -a {{ tag }} -m "Release {{ tag }}"
    @git push origin {{ tag }}
