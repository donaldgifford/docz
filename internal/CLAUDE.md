# CLAUDE.md: the server (`internal/`, `cmd/docz-api`)

Loaded when a session works under this directory. The repository's map is the root `CLAUDE.md`.

Per-feature notes load with their package: `api/CLAUDE.md` (the
OpenAPI contract), `internal/httpapi/CLAUDE.md` (index, changelog,
and pages endpoints), `internal/queue/CLAUDE.md` (failure logging and
queue self-heal), `internal/export/CLAUDE.md` (Confluence export),
`internal/oauth/CLAUDE.md` (scoped access and tokens), and
`internal/mcp/CLAUDE.md`. How each package was built, phase by phase
(ingest, search, queue, webhook, auth, sessions, telemetry, and the
old chart), with its gotchas, is `docs/archive/api/build-history.md`:
read the phase for a package before changing it. CI is in
`.github/CLAUDE.md` and the chart in `charts/docz/CLAUDE.md`.

The docz-api server arrived with its full history in IMPL-0019 Phase 2
(DESIGN-0016, ADR-0004): `cmd/docz-api/` is its binary, `internal/` its
library code, `api/` its OpenAPI contract, `charts/docz` its Helm chart (shared
with the site since IMPL-0021),
`deploy/api/` its compose stacks, and `Dockerfile.api` its image. Its recipes
live in `api.just` and run as `just api <recipe>` (`test`, `lint`, and `fmt` scoped to the server's
packages; release tagging, the licence check, and the gates are the root's;
the buildx recipes that were `docker.just` are its `[group('docker')]`). Its
planning documents are archived under `docs/archive/api/` and are **not
rewritten**: `test/archive` pins both that no tracked file outside `docs/`,
`testdata/`, and `CHANGELOG.md` names docz-api's old module path, and
that the five archived documents citing it still do (IMPL-0019 Phase 3).
`internal/ingest` parses a fetched `.docz.yaml` with `config.ParseBytes` — no
temp dir, no `$HOME` merge — and `internal/doczcontract` is gone: its one
surviving clause is `TestConfigLoadsFixtureManifest` in `internal/ingest`, and
`pkg/doczcore`'s own tests pin the rest. `.cliffignore` keeps the grafted
history out of `git-cliff`. The material below is docz-api's own `CLAUDE.md`
from the graft, headings demoted one level; where it names `make`, the
`Makefile`, `internal/doczcontract`, or `docs/` paths, read `just api`,
nothing, nothing, and `docs/archive/api/`.

## Go-specific conventions

- **`go.mod` go directive matches `mise.toml`** (which `Dockerfile.api`, `ui/go.mod`, and `test/consumer/go.mod` also pin). Bump
  both together — Renovate's Go updater handles `go.mod`; bump `mise.toml` in
  the same commit.
- **No `vendor/`**. Modules are resolved at build time; the Docker cache mount
  handles offline-ish builds.
- **`internal/` is a hard wall** — packages there can't be imported by other
  modules. Use it liberally; promote to a separate module only when something
  outside this repo actually needs it.
- **`slog` for structured logs**, not `log` or third-party loggers. Set the
  default handler in `main()` so library code doesn't have to thread loggers.
- **No `init()` for behavior**. `init()` runs at import time — it breaks test
  isolation and surprises future-you. Wire dependencies in `main()`.
- **Tests live next to the code** (`foo_test.go` alongside `foo.go`).
  Integration tests that need external services go under a
  `// +build integration` (or `//go:build integration`) tag and run via
  `go test -tags=integration ./...`.
- **Errors wrap with `%w`**: `fmt.Errorf("loading config: %w", err)`. Top of the
  call stack handles via `errors.Is` / `errors.As`.

## Gotchas

- **`go mod tidy` on first scaffold**: the post-create hook runs it
  automatically. If you skip hooks (`--no-hooks`), run it manually before the
  first `just build` or imports will be unresolved.
- **`goreleaser` v2 config**: the v1 → v2 migration moved `archives[].format` to
  `archives[].formats` (slice). If you copy a pre-v2 `.goreleaser.yml` from
  elsewhere, validate with `goreleaser check`.
- **Distroless `nonroot` UID is 65532**. If the binary needs to write state,
  mount a writable volume — the rootfs is read-only.
- **goreleaser + Forgejo**: the v6 action defaults to GitHub-shaped release
  URLs. The `gitea_urls` block in `.goreleaser.yml` is commented by default —
  uncomment for Forgejo releases, and ensure `GITEA_TOKEN` is set in repo
  Secrets (PAT with `write:repository`).

## Implementation (DESIGN-0001 / IMPL-0001)

The service is being built out per `docs/design/0001-*.md` (Approved) and
`docs/impl/0001-*.md` (the phased plan). Conventions established as the build
progresses:

- **Build/lint/test entry points are `just`** — `just build`, `just test`,
  `just lint`, `just fmt`. There is no `Makefile`; any "`make lint`/`make fmt`"
  instruction maps to the corresponding `just` recipe.
- **docz parsing library** is pinned at `github.com/donaldgifford/docz v1.2.2`
  (a plain `require`, no `replace`; bumped from `v1.2.0` per IMPL-0008 for
  the json-tagged config structs — every config field now carries a `json`
  tag mirroring its `yaml` tag in name and `omitempty`, so the marshaled
  `config_snapshot` serves `.docz.yaml` key spellings; guarded by contract
  clause **R11**, mirroring upstream DESIGN-0008 R11. The crossed `v1.2.1`
  is config-only — docz's own api-block dogfood merge. The v1.1.0→v1.2.0
  bump added the `api:` block surface — `APIConfig` + `ErrInvalidAPIPath` +
  `docparse.Title`, contract clause R10 per IMPL-0007; the v1.0.0→v1.1.0
  bump added the changelog surface — `ChangelogConfig` + `ParseChangelog`,
  contract clause R6 per IMPL-0005; the v0.5.0→v1.0.0 bump was INV-0001).
  The v1.2.0 bump crossed
  `v1.1.1`, which flipped the built-in PLAN type default to disabled — the
  IMPL-0007 fleet check confirmed every fleet manifest pins an explicit
  `types:` block, so no repo was exposed. `pkg/doczcore/docparse` imports
  with the alias `doczparse` (joining `doczcfg`/`doczdoc`). As of `v1.0.0` docz **no longer pulls
  `spf13/viper` transitively** (it moved `config.Load` to `yaml.v3`); `viper`
  (`v1.21.0`) is now a **standalone direct dep** used only by `internal/config`,
  so DESIGN-0001 Decision 2's "reuse viper from docz" rationale no longer holds.
  Import its packages with the **aliases `doczcfg` / `doczdoc`** everywhere, per
  DESIGN-0001 — this repo has its own `internal/config`, so the alias keeps "the
  docz library" unambiguous at every call site even in files that don't
  currently import `internal/config`. This deliberately overrides the generic
  "avoid import aliases" style rule.
- **`internal/doczcontract`** is a runtime-code-free package whose tests guard
  the pinned docz surface (R1–R5). If a docz bump breaks the contract, it fails
  here, not deep in ingest. Re-run after any docz version change.
- **Tests use the standard-library `testing` package only** — no testify or
  other assertion deps. Prefer table-driven tests; positional struct literals
  are fine for tables with ≤3 fields.
- **Secrets use `config.Secret`** (a `string` type that redacts on slog, `%s`,
  `%v`, `%+v`, `%#v`). Read the real value only via `.Reveal()` — every unwrap
  is explicit and greppable. Never log a raw credential.
- **`internal/config` is env-only** (`spf13/viper` + `AutomaticEnv`, no config
  file). `Load()` returns one `ErrInvalidConfig` listing **all** problems.
  Config value receivers are heavy — `AuthEnabled` uses a pointer receiver on
  purpose (gocritic `hugeParam`); don't flip it back to a value receiver.

## Reading from GitHub

`internal/githubapp` lists a repository over REST (repo, ref, recursive tree)
and reads its files over GraphQL in batches (`blobs.go`, IMPL-0035 Phase 2):
50 files or 2 MB each, by git SHA and never by path. Each text is hashed and
compared with the tree's SHA, because GraphQL gives text and silently alters a
file that is not UTF-8. Anything short of an exact match, and every file of a
batch that failed, is read again with one REST request, so GraphQL can only
make an ingest faster. `.docz.yaml` itself is read over REST, first. Values go in
query variables, never in the query text.

## What a `.docz.yaml` needs before it is ingested

`ingest.CheckConfig` is the one place that decides (IMPL-0035 Phase 3), and
`Run` calls it before it reads any document. `docs_dir` and `types` must be in
the file itself, since `ParseBytes` would fill them in, and a private
repository must also name a scope under `access:`. A refusal is a
`queue.ConfigError` with a code; the worker does not retry one, because only a
new commit can fix it. A test fixture an ingest reads therefore needs a
`types:` block.

## Hidden repositories and recorded outcomes

IMPL-0035 Phase 4. A `removed` or `deleted` webhook sets `repos.hidden_at` and
deletes nothing; only an admin's Remove deletes a `repos` row, and the next
successful ingest (`UpsertRepo`) clears the column.

- **Hidden means gone for every reader.** `ListRepos` and
  `ListRepoIDsForScopes` leave hidden rows out, but the allowed set they build
  is cached for `AUTHZ_CACHE_TTL`, so `resolveRepo` (`internal/httpapi`) and
  `repo` (`internal/mcp`) check `HiddenAt` themselves, and both searches
  subtract `ListHiddenRepoIDs` on every query. A new way to read a repository
  needs the same check. `TestE2EHiddenRepository` walks the OpenAPI document
  and the MCP tool list with a cache that never expires, and fails on a route or
  tool it does not know.
- `GetRepo` still returns a hidden row: the webhook and the worker need it.
- **`repo_ingests`** is a report of where each repository's ingest stands, for
  the admin page. The worker writes it (`internal/queue/outcome.go`): a failed
  write is logged and never fails the ingest, and nothing reads it to decide
  access. A repository nobody has seen a docz config in gets no row
  (`RecordIngest` with a nil `Config`).
- Only a `ConfigError`'s text is stored as it is. Every other error becomes a
  reason and a fixed sentence, because the raw text can hold a query or an
  address.

## The check for missed repositories

`internal/repocheck` (DESIGN-0031 §2, IMPL-0035 Phase 5) compares what the App
can see with what docz-api serves, reads the `.docz.yaml` of the rest in batches
of 50, and records what it finds in `repo_ingests`. **It runs only when an admin
asks**: nothing starts one at boot, on a timer, or from a webhook, and it
enqueues no ingest.

- **The rules about not writing over newer rows are in the SQL**
  (`UpsertCheckedRepo`, `DropCheckedRepo`, `MarkReposSeen`, `MarkRepoMissing`),
  each one statement, comparing `updated_at` with the check's `started_at`, both
  the database's clock. Do not read first and write after.
- **Hiding a registered repository takes two looks ten minutes apart**
  (`gone.go`), and only a 404 for the repository itself, behind a complete
  listing of an installation that is not suspended, is a look. An error means
  "not known" everywhere: it never drops a row.
- `ListRepositories` returns everything or an error, so a caller cannot mistake
  half a listing for all of it.
- The job (`internal/queue/check.go`) names no check: `Run` takes the unfinished
  row, and the partial unique index `repo_checks_one_unfinished` keeps that to
  one across replicas.
- **`internal/githubapp/githubtest`** is a GitHub for tests, over real HTTP: App
  installations, paged listings, renames, both GraphQL queries, and failures by
  path. Use it rather than a new stub transport.

## The admin endpoints

`internal/adminapi` (DESIGN-0031, IMPL-0035 Phase 6) is `/api/v1/admin/repos`,
mounted through `Handler.Mount`'s extras. Who gets in is in
`internal/oauth/CLAUDE.md`.

- They report on every tracked repository, whatever the caller may read, and
  must never return anything from inside a document.
- **`QueueIngest` marks before the job is enqueued**, because the worker could
  otherwise finish first and be overwritten; `UnqueueIngest` puts the old
  state back if the enqueue fails, unless something was written since.
- **`RemoveRepo` is the only code that deletes a `repos` row.** It judges the
  state under a row lock in the transaction that deletes, so a repository seen
  again a moment before is a 409. A search index that then cannot be purged is
  logged and not an error: nothing can reach what is left in it.
- Work after an accepted change uses a context the caller cannot cancel.
- `cmd/docz-api/routes.go` (`newSurface`) builds every route, so a test can
  serve what the server serves.

## Renovate

- `go.mod` updates are PR'd by Renovate's Go module manager.
- Container base images in `Dockerfile` are PR'd by the Docker manager.
- `mise.toml` versions are handled by a custom regex manager configured upstream
  in `donaldgifford/renovate-config`.
