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

`v3.0.0-beta.1` is the first v3 release. Install it the way you install
any release:

```bash
mise use -g github:donaldgifford/docz@v3.0.0-beta.1
```

Three warnings are new: `checklist.unread`,
`ordered.unread`, and `field.unread`, each for a section with content its
reader reads nothing from. None is an error, so a run that passed still
passes; a `--strict` run fails on any warning and so on these.
`docz explain <code>` says what each means, and `docz schema` prints the
schema a document is checked against.

`docz validate` checks `.docz.yaml` too, and prints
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

With the schema versions, `docz init` writes `schema_version` at the end
of `.docz.yaml`, `docz config` prints it, and `docz version` prints the
schema set's version on a second line. A file without the key is at
version 1 and nothing about it changes; see
[Schema versions](#schema-versions).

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

### New: one call for the model and the findings

Each type package has `Read`, and `pkg/doccheck`
checks a document by its type's name. Nothing is removed: `Parse` and
`Validate` are as they were.

```go
// The model and every finding, from one parse. A document Parse would
// reject is a zero Doc and the findings that say why.
doc, findings := impl.Read(content, impl.ReadOptions{
    Type:        cfg.Types["impl"], // statuses, id prefix and width
    Filename:    path,              // "" skips the filename rule
    MinHeadings: cfg.TOC.MinHeadings,
})

// The findings alone, when the type is a name from a config.
findings = doccheck.Check(typeName, content, doccheck.Options{})
```

`ReadOptions{}` reads against the type's built-in schema. `Read`'s
findings are `validate.Document`'s and the package's `Validate`'s
together, in document order, so a caller that ran both and sorted them
can call `Read` instead. `doccheck.Check` returns no model; a name that
is not a built-in type's gets the general and frontmatter findings.
`layout.Problem` gains `Code`, which `layout.Build` leaves empty.

### Changed shapes

- **`validate.Options.Schema` is a `check.Schema`.** Build it with
  `check.SchemaFromMarkers` as before.
- **`check.Document` and `check.Options` are new.** They are the general
  rules alone: markers, regions, the kind catalogue's content rules, the
  ToC, and the lone carriage return. `check.Options` has no `Type` and no
  `Filename`, and `check.Document` reports nothing about frontmatter.
  `validate.Document` runs it and adds docz's frontmatter rules, so its
  findings are what v2's were, in the same order.
- **`Config.Validate` returns `[]finding.Finding` and nothing else**,
  where it returned warning strings and the first error. An error is a finding with that severity, coded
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

### Generated type packages

A type package's kind constants and heading table are written by the
generator from `schema/<type>.hcl` (`headings_gen.go`), and so is its
`Doc` struct (`doc_gen.go`), for all six types. The types a `Doc` holds
(`impl.Phase` and `Task`, `runbook.Procedure`, `Scenario`, and `Step`,
and the rest) are hand-written and unchanged.

- **`pkg/adr`: `apidiff` reports no difference.** Every exported name,
  type, and signature is what it was.
- **`adr.Doc`'s last two fields changed places.** `References` is now
  before `OpenQuestions`, the order the sections have in the template. A
  keyed literal and every field access are unaffected. An unkeyed
  `adr.Doc{…}` literal no longer compiles as written, and code that walks
  the struct by reflection sees the new order.
- **`pkg/rfc`, `pkg/design`, `pkg/investigation`: `apidiff` reports no
  difference**, and the same kind of reordering applies. A `Doc`'s
  fields follow the template's section order: `rfc.Doc` ends
  `References`, `OpenQuestions`; `design.Doc` ends `OpenQuestions`,
  `References`, `Decisions`; `investigation.Doc` ends `Recommendation`,
  `References`, `OpenQuestions`, `Decisions`.
- **`pkg/impl`, `pkg/runbook`: `apidiff` reports no difference.**
  `impl.Doc` ends `Dependencies`, `References`, `OpenQuestions`,
  `Decisions`. `runbook.Doc` has `LastVerified` before `Overview`, where
  the template has the section; the rest is in the order it was.
- **`Headings()` is unchanged for every type**: the generated tables
  equal the hand-written ones entry for entry.
- **Doc comments are the schema's.** The text `go doc` prints for `Doc`,
  `Consequences`, and their fields comes from the `doc` attributes in
  `schema/adr.hcl`.

### Code constants

Every code constant is generated from the schema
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

### Schema versions

The set of rules has a version, an integer that starts at 1.
`finding.SchemaVersion` is the newest one a build knows, `docz schema`
and `docz version` print it, and each code's section in
[the code reference](reference/codes.md) says which version its rule
arrived in (`Since`).

A repository states the version it is held to with `schema_version` in
`.docz.yaml`. A file with no such line is at 1, and `docz init` writes
the version of the docz that ran it.

- **A rule newer than the repository's version is a warning there**,
  whatever its severity, with `(an error at schema version N)` at the
  end of its detail. `docz validate` prints one more line when that
  happened, naming the key to raise, and its JSON has
  `document_schema_version` and, when any finding was lowered, `lowered`
  (`schema_version` in that output is still the output's own shape).
- **To adopt newer rules**, raise `schema_version` to the number
  `docz schema` prints, run `docz validate`, and fix what is now an
  error.
- **A version this docz does not know** is `config.schema-version.unknown`,
  a warning, and the repository is read at the newest version it does
  know. Zero or less is `config.invalid`.
- **A release note names the version when it moves**: which rules arrived
  or became errors, and that a repository keeps its old result until it
  raises the key. A new warning needs no new version. Every rule in
  v3.0.0 is at version 1, so nothing changes for a repository that
  states none.

For a Go caller: `Config.SchemaVersion` is the stated value and
`Config.EffectiveSchemaVersion()` the one to use.
`ReadOptions.SchemaVersion` carries it through each type package's `Read`
and `pkg/doccheck` (zero lowers nothing), `repo.Validate` and
`repo.ValidateDocument` resolve at the repository's version, and
`ValidateReport.Resolve(version)` is for a caller that appends findings
of its own. `finding.Resolve(findings, version)` is the rule itself.

### Telemetry names

docz-api's OpenTelemetry tracer names carry the module path, so each is now
`github.com/donaldgifford/docz/v3/internal/...`. A dashboard or a sampling
rule that matches on the instrumentation scope name needs the same edit.

## Server operators

The images are `docz-api:3.0.0-beta.1` and `docz-site:3.0.0-beta.1`, and
the chart is `2.0.0-beta.1`. A beta is opt-in; `latest` stays on v2 until
v3.0.0.

The server checks a repository's `.docz.yaml` with
the code `docz validate` runs. What it refuses a repository for, and the
codes and messages the ingest page shows, are unchanged; a key the
server does not read is now one of an ingest's warnings.


The server also checks each document it ingests, as
`docz validate` would, against the repository's own configuration. A
document with errors is still stored and served. The ingest writes one
`WARN` line for it, `document has errors`, with `repo`, `path`,
`errors`, and `codes`, and the layout endpoint lists each error in
`problems` with a `code` (OpenAPI 1.11.0; the field is optional and
additive). Nothing in the line quotes the document.
