# CLAUDE.md: CI and releases

Loaded when a session works under this directory. The repository's map is the root `CLAUDE.md`.

## Releases

The fourteen packages this repo made public on the v2 line were **experimental
through the `v2.0.0-beta.N` tags** (ADR-0002 Decision 7) and are **stable from
v2.0.0**: the cut removed each one's `EXPERIMENTAL` doc-comment paragraph
(#135), so semver covers them as it covers the rest. The five promoted at
v1.0.0 — `config`, `document`, `docparse`, `docwrite`, `toc` — stay frozen at
their v1 shapes, ADR-0003's removal of `plan` from the catalogue excepted.

**v2.0.0 was cut by label** (`major`, through `release.yml`'s
`pr-semver-bump`, which bumps `2.0.0-beta.9` to `2.0.0`), and releases are by
label from there; `release.yml` publishes the images and, when it cut a tag,
`charts/docz`. A non-beta tag pushed by hand triggers no workflow. The
**betas were hand-cut**: every PR carried `dont-release`, and a beta was
`just release v2.0.0-beta.N` from the merge commit. `prerelease.yml` triggers on the `v*-beta.*` tag and
goreleaser's `prerelease: auto` marks the GitHub release. The same tag builds
both binaries (docz-api's archives carry a syft SBOM) and its `publish-image`
job calls `ghcr.yml` to push `ghcr.io/donaldgifford/docz-api` and the chart;
ECR stays behind `vars.ECR_PUBLISH_ENABLED`. The image tag is metadata-action's
`{{version}}`, which strips the `v`, so the chart's `appVersion` is **bare**
(`2.0.0-beta.3`) — a `v`-prefixed default 404s on pull, and the chart's
bare-semver test says so.

**The v3 line** (ADR-0006, IMPL-0038) is cut as v2's was: every pull
request to `main` carries `dont-release`, a beta is
`just release v3.0.0-beta.N` from the merge commit with `charts/docz` bumped
to the beta first, and v3.0.0 comes from a `major`-labelled pull request. The
freeze above ends for v3: a package under `pkg/` may move or change shape
between betas, each change goes in `docs/migrating-to-v3.md`, and the shapes
settle again at v3.0.0. **Do not put `major`, `minor`, or `patch` on a pull
request to `main` before then**: `pr-semver-bump` would cut a release from
the v3 tree.

**v2 is maintained on `release/v2`**, cut from `main` at v2.11.0: fixes only
until v3.0.0, security fixes for six months after (IMPL-0038 question 17).
**Nothing runs there yet.** Every workflow triggers on `main` (`ci.yml`,
`codeql.yml`, `license-check.yml` on pull requests to it; `release.yml` and
`changelog-regen.yml` on pushes to it), a workflow is read from the branch
that was pushed, and a non-beta tag pushed by hand triggers none. The first
v2 fix therefore needs, on `release/v2` itself and before the fix:
`release/v2` added to the `branches` of `ci.yml`'s `pull_request` and of
`release.yml`'s `push`, and a check that `pr-semver-bump` bumps from the
newest `v2.*` tag and not from a `v3.0.0-beta.N` one, which sorts higher. If
it does not, cut the v2 tag by hand and publish with a `workflow_dispatch`.
The fix is made on `release/v2` first and forward-ported to `main` by hand,
since the packages it touches have moved.

- **A rule added as an error, or a warning made an error, needs a new
  schema version** (IMPL-0038 Phase 6, DESIGN-0033 §6). Raise `version` in
  `schema/core.hcl` by one, give the rule that number as `since`, run
  `just gen-schema`, and say in the release notes which rules arrived or
  became errors and that a repository keeps its old result until it
  raises `schema_version` in `.docz.yaml`. A new warning, or an error
  made a warning, needs no new version. The loader fails for a `since`
  above `version`, and `docz init` writes the new number by itself.

## Publishing and path filters

- **Three components publish from one tag.** Bake has `-api` and `-ui` target
  families, and `ghcr.yml`/`ecr.yml` take a `component` input
  (`api`|`ui`|`chart`) resolved in one table. `api` and `ui` are images only,
  with `-` for the chart fields, and `chart` is `charts/docz` alone, with `-`
  for the image fields: the image job skips without a tag and the chart job
  without a chart dir. `prerelease.yml` calls each component, so a
  `v*-beta.*` tag pushes the `docz-api` and `docz-site` images and the `docz`
  chart. **Charts publish only on a release**: `release.yml` calls component
  `chart` only when `bump-version` cut a tag (`skipped != 'true'`), so a
  `dont-release` merge publishes none (IMPL-0021 OQ 2), while a release cut
  by label — v2.0.0 — publishes the chart beside the images (#140).
  **Each GHCR package needs its own Actions access grant** for this repository
  (`docz-site`, `docz-api`, and `charts/docz` each need one); without it the
  push fails `403 write_package`, and granting it after the first 403 and
  re-running the job is the expected path. `charts/docz` is bumped once per
  release, before the tag, and its `appVersion` is bare semver.
- **CI stays path-filtered** (ADR-0004 OQ 4, revisited as DESIGN-0017 OQ 7).
  The `ui` job runs on `ui/**`, `ui.just`, `Dockerfile.ui`,
  `api/openapi.yaml`, `api/cli/**`, `pkg/theme/**`, `pkg/layout/testdata/**`
  (the layout model's goldens, which `ui/src/layout/rail.types.test.ts`
  reads), and `pkg/export/html/layout.go` (the tab table
  `old-tabs.test.ts` holds its copy to), and the corpus
  `ui/src/layout/parity.test.tsx` draws and compares with the exporter's
  golden pages (`pkg/*/testdata/**`, `pkg/export/html/testdata/**`,
  `test/parity/fixtures/**`), so a spec or CLI-schema change runs
  both halves; `ui-e2e` also runs on the `go` filter, since its docz-review
  spec drives a docz it builds. The `go` filter includes
  `ui/e2e/fixtures/review-**`, which `cmd/review_fixture_test.go` reads,
  the two JSON files under `ui/src/mocks/__generated__/` that
  `internal/httpapi` writes (`layouts.json` and `hostile-layouts.json`,
  IMPL-0036), and
  `ui/bun.lock`, which `pkg/theme` and `pkg/export/html` hold `charcoal.css`,
  `docz.css`, and the vendored mermaid to (so a lockfile bump runs the Go tests), and
  the `plugin` job runs on `plugins/**`, `.claude-plugin/**`, and
  `ui/review/**`. **Revisit the filter
  the moment a Go change can break the UI other than through the spec** — an
  `//go:embed` of `ui/dist`, a shared generated file, a Go test that reads
  `ui/`. Until then the UI reaches the server only over the specced HTTP
  surface.
- **The Go jobs are path-filtered on PRs too** (reversing the "Go jobs are
  unfiltered" choice above). `dont-release` is on every v2 PR, Go or not, so
  the paths decide: Lint, Test Go, Security Scan, and Build run when the
  `changes` job's `go` filter matches, and Security Scan also on `ui` (Trivy
  scans its lockfile). The `go` filter is every Go *input*, not just `*.go`:
  `pkg/**` (embedded templates and schemas), `cmd/**`, `internal/**`,
  `api/**`, `test/**` (parity fixtures, goldens), `schema/**` and `tools/**`
  (the schema files and the generator, IMPL-0038), `**/go.{mod,sum}`, the
  justfiles, `.golangci.yml`, `.goreleaser.yml`, `mise.toml`, `sqlc.yaml`,
  and `ci.yml` itself. **Widen it when a Go job starts reading a new
  path.** Every push to `main` runs them unfiltered. One job, **Docs and
  repository checks**, runs on every PR: `just validate`, `just
  gen-schema-check schema-fmt schema-lint` (the generated
  `docs/reference/codes.md` is under `docs/`, so a docs-only PR can make it
  stale), plus `go test ./pkg/docz/repo/... ./test/archive/...
  ./test/catalogue/... ./pkg/theme/...`, because they read the
  real tree (the migration test runs over `docs/`, `test/archive` scans every
  tracked file and `.docz.yaml`, `test/catalogue` reads every tracked Go
  file, and `pkg/theme` reads `ui/bun.lock`), so a PR
  that skips Test Go can break them. Add any
  new test that reads the real tree to that job. CodeQL runs on PRs only for
  Go or `ui/` changes, and the licence check only for `go.mod`/`go.sum`. No
  check is required on `main`, so a skipped job never blocks a merge. Every
  job that runs `goreleaser-action` installs cosign first, so the action
  verifies the signature on the GoReleaser it downloads; the release itself
  is still GPG-signed.
- **`Test Go (Windows)`** (DESIGN-0030 part 3, IMPL-0034) runs on
  `windows-latest` under the same `go` filter as Test Go:
  `go test ./cmd/... ./pkg/... ./api/...`. It calls `go test` and not a
  recipe because the recipes are bash, and running docz's own tooling on
  Windows is not what is supported. It leaves out `./internal/...` (the
  server is not a Windows target), `test/parity` (it replays a v1.2.2
  binary that has no Windows build), and `test/consumer` and `test/archive`
  (neither tests anything that differs by host). Its first step fails when
  `git ls-files --eol` shows a CRLF working-tree file: the runner's git has
  `core.autocrlf=true`, the goldens are compared byte for byte, and the root
  `.gitattributes` (`* text=auto eol=lf`) is what keeps the checkout LF.
  After the unit tests a `pwsh` step runs `test/windows/roundtrip.ps1`
  (`test/CLAUDE.md`), the round trip through a CRLF checkout; the `go`
  filter's `test/**` already covers it.
  The job is enforced: it was `continue-on-error` until its first green
  run (pull request #242), and a red run now fails the workflow.
- **The Windows build** (DESIGN-0030 part 4, IMPL-0034 Phase 5).
  `.goreleaser.yml`'s `docz` build lists `windows` beside `linux` and
  `darwin`, for amd64 and arm64, and the `default` archive's
  `format_overrides` makes those two a zip: `docz_windows_amd64.zip` and
  `docz_windows_arm64.zip`, each holding `docz.exe` and nothing else. The
  SBOM, `checksums.txt`, and the GPG signature cover them through the
  existing steps, and the `Build` job's `goreleaser build --snapshot`
  builds them on every pull request. **`docz-api` has no Windows target,
  and docz-review's `extra_files` globs stay `linux` and `darwin`**: the
  CLI is the one thing released for Windows. `mise` picks an asset by the
  operating system and architecture in its name, so the archive's
  `name_template` is part of the install path; change it and the Windows
  install check has to pass again.
- **`verify-windows-install.yml`** (IMPL-0034 Phase 6) is that check, a
  reusable workflow `prerelease.yml` and `release.yml` each call after
  their `release` job (in `release.yml` only when a tag was cut), and one
  `workflow_dispatch` runs against any tag by hand. On `windows-latest`,
  with no checkout: `mise use -g github:donaldgifford/docz@<version>`
  (the tag without its `v`, pinned so a beta installs and `latest` is not
  what is tested), `docz version` held to `docz <version> (commit: …)`,
  `docz init` and `docz create rfc "Probe"` in a temporary directory, and
  then the README's manual path: `gh release download` of
  `docz_windows_amd64.zip`, `Expand-Archive`, the zip holding `docz.exe`
  alone, and the same version line. Each step sets
  `$PSNativeCommandUseErrorActionPreference`, since PowerShell does not
  stop on a native command's exit code by itself. arm64 is released and
  not installed anywhere: there is no hosted runner for it here.

## docz-api's CI notes

From docz-api's own `CLAUDE.md`; where it names `make`, read `just api`.

- **GitHub Actions is the only CI** — everything lives under
  `.github/workflows/`. There is **no `.forgejo/workflows/`**; the Forgejo
  mirror is aspirational, so don't assume a Forgejo-primary setup.
- `.github/workflows/ci.yml` runs on every push/PR: `Lint` (golangci-lint via
  the action, **not** `just lint`), `Test Go` (`just test-coverage` + Codecov),
  `Security Scan` (govulncheck + Trivy), and `Build` (goreleaser `--snapshot`
  + SBOM scan). Sibling workflows add CodeQL, license-check (`go-licenses`,
  which needs a root `LICENSE`), trufflehog (verified-only), a changelog drift
  check + auto-regen (`git-cliff` via `cliff.toml`; sync commits match
  `^chore.*changelog` and are skipped to stay idempotent), and a required
  semver label (`major`/`minor`/`patch`/`dont-release`) on PRs.
- **Renovate bumps versions; Dependabot opens security updates only.**
  Renovate (boop-bot, `renovate.json5`) owns routine bumps.
  `.github/dependabot.yml` sets `open-pull-requests-limit: 0`, which
  stops Dependabot's version updates and leaves its security updates
  on, for `gomod` and `github-actions`: the only ecosystems here it can
  open one for (Docker, Helm, and Bun have none). Both bots can open a
  PR for the same advisory (#202 beside #240 for chi); either arrives
  without a regenerated `CHANGELOG.md`, and Renovate's without a semver
  label, so it fails those checks until someone adds them.
  **GitHub's dependency graph does not read `ui/bun.lock`**, only
  `ui/package.json`'s direct dependencies, so a transitive npm advisory
  raises no Dependabot alert; Trivy's lockfile scan in `ci.yml` is what
  catches it (#243). `security.yml` runs the same Trivy scan weekly and
  on each push to `main`, uploads it to the Code Scanning tab (category
  `trivy`), and fails on a HIGH or CRITICAL finding, so an advisory
  against an untouched dependency surfaces within a week.
- **CodeQL's `go/log-injection` is excluded** in
  `.github/codeql/codeql-config.yml`. The server logs only through
  `log/slog` attributes with the JSON or text handler, and both escape a
  newline in a value, so the query's eighteen findings were false
  positives. A server package that writes a log line any other way
  (`fmt.Fprintf`, `log.Printf`) is the reason to take the exclusion out.
  The forge scaffold's lock files (`.forge-lock.hcl`,
  `.forge-lock.yaml`) are gone: nothing syncs this repository from a
  blueprint any more.
- `release.yml` fires only on `v*` tag push; `goreleaser` consumes
  `.goreleaser.yml` with `GITHUB_TOKEN` (the `GITEA_TOKEN`/`gitea_urls` path is
  stubbed for a future Forgejo mirror).
