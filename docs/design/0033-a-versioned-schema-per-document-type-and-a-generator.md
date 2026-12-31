---
id: DESIGN-0033
title: "A versioned schema per document type and a generator"
status: Draft
author: Donald Gifford
created: 2026-12-30
---

<!-- markdownlint-disable-file MD025 MD041 -->

# DESIGN-0033: A versioned schema per document type and a generator

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Overview](#overview)
- [Goals and Non-Goals](#goals-and-non-goals)
  - [Goals](#goals)
  - [Non-Goals](#non-goals)
- [Background](#background)
- [Detailed Design](#detailed-design)
  - [1. The schema file](#1-the-schema-file)
  - [2. Readers stay hand-written](#2-readers-stay-hand-written)
  - [3. Rules and the catalogue](#3-rules-and-the-catalogue)
  - [4. What the generator writes](#4-what-the-generator-writes)
  - [5. One lenient read](#5-one-lenient-read)
  - [6. Versions](#6-versions)
  - [7. The config](#7-the-config)
  - [8. Two package trees](#8-two-package-trees)
  - [9. Commands](#9-commands)
- [API / Interface Changes](#api--interface-changes)
- [Data Model](#data-model)
- [Testing Strategy](#testing-strategy)
- [Migration / Rollout Plan](#migration--rollout-plan)
- [Open Questions](#open-questions)
  - [1. What format is the schema file?](#1-what-format-is-the-schema-file)
  - [2. Can a repository write a schema for a custom type?](#2-can-a-repository-write-a-schema-for-a-custom-type)
  - [3. Where does a repository state its schema version?](#3-where-does-a-repository-state-its-schema-version)
  - [4. Is the version one number or one per type?](#4-is-the-version-one-number-or-one-per-type)
  - [5. How is the schema version tied to the module version?](#5-how-is-the-schema-version-tied-to-the-module-version)
  - [6. Where does the switch from a type name to its Read live?](#6-where-does-the-switch-from-a-type-name-to-its-read-live)
  - [7. Are the Go types generated?](#7-are-the-go-types-generated)
  - [8. Is an unknown key in .docz.yaml a warning or an error?](#8-is-an-unknown-key-in-doczyaml-a-warning-or-an-error)
  - [9. What does docz-api do with a document's findings?](#9-what-does-docz-api-do-with-a-documents-findings)
  - [10. Does --fix ever rewrite content?](#10-does---fix-ever-rewrite-content)
  - [11. Where do the generated pages live?](#11-where-do-the-generated-pages-live)
  - [12. Does each schema file live beside its type package or together?](#12-does-each-schema-file-live-beside-its-type-package-or-together)
  - [13. Does the general half move to its own repository?](#13-does-the-general-half-move-to-its-own-repository)
  - [14. Who sets the marker prefix?](#14-who-sets-the-marker-prefix)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:overview:start-->
## Overview

What a document type is, today, is written in five places by hand: a
marker skeleton, a heading table, a kind catalogue, a typed Go model, and
the OpenAPI schemas the reader is generated from. The codes `docz validate`
reports are string constants in eight files, with no list and no page
that says what one means.

This design makes one schema file per type the source and adds a
generator that writes the rest from it: the code catalogue and a page of
documentation per code, the schema as JSON for consumers that are not Go,
the document parts of the OpenAPI contract, the Go types, and the marker
skeletons. The schema has a version, a repository states the version it
is held to, and the config file (#272) is checked the same way.

The schema format, the generator, the readers, the findings, and the
writers are written with no docz concept in them, in a package tree of
their own. They stay in this repository. Keeping them separate means
that they could move to one of their own later, and another tool with
typed, structured markdown (fwsync is the example in mind) could then
write its schema files, generate its types, and import the same
readers.

It ships as docz v3. The split between general and docz code moves
packages, and generated types need not match the hand-written ones, so
the work is one breaking release and not a series of careful additions
to v2. The CLI, its JSON contracts, docz-api's HTTP contract, and every
document are unchanged by it.

It is the second of INV-0042's two recommendations. The first, PR #290,
set the rule this design builds on: a finding is an error when the
section is written so that docz cannot read it.

<!--docz:overview:end-->

## Goals and Non-Goals

<!--docz:goals:start-->
### Goals

- One source for what a type is: its regions, what each must hold, its
  statuses, and its rules.
- "This document conforms" is one function, and the CLI, docz-api, and
  the site all call it.
- Every code is in a catalogue with a severity, the version it arrived
  in, what it means, and how to fix it, and has a generated page.
- A consumer that is not Go (a plugin, donald-loop) reads the schema
  from a file, not from prose.
- A repository states the schema version it is held to, so a new rule
  does not break it on the day docz upgrades.
- `.docz.yaml` is checked by the same command, with findings and codes.
- The general half (generator, readers, findings, writers) knows nothing
  about docz, so it can be pulled out later without a redesign.

<!--docz:goals:end-->

<!--docz:non-goals:start-->
### Non-Goals

- A grammar language. How a numbered question or a checkbox task is read
  stays hand-written Go.
- Changing what the CLI prints or exits with, beyond the two new
  commands and the config findings.
- Rewriting a document's content to make it conform.
- New document types.
- An HCL or any other schema parser inside `pkg/`.
- A second repository. Nothing moves out of docz in this design.

<!--docz:non-goals:end-->

<!--docz:background:start-->
## Background

What exists, and where:

| What | Where | Written |
| --- | --- | --- |
| Which regions a type must have | `templates/schema/<type>.md`, a marker skeleton | By hand |
| Which heading opens which region | `var headings kinds.HeadingSpec` in each type package | By hand |
| What a region must hold | `catalogue` in `pkg/doczcore/validate/kindrule.go`, fifty kinds | By hand |
| The typed model | `Doc` and its parts in each of six type packages | By hand |
| The type's own rules | `validate.go` in each type package | By hand |
| What the reader draws | `pkg/layout`, and the `Layout*` schemas in `api/openapi.yaml` | By hand |
| The codes | String literals in the core, `Code*` constants in the type packages | By hand |

Five facts from INV-0042 shape the design:

- **Only the CLI composes the three tiers.** `repo.Validate` returns the
  generic and repository findings and a switch in `cmd/validate.go`
  adds the type tier, because the core may not import a type package. A
  Go consumer that wants the whole answer copies the switch.
- **docz-api validates no document.** It ingests and serves documents
  the CLI would fail.
- **`Parse` is lenient and `Validate` is separate**, so a consumer
  parses twice to get a model and its findings.
- **The config is checked beside validate.** Its warnings are strings on
  stderr, an unknown key is ignored, and the blocks docz-api requires
  are checked in `internal/ingest`, which the CLI cannot import.
- **Nothing has a version.** A document's `schema:` field names a
  skeleton, and neither it nor the config says which rules apply.

One constraint is lifted by making this v3. ADR-0001 and ADR-0002 froze
`config`, `document`, `docparse`, `docwrite`, and `toc` at their v1
shapes, and every type package is semver-governed. A new ADR supersedes
the freeze for the v3 line, and the shapes are settled again at v3.0.0.

<!--docz:background:end-->

<!--docz:detailed-design:start-->
## Detailed Design

### 1. The schema file

One file per built-in type, under `schema/` at the repository root. It
declares the type's statuses, its regions, which reader each region
uses, and its rules. A sketch, in the format Open Question 1 recommends;
the names are illustrative:

```hcl
type "impl" {
  status "Draft" {}
  status "In Progress" {}
  status "Completed" { finished = true }

  region "phase" {
    heading { level = 3, prefix = "Phase" }
    repeat = true

    region "tasks" {
      heading  { level = 4, text = "Tasks" }
      reader   = "checklist"
      required = true
    }
  }

  region "open-questions" {
    heading { level = 2, text = "Open Questions" }
    reader  = "questions"
  }

  rule "impl.phase.no-tasks" {
    severity = "error"
    since    = 1
    summary  = "A phase has no tasks."
    fix      = "Add at least one `- [ ]` task under the phase's Tasks heading."
  }
}
```

That is the heading table, the skeleton, and the catalogue's entries for
the type in one place.

### 2. Readers stay hand-written

A region names one reader from a fixed set. Each is Go that exists
today in `kinds` and `docparse`:

| Reader | Reads | Today |
| --- | --- | --- |
| `questions` | Numbered level-3 headings, lettered options, a `Resolved` blockquote | `kinds.OpenQuestions` |
| `checklist` | Top-level checkbox items | `docparse.TaskItems` |
| `items` | A flat list of statements | `kinds.Items` |
| `ordered` | A numbered list | `docparse.ListItems` |
| `table` | The first table, with named columns | `docparse.Tables` |
| `field` | A bold field with a value, optionally from a set | `**Answer:**`, `**Triggered by:**` |
| `references` | Bullets holding a link | `kinds.References` |
| `decisions` | A table with a question and a decision column | `kinds.Decisions` |
| `text` | Anything | `kinds.Body` |

Adding a reader is a Go change and a generator change. The schema
chooses among readers; it does not describe one.

### 3. Rules and the catalogue

Every code is a `rule` in a schema file or, for the codes that belong to
no one type (`frontmatter.*`, `marker.*`, `region.*`, `toc.*`), in a
shared `schema/core` file. A rule has a severity, the schema version it
arrived in, a summary, and a fix. Three sorts:

- **Structural**: derived from the region declarations. `required` gives
  `region.missing`; no `repeat` gives `region.duplicate-singleton`.
- **Reader**: each reader has its own, and one of them is always "the
  region has content and this reader read nothing". That generalises
  `open-questions.unread` to every reader, so a kind cannot be added
  without it.
- **Named**: a rule whose condition is Go (`impl.status.open-question`,
  `design.decisions.mismatch`). The schema declares it and names it; a
  hand-written function of that name implements it, and the build fails
  when one has no other.

Severity follows INV-0042's rule: an error when the section cannot be
read into what the reader draws and tools consume, a warning for style
and completeness.

### 4. What the generator writes

| Output | Path | Replaces |
| --- | --- | --- |
| Code constants and the catalogue as Go data | `pkg/doczcore/validate`, each type package | String literals, `Code*` constants |
| One page of every code | `docs/reference/codes.md` | Nothing; new |
| The schema as JSON | `api/schema/<type>.schema.json` | Nothing; new |
| Marker skeletons | `templates/schema/<type>.md` | Hand-written files |
| Heading tables and kind constants | `headings.go` in each type package | Hand-written files |
| The typed model | `doc.go` in each type package | Hand-written files |
| The document parts of the contract | `api/openapi.yaml` components, `api/layout.schema.json` | Hand-written sections |

The generator is a Go program in this repository, run with a `just`
recipe, and its output is committed. A drift check fails a pull request
whose schema and generated files disagree, the way `gen-api-check`
does for the reader's client. Nothing under `pkg/` imports the
generator or the schema file's format.

The generator reads the schema files with
[hclkit](https://github.com/donaldgifford/hclkit), the HCL library the
other tools here use, and not with a loader of docz's own:

- `LoadDir` decodes the whole `schema/` directory into the generator's
  structs, and a mistake is reported with its file and line.
- Its uniqueness validator catches a code declared twice across files,
  and its reference validator a region that names a reader docz does
  not have.
- `hclkit fmt --check` and `hclkit lint` give the schema files a
  formatter and a CI check.

docz owns the schema's structs, the generator, its templates, and
everything generated. Three guards:

- **Generator only.** A layer test fails when anything under `pkg/`
  imports hclkit or `hashicorp/hcl`, so neither reaches a consumer of
  the library. The consumer module holds the same line for the server's
  dependencies today.
- **Pinned.** hclkit is v0.2.0 and says its names may change before
  v1.0.
- **Licences.** `hashicorp/hcl` is MPL-2.0, which the licence check
  already allows.

### 5. One lenient read

A new call returns the typed model and every finding from all three
tiers:

```go
doc, findings := impl.Read(content, opts)
```

`Parse` stays, and stays lenient. `Read` is lenient in the same way: it
returns what it could read, and the findings say what it could not.
Each finding carries its severity, so the consumer decides:

- The reader draws what it got.
- docz-api logs the findings at ingest (Open Question 9).
- A tool running a plan refuses one that has an error.

A package above the type packages holds the one switch from a type name
to its `Read` (Open Question 6), and `docz validate` calls it. The
switch in `cmd/validate.go` goes.

### 6. Versions

- The schema set has one version number, an integer, starting at 1 for
  what v2.11.0 enforces.
- A rule's `since` is the version it arrived in, or the version its
  severity became what it is.
- `.docz.yaml` states the version the repository is held to. A
  repository at an older version gets a newer rule as a warning, with
  one line saying which version would make it an error.
- A repository with no version stated is at 1.
- A schema newer than the docz reading it is read as the newest version
  that docz knows, with one finding saying so.

### 7. The config

`.docz.yaml` gets a schema too, and from it:

- A JSON Schema for the file, which editors can use.
- `config.*` codes in the same catalogue: an unknown key, a removed type
  (`plan`), a type docz does not know, a missing required block.
- `Config.Validate` returns findings, all of them, where it returns
  strings and the first error today. `Finding` lives in the general
  tree, which `config` may import.
- The required-block check moves from `internal/ingest` into `pkg/`, so
  the CLI and the server run one function.
- `docz validate` reports config findings in its text and JSON output
  and counts them, so `--strict` and a CI gate see them.

### 8. Two package trees

v3 lays `pkg/` out as a general tree and docz's own. What is general,
and what ties it to docz today:

| Piece | Package today | Lines | Tie to docz |
| --- | --- | --- | --- |
| Markdown facts: headings, lists, tables, tasks, region markers, slugs | `docparse` | 1,150 | None |
| Readers, heading tables, region resolution | `kinds` | 1,750 | None |
| Findings, the catalogue, region and reader rules | `validate` | 1,700 | The frontmatter rules, and a config type in its options |
| Table of contents | `toc` | 330 | One line-ending helper, one file mode |
| Writers: task state, status, splicing regions | `docwrite` | 650 | `Create`, which renders docz's templates |
| The generator | New | | None |

The general tree is `pkg/doczcore/`. It imports nothing from docz's,
and a layer test holds that. docz's tree is `pkg/docz/`, which holds
`config`, `document`, `index`, the templates, `repo`, the frontmatter
rules, and `Create` (IMPL-0038, question 16); the type packages,
`layout`, the wiki, the exports, the CLI, the server, and the site sit
above both.

Three decisions about the schema keep the general tree free of docz:

- **Frontmatter is declared, not assumed.** docz's `id`, `title`,
  `status`, `author`, and `created`, and the rules that read a status,
  are in docz's schema. Another consumer declares its own fields or
  none.
- **The marker prefix is the schema's.** docz's is `docz`, so its
  documents do not change.
- **The generator takes its output as an argument**: a schema directory
  in, a package path out. It names no docz package.

Nothing leaves the repository. If the general tree is ever wanted
elsewhere, the move is a directory and a module path.

**What a consumer of docz's Go packages does for v3:** change `/v2` to
`/v3` in its imports, follow the moved packages, and take the type
packages' new shapes where the generator changed one. The migration
guide lists each.

### 9. Commands

- `docz schema [type] [--format json|yaml]` prints the schema.
- `docz explain <code>` prints a code's page.

<!--docz:detailed-design:end-->

<!--docz:api-changes:start-->
## API / Interface Changes

- **CLI**: two new commands, `docz schema` and `docz explain`. `docz
  validate --format json` gains a `config` array, an additive change to
  `api/cli/validate.schema.json`. Exit rules do not change.
- **Go**: breaking. The module path is `/v3`; the general packages
  move to their own tree; `validate.Options`, `docwrite.Create`, and
  `Config.Validate` change; a generated `Doc` may differ from the
  hand-written one where the generator's shape is the better one. New:
  a `Read` in each type package and one package holding the switch.
- **HTTP**: none on the wire. The generated OpenAPI components replace
  hand-written ones of the same shape.
- **`.docz.yaml`**: one new optional key for the schema version.

<!--docz:api-changes:end-->

<!--docz:data-model:start-->
## Data Model

The schema file's model, which is also the published JSON's shape:

| Object | Fields |
| --- | --- |
| Type | name, statuses, regions, rules |
| Status | name, finished |
| Region | kind, heading (level, text or prefix), parent, required, repeat, reader, reader options |
| Rule | code, severity, since, summary, fix |

docz-api's database is unchanged by this design. Whether findings are
stored is Open Question 9.

<!--docz:data-model:end-->

<!--docz:testing:start-->
## Testing Strategy

- **The golden corpora are the acceptance test.** Each type package has
  real documents with golden facts and a fuzz test. A generated package
  must report the same facts for every one of them.
- **The catalogue is closed both ways.** A test fails on a code the code
  base emits that the catalogue lacks, and on a catalogue entry nothing
  emits.
- **Drift.** A check regenerates and fails on any difference.
- **Every reader has an unread case**, in the family tests.
- **The consumer module** calls `Read` from outside.
- **Parity is untouched**: no generated file changes what a v1.2.2
  command wrote.

<!--docz:testing:end-->

<!--docz:rollout:start-->
## Migration / Rollout Plan

A v3 beta line. v2 gets fixes only while it runs. Seven steps, each a
beta, and v3.0.0 after the last.

0. **The v3 cut.** The module path, the two package trees, the layer
   test, and the ADR that supersedes the freeze. No behaviour changes.
1. **The catalogue.** Schema files with rules only; the generator
   writes the code constants and the pages.
2. **`docz schema` and `docz explain`**, and the published JSON.
3. **Config findings**, and the required-block check in `pkg/`.
4. **`Read`**, the switch package, and docz-api logging at ingest.
5. **Generated skeletons, heading tables, and types**, one type at a
   time, ADR first as the trial (Open Question 7).
6. **Versions**: the config key, `since`, and old-version warnings.
   Nothing already an error is turned back into a warning.

<!--docz:rollout:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. What format is the schema file?

- a. **HCL, read only by the generator.** *(recommendation)* Labelled
  nested blocks fit a type's regions and a rule per code, and it is what
  the other tools here use. The dependency stays out of `pkg/`.
- b. YAML, with the parser docz already has.
- c. Go data: the schema as struct literals the generator imports. No
  new format and the compiler checks it, at the cost of a file only a Go
  reader would edit.

> **Resolved 2026-12-30: (a).** Read with hclkit, in the generator only,
> at a pinned version; see section 4.

### 2. Can a repository write a schema for a custom type?

- a. **Not in this design. A custom type keeps what it has: a marker
  skeleton, so regions are checked and content is text.**
  *(recommendation)* Reading a repository's schema means a parser at run
  time, which is what keeps HCL out of `pkg/`.
- b. Yes, in the published JSON form, read at run time.
- c. Yes, in the same format as the built-ins.

> **Resolved 2026-12-30: (a).**

### 3. Where does a repository state its schema version?

- a. **One key in `.docz.yaml`, for the whole repository.**
  *(recommendation)* One line moves a repository, and a document's
  `schema:` field already means something else, the skeleton's name.
- b. In `.docz.yaml`, with a per-document override in frontmatter.
- c. Per type, in each type's config block.

> **Resolved 2026-12-30: (a).**

### 4. Is the version one number or one per type?

- a. **One number for the whole schema set.** *(recommendation)* It is
  what a repository states and what a release note names.
- b. One per type, so a change to runbooks does not move IMPLs.

> **Resolved 2026-12-30: (a).**

### 5. How is the schema version tied to the module version?

- a. **An additive change (a new rule, a new optional region) is a
  schema version and a minor release. A change that alters a Go type
  waits for the next module major.** *(recommendation)* The typed models
  are semver-governed, so the schema cannot break them more cheaply than
  the module can.
- b. Schema versions move freely and the Go types carry every version's
  fields.
- c. Each schema version gets its own package beside the old one.

> **Resolved 2026-12-30: (a).** v3 is that major: the types change
> shape once, here, and additive changes follow as v3 minors.

### 6. Where does the switch from a type name to its `Read` live?

- a. **A new package above the type packages, with a generated switch.**
  *(recommendation)* The core still imports no type package, and the
  switch is explicit code, which is what ADR-0002 asks for in place of a
  registry.
- b. In `repo`, by relaxing the layer rule.
- c. Nowhere: each consumer writes its own, as `cmd/` does now.

> **Resolved 2026-12-30: (a).**

### 7. Are the Go types generated?

- a. **Yes, one type package at a time, ADR first as a trial that may
  stop there.** *(recommendation)* If the generated ADR package passes
  its corpus unchanged and reads no worse than the hand-written one, the
  rest follow. If not, steps 1 to 4 and 6 stand without it.
- b. No. Generate the catalogue, the pages, the JSON, and the contract,
  and keep the types hand-written.
- c. Yes, all six at once.

> **Resolved 2026-12-30: (a).**

### 8. Is an unknown key in `.docz.yaml` a warning or an error?

- a. **A warning.** *(recommendation)* An older docz reading a newer
  config meets keys it does not know, and that must not stop it.
- b. An error at the top level and a warning below it.
- c. An error everywhere.

> **Resolved 2026-12-30: (a).**

### 9. What does docz-api do with a document's findings?

- a. **Log them at ingest and carry the errors in the layout's existing
  `problems`, so the reader can show them. An ingest screen is a
  follow-up.** *(recommendation)* No new table and no new endpoint.
- b. Log them only.
- c. Store them and add an endpoint and a screen now.
- d. Refuse to ingest a document with an error.

> **Resolved 2026-12-30: (a).**

### 10. Does `--fix` ever rewrite content?

- a. **No.** *(recommendation)* A bullet has no options and a decision
  has no date, so a rewrite would invent a question's structure.
- b. Headings only: `### Q1. Title` to `### 1. Title`.
- c. Headings, and bullets to numbered questions with no options.

> **Resolved 2026-12-30: (a).**

### 11. Where do the generated pages live?

- a. **`docs/reference/codes/`, one page per code, in the wiki nav, and
  the same text behind `docz explain`.** *(recommendation)*
- b. One page listing every code.
- c. Only in the binary, behind `docz explain`.

> **Resolved 2026-12-30: (b).** First resolved as (a); changed the same
> day, since a file per code is some seventy generated files. One file,
> `docs/reference/codes.md`, with a section per code, and the same text
> behind `docz explain`.

### 12. Does each schema file live beside its type package or together?

- a. **Together, under `schema/` at the root.** *(recommendation)* The
  generator reads one directory, and the shared core file has no type
  package to sit in.
- b. In each type package, as `schema.hcl`.

> **Resolved 2026-12-30: (a).**

### 13. Does the general half move to its own repository?

- a. **Not in this design. It stays here, in its own package tree
  behind the layer test, and a move is possible later.**
  *(recommendation)*
- b. Last, once the generated ADR package has passed its corpus.
- c. First: create the repository now and build the generator there.

> **Resolved 2026-12-30: (a).** The general code gets a package tree of
> its own in v3 and stays in this repository. Nothing leaves unless a
> second consumer wants it.

### 14. Who sets the marker prefix?

- a. **The schema, per consumer. docz's stays `docz`.**
  *(recommendation)* No docz document changes, and another tool's
  documents do not carry docz's name.
- b. One prefix for every consumer.
- c. `docz` for every consumer.

> **Resolved 2026-12-30: (a).**

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [INV-0042](../investigation/0042-docz-validate-as-a-lint-what-it-checks-what-it-misses-and-the.md):
  the investigation this follows
- [PR #290](https://github.com/donaldgifford/docz/pull/290): the first
  recommendation, the severity rule
- [#272](https://github.com/donaldgifford/docz/issues/272): a versioned
  schema for `.docz.yaml`
- [hclkit](https://github.com/donaldgifford/hclkit): the HCL loader the
  generator uses
- [DESIGN-0015](0015-structured-regions-and-docz-validate.md): regions,
  the kind catalogue, and `docz validate`
- [DESIGN-0014](0014-the-docz-api-as-one-unit-packages-types-functions-and-the-cmd.md):
  the package layers
- [ADR-0002](../adr/0002-docz-is-an-api-package-whose-first-consumer-is-the-cli.md):
  a package per type, and no registry
- [ADR-0004](../adr/0004-one-repository-docz-docz-api-and-docz-site-as-a-single-go-module.md):
  one repository, which this design keeps
- [DESIGN-0032](0032-one-document-layout-for-the-reader-the-export-and-the-review.md):
  the layout model

<!--docz:references:end-->
