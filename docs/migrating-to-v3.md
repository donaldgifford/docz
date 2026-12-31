# Migrating from docz v2 to v3

v3 is a breaking release for **Go library consumers**. It is being cut as a
beta line (`v3.0.0-beta.N`), and this guide grows with each beta: a change
to a package's path or shape is listed here in the beta that makes it.

- [CLI users](#cli-users): nothing to do yet.
- [Go library consumers](#go-library-consumers): a new module path and
  moved packages.
- [Server operators](#server-operators): nothing to do yet.

The reason for the release is in
[ADR-0006](adr/0006-docz-v3-ends-the-v1-shape-freeze-and-splits-the-general-tree.md),
and the plan is
[IMPL-0038](impl/0038-the-schema-files-the-generator-and-one-lenient-read.md).

## What stays the same

- **Repositories need no changes.** A v2 `.docz.yaml` and its documents load
  unchanged.
- **The CLI's behaviour is still pinned to v1.2.2** by the parity suite, with
  the differences v2 already allowed.
- **The CLI's JSON output and docz-api's HTTP contract** do not change with
  the cut.
- **v2 is still maintained.** Fixes go to the `release/v2` branch until
  v3.0.0, and security fixes for six months after.

## CLI users

Nothing changes in `v3.0.0-beta.1`. Install it the way you install any
release:

```bash
mise use -g github:donaldgifford/docz@v3.0.0-beta.1
```

From `v3.0.0-beta.3` three warnings are new: `checklist.unread`,
`ordered.unread`, and `field.unread`, each for a section with content its
reader reads nothing from. None is an error, so a run that passed still
passes; a `--strict` run fails on any warning and so on these.
`docz explain <code>` says what each means, and `docz schema` prints the
schema a document is checked against.

From `v3.0.0-beta.4` `docz validate` checks `.docz.yaml` too, and prints
what it finds before any document, as `.docz.yaml:line code detail`:

- `config.key.unknown`, a warning, for a key docz does not read, such as
  a misspelt `typez:`.
- `config.type.removed`, a warning, for a `types.plan` block, which has
  been a custom type since v2. A custom type of your own is not reported.
- `config.theme.unknown`, a warning, for an `html.theme` docz does not
  have.
- `config.access.unset`, a warning, for a file that names no scope under
  `access:`. docz-api refuses a private repository without one, and the
  CLI cannot know whether yours is private. `access: {scopes:
  [public:read]}` is what `docz init` writes.
- `config.block.missing`, an error, for a file with no `docs_dir` or no
  `types:` block written out. docz-api refuses such a repository.
- `config.invalid` and `config.unparseable`, errors. `docz validate`
  reports every one and exits 1, where it stopped at the first before.

The warnings fail a `--strict` run, so a CI gate on `docz validate
--strict` may need the `access:` block added. Every other command prints
what it printed before. `docz validate --format json` carries the
findings as a `config` array and counts them in `errors` and `warnings`;
its schema is version 1.2. One schema file is new:
`api/schema/docz-config.schema.json` is a JSON Schema for `.docz.yaml`,
for an editor.

## Go library consumers

### The module path

The module is `github.com/donaldgifford/docz/v3`. Change `/v2` to `/v3` in
every import and in `go.mod`:

```bash
go get github.com/donaldgifford/docz/v3@v3.0.0-beta.1
```

A consumer that stays on `/v2` is unaffected and keeps receiving v2 fixes.

### Two package trees

`pkg/` is now two trees below the type packages:

- **`pkg/doczcore/`** is the general tree: code that knows nothing of docz's
  document types, config, or frontmatter. It imports only itself and the
  standard library.
- **`pkg/docz/`** is docz's own: its config, its frontmatter, its templates,
  and the repository operations.

The type packages (`pkg/rfc`, `pkg/adr`, `pkg/design`, `pkg/impl`,
`pkg/investigation`, `pkg/runbook`), `pkg/layout`, `pkg/wiki`, `pkg/theme`,
and `pkg/export/...` have not moved.

### Moved packages

| v2 | v3 |
| --- | --- |
| `pkg/doczcore/config` | `pkg/docz/config` |
| `pkg/doczcore/document` | `pkg/docz/document` |
| `pkg/doczcore/doctemplate` | `pkg/docz/doctemplate` |
| `pkg/doczcore/index` | `pkg/docz/index` |
| `pkg/doczcore/repo` | `pkg/docz/repo` |
| `pkg/doczcore/validate` | Split in three: `pkg/doczcore/finding`, `pkg/doczcore/check`, `pkg/docz/validate` |
| `pkg/doczcore/docwrite` (`Create` and its types) | `pkg/docz/doccreate` |
| `pkg/doczcore/docwrite` (status and task state) | Unchanged |
| `pkg/doczcore/docparse`, `kinds`, `toc` | Unchanged |

Two packages are new: `pkg/doczcore/docfile` and `pkg/doczcore/finding`.

### Moved names

| v2 | v3 |
| --- | --- |
| `document.NormalizeLineEndings` | `docfile.NormalizeLineEndings` |
| `document.ErrNoFrontmatter` | `docfile.ErrNoFrontmatter` |
| `document.ErrUnsupportedLineEndings` | `docfile.ErrUnsupportedLineEndings` |
| `docwrite.ErrUnsupportedLineEndings` | `docfile.ErrUnsupportedLineEndings` |
| `config.FileMode`, `config.DirMode` | `docfile.FileMode`, `docfile.DirMode` |
| `validate.Finding` | `finding.Finding` |
| `validate.Severity`, `validate.Error`, `validate.Warning` | `finding.Severity`, `finding.Error`, `finding.Warning` |
| `validate.Schema`, `validate.SchemaRegion` | `check.Schema`, `check.SchemaRegion` |
| `validate.SchemaFromMarkers` | `check.SchemaFromMarkers` |
| `validate.CodeRegionInferred`, `validate.CodeMarkerSpelling` | `check.CodeRegionInferred`, `check.CodeMarkerSpelling` |
| `validate.Document`, `validate.Options` | The same names, in `pkg/docz/validate` |
| `docwrite.Create`, `CreateOptions`, `CreateResult` | `doccreate.Create`, `CreateOptions`, `CreateResult` |
| `docwrite.Render`, `Rendered`, `NextNumber` | `doccreate.Render`, `Rendered`, `NextNumber` |

Every type package's `Validate` returns `[]finding.Finding` where it
returned `[]validate.Finding`. The type is the same struct with the same
JSON.

### Changed shapes

- **`validate.Options.Schema` is a `check.Schema`.** Build it with
  `check.SchemaFromMarkers` as before.
- **`check.Document` and `check.Options` are new.** They are the general
  rules alone: markers, regions, the kind catalogue's content rules, the
  ToC, and the lone carriage return. `check.Options` has no `Type` and no
  `Filename`, and `check.Document` reports nothing about frontmatter.
  `validate.Document` runs it and adds docz's frontmatter rules, so its
  findings are what v2's were, in the same order.
- **`Config.Validate` returns `[]finding.Finding` and nothing else**
  (`v3.0.0-beta.4`), where it returned warning strings and the first
  error. An error is a finding with that severity, coded
  `config.invalid`; the warnings are `config.type.custom` and
  `config.theme.unknown`, worded as before. Every block is checked, so
  two wrong blocks are two findings. `config.FirstError(findings)` gives
  the one error back for a caller that only asks whether the
  configuration is usable:

  ```go
  // v2
  if _, err := cfg.Validate(); err != nil { … }
  // v3
  if err := config.FirstError(cfg.Validate()); err != nil { … }
  ```

  The error no longer wraps `ErrInvalidAccess`, `ErrInvalidAPIPath`,
  `ErrInvalidSync`, or `ErrInvalidChangelogFile`. A finding's `Kind` is
  the key it is about (`access`, `api`, `sync`, `changelog`, `docs_dir`,
  `types.<name>`, `html.theme`), which is what to match on.
- **`config.Check(raw, CheckOptions)` is new.** It is `ParseBytes` and
  `Validate` for a caller holding the file's bytes: the same findings on
  the lines their keys are written at, plus an unknown key, a `plan`
  block, a file that does not parse, and a required block that is not
  written out. `CheckOptions.Private` makes a missing scope an error.
  `config.Keys()` is the tree of keys it checks against.
- **`finding.Sort` is exported**, for a caller that appends findings from
  more than one tier and wants them in document order.
- **There is one line-ending error.** `document.ErrUnsupportedLineEndings`
  and `docwrite.ErrUnsupportedLineEndings` were the same value under two
  names; `docfile.ErrUnsupportedLineEndings` is that value.

### Code constants

From `v3.0.0-beta.2` every code constant is generated from the schema
files under `schema/`, and its name is the code's own words: `Code`, then
each word of the code, with a type's prefix left out of its own package.
The code strings do not change, so a consumer that matches on the string
needs no edit.

The core's codes are constants in `pkg/doczcore/finding`, where they were
string literals or constants spread over three packages:

| v2 | v3 |
| --- | --- |
| `validate.CodeRegionInferred` | `finding.CodeRegionInferred` |
| `validate.CodeMarkerSpelling` | `finding.CodeMarkerSpelling` |
| `repo.CodeSchemaUnresolved` | `finding.CodeSchemaUnresolved` |
| `repo.CodeTemplateUnresolved` | `finding.CodeTemplateUnresolved` |
| `repo.CodeTemplateRender` | `finding.CodeTemplateRender` |
| `repo.CodeToCStale` | `finding.CodeTocStale` |

`pkg/rfc`, `pkg/adr`, `pkg/design`, and `pkg/investigation` keep every
name. Two packages rename:

| Package | v2 | v3 |
| --- | --- | --- |
| `impl` | `CodeDuplicateToken` | `CodePhaseDuplicateToken` |
| `impl` | `CodeNoHeading` | `CodePhaseNoHeading` |
| `impl` | `CodeNoTasks` | `CodePhaseNoTasks` |
| `impl` | `CodeNoTitle` | `CodePhaseNoTitle` |
| `impl` | `CodeVerifyNoCommand` | `CodeTaskVerifyNoCommand` |
| `impl` | `CodeSkippedNoNote` | `CodeTaskSkippedNoNote` |
| `runbook` | `CodeDuplicateToken` | `CodeProcedureDuplicateToken` |
| `runbook` | `CodeNoTitle` | `CodeProcedureNoTitle` |
| `runbook` | `CodeNoSteps` | `CodeProcedureNoSteps` |
| `runbook` | `CodeNoSymptom` | `CodeScenarioNoSymptom` |
| `runbook` | `CodeNoOwner` | `CodeOverviewNoOwner` |
| `runbook` | `CodeBadDate` | `CodeLastVerifiedBadDate` |
| `runbook` | `CodeBadPR` | `CodeLastVerifiedBadPr` |
| `runbook` | `CodeBadCommit` | `CodeLastVerifiedBadCommit` |
| `runbook` | `CodeNoVerifier` | `CodeLastVerifiedNoVerifier` |
| `runbook` | `CodeExtraRows` | `CodeLastVerifiedExtraRows` |
| `runbook` | `CodeNotVerified` | `CodeLastVerifiedMissing` |

`finding.Codes()` lists every code with its severity, the schema version
it arrived in, a summary, and a fix; `finding.LookupCode(code)` returns one
entry and `finding.SeverityOf(code)` its severity.

### Telemetry names

docz-api's OpenTelemetry tracer names carry the module path, so each is now
`github.com/donaldgifford/docz/v3/internal/...`. A dashboard or a sampling
rule that matches on the instrumentation scope name needs the same edit.

## Server operators

Nothing changes in `v3.0.0-beta.1` beyond the version numbers: the images
are `docz-api:3.0.0-beta.1` and `docz-site:3.0.0-beta.1`, and the chart
carries the same version. A beta is opt-in; `latest` stays on v2 until
v3.0.0.

From `v3.0.0-beta.4` the server checks a repository's `.docz.yaml` with
the code `docz validate` runs. What it refuses a repository for, and the
codes and messages the ingest page shows, are unchanged; a key the
server does not read is now one of an ingest's warnings.
