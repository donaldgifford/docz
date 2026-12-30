---
id: INV-0042
title: "docz validate as a lint: what it checks, what it misses, and the config"
status: Concluded
author: Donald Gifford
created: 2026-12-30
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0042: docz validate as a lint: what it checks, what it misses, and the config

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
- [Environment](#environment)
- [Findings](#findings)
  - [Observation 1: every content rule reads the parser's result](#observation-1-every-content-rule-reads-the-parsers-result)
  - [Observation 2: every Open Questions section is silent text](#observation-2-every-open-questions-section-is-silent-text)
  - [Observation 3: the questions are the real loss](#observation-3-the-questions-are-the-real-loss)
  - [Observation 4: the grammar is written down where authors do not look](#observation-4-the-grammar-is-written-down-where-authors-do-not-look)
  - [Observation 5: the config is checked beside validate, not by it](#observation-5-the-config-is-checked-beside-validate-not-by-it)
  - [Observation 6: a library consumer cannot ask "does this conform"](#observation-6-a-library-consumer-cannot-ask-does-this-conform)
  - [Observation 7: a finished document can show every question as open](#observation-7-a-finished-document-can-show-every-question-as-open)
  - [Observation 8: a small thing found on the way](#observation-8-a-small-thing-found-on-the-way)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
  - [1. Now: make validate's errors mean "docz cannot read this"](#1-now-make-validates-errors-mean-docz-cannot-read-this)
  - [2. Next: a design document for one versioned schema and a generator](#2-next-a-design-document-for-one-versioned-schema-and-a-generator)
- [Open Questions](#open-questions)
  - [1. What makes a finding an error?](#1-what-makes-a-finding-an-error)
  - [2. Is this a docz lint command or more of docz validate?](#2-is-this-a-docz-lint-command-or-more-of-docz-validate)
  - [3. Three patches, or a schema?](#3-three-patches-or-a-schema)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

Does `docz validate` tell an author everything docz will later fail to
read? Three issues say it does not, each from a different side:

- [#287]: an Open Questions section whose headings docz cannot read
  (`### Q1.`) draws as plain text, and validate is silent.
- [#288]: the same section written as plain bullets passes
  `--strict`, and docz reports "0 unresolved of 0".
- [#272]: `.docz.yaml` has no version and no schema, so neither the CLI
  nor docz-api can tell an old config from a short one.

Concretely: where does a document or a config degrade with no finding,
how often does it happen in real repositories, and is the fix three
patches or one piece of work?

<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

The three issues are one gap seen three times. Validate checks what docz
*parsed*. Every content rule loops over the parser's result, so a section
the parser read nothing from has nothing to loop over and reports
nothing. The config has the same shape: what `ParseBytes` cannot place it
drops, and what it can place it fills with defaults.

If that is right, the fix is one rule applied everywhere ("a region with
content that its reader read nothing from is a finding"), plus the config
brought under the same command, and not a finding per spelling.

<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

docz 2.10.0 made the gap visible. Until then a section docz could not
read looked the same as one it could. Since IMPL-0036 the reader draws a
typed section with its component (question cards, phase cards, a
decision callout) and falls back to text when the layout model has no
facts for it. A reader now sees which documents docz understands, and
the author was never told.

**Triggered by:** [#287], [#288], [#272]; found during IMPL-0036's
Phase 8 walk of v2.10.0.

<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

1. Read `cmd/validate.go`, `pkg/doczcore/validate`, the six type
   packages' `validate.go`, and `pkg/doczcore/config`'s `Validate`, and
   list every finding code with what triggers it.
2. Run `docz validate --format json` and `docz inspect --format json`
   over two repositories and join them: for each section whose kind has
   a component, count the ones drawn as `text`, and of those the ones
   with no finding inside the section's lines.
3. Sort the silent ones by what the section holds, to tell "nothing
   written yet" from "written in a way docz cannot read".
4. Give validate a config with an unknown key, a removed type, and a
   misspelt theme, with and without `--strict`.

The survey scripts were throwaway. The method is small enough to repeat
from this description.

<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

| Component | Version / Value |
| --------- | --------------- |
| docz | 2.10.0, built from `cb2642d` |
| Repository A | this one, 120 documents |
| Repository B | a second repository, 259 documents |

<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

### Observation 1: every content rule reads the parser's result

Validate has about seventy codes in three tiers. The generic tier checks
structure
(`file.*`, `frontmatter.*`, `marker.*`, `region.*`, `schema.name`,
`toc.*`) and a region's shape (`content.no-table`,
`content.table-columns`, `content.not-bullets`, `content.not-ordered`,
`tasks.*`, `steps.not-ordered`, `references.no-link`,
`open-questions.numbering`, `open-questions.no-options`). The type tier
is the six packages' rules (`rfc.*`, `adr.*`, `design.*`, `impl.*`,
`inv.*`, `runbook.*`). Index drift is a third thing, reported beside the
findings.

The open-questions rule is the clearest case of the hypothesis.
`checkOpenQuestions` is a loop over `kinds.OpenQuestions(region)`, in
outline:

```go
for _, q := range kinds.OpenQuestions(region) {
    if q.Number <= prev { /* open-questions.numbering */ }
    if len(q.Options) == 0 { /* open-questions.no-options */ }
}
```

`kinds.OpenQuestions` reads level-3 headings that start with a number.
A region with none returns nil, the loop does not run, and neither code
can fire. `design.status.open-question` and `rfc.status.open-question`
read the same result, so an Approved design with ten bulleted questions
is reported as having none open.
That is [#288]'s diagnosis and it holds for [#287] too.

The shape rules (`content.*`) do not have the blind spot, because they
test the region's text and not a parse of it. A file-changes region with
no table is `content.no-table`. There is no such rule for
`open-questions` or `findings`. `decision` and `conclusion` have one
each, held back until the status claims the work is done
(`adr.decision.empty` at Accepted, `inv.conclusion.no-answer`, an error,
at Concluded).

### Observation 2: every Open Questions section is silent text

Sections whose kind has a component, drawn as `text`, with no finding
anywhere in the section's lines. Repository A's counts leave this
document out.

| Kind | A: sections | A: silent text | B: sections | B: silent text |
| --- | --- | --- | --- | --- |
| `open-questions` | 69 | 6 | 98 | 98 |
| `decision` | 5 | 0 | 72 | 37 |
| `alternatives` | 5 | 0 | 83 | 36 |
| `conclusion` | 41 | 0 | 59 | 11 |
| `findings` | 41 | 2 | 59 | 9 |
| every other kind | 99 | 0 | 298 | 0 |

In neither repository did a section drawn as text have a finding. Text
is always silent.

Repository A is docz's own and was written against the grammar; its six
are the early designs. Repository B is the honest sample: **98 of 98**
Open Questions sections are read as holding no questions.

### Observation 3: the questions are the real loss

Repository B's 98 Open Questions sections, by what they hold:

| What the section holds | Count | Issue |
| --- | --- | --- |
| Bullets or a numbered list | 74 | [#288] |
| Level-3 headings docz cannot read (`Q1.` 17, `OQ-1` 5) | 22 | [#287] |
| One or two lines of prose ("None.") | 1 | correct as text |
| Longer prose | 1 | not looked at |

So [#288]'s case is three times as common as [#287]'s, and one finding
("content, and no question read") covers 96 of the 98.

The other kinds, the same way:

| Kind | Empty | Opens with a heading | List | Table | Prose |
| --- | --- | --- | --- | --- | --- |
| `decision` (37) | 34 | 3 | | | |
| `alternatives` (36) | 34 | | | 1 | 1 |
| `conclusion` (11) | | | 6 | 1 | 4 |
| `findings` (9) | | | 1 | 2 | 6 |

These are mostly not a gap:

- The 34 empty decisions and alternatives are 34 ADRs at status
  Proposed that nobody filled in. `adr.consequences.empty` fires on
  each. Text is the right fallback for an empty section.
- All 11 conclusions belong to investigations that are Open (10) or In
  Progress (1). They have no `**Answer:**` yet because there is no
  answer yet, and `inv.conclusion.no-answer` becomes an error the day
  the status says Concluded. The status-gated rule works.
- That leaves 3 decisions, 2 alternatives, and 9 findings sections (11
  counting repository A's 2) that hold content docz read nothing from.
  I did not read them one by one. Findings is the only kind among them
  with neither a shape rule nor a status-gated one.

### Observation 4: the grammar is written down where authors do not look

Only the design template has an Open Questions region, and it holds one
comment:
`<!-- Unresolved decisions or areas needing further investigation -->`.
The numbered heading, the lettered options, the `*(recommendation)*`
mark, and the `> **Resolved <date>: (a).**` blockquote are described in
`pkg/doczcore/kinds/question.go` and in a plugin's reference file.
Bullets are the natural thing to write under that comment, and 74
sections have them. Other types have no such region in their template,
so an author who adds the section to an IMPL or an RFC has nothing to
copy at all.

The investigation template does show `**Answer:**`. In repository B, 48
of 59 investigations use the field and the other 11 are the unfinished
ones above: every finished investigation followed the template. A
grammar the template shows gets followed.

### Observation 5: the config is checked beside validate, not by it

A config with an unknown top-level key (`typez:`), the removed type
`plan`, and `html.theme: papre`:

```text
Warning: config declares non-built-in type "plan" (typo?)
Warning: html.theme "papre" is not a theme (...); using "paper"
```

- **The unknown key is ignored.** The decode is not strict, so `typez:`
  says nothing. A misspelt `types:` therefore reads as "no types block"
  and the defaults apply.
- **The two warnings are stderr lines, not findings.** They have no
  code, are not in `--format json`, are not counted, and `--strict`
  exits 0 with them on screen. A CI gate on validate cannot see a config
  problem.
- **`plan` and a custom type get the same message.** `Config.Validate`
  compares against the built-in names and says "(typo?)" for anything
  else, which is wrong for a type that was removed (ADR-0003) and for one
  that is custom on purpose. [#272] reported this from the server's side.
- **What docz-api requires is not what the CLI checks.** The required
  blocks (`docs_dir`, a non-empty `types:`, and `access:` for a private
  repository) live in `internal/ingest.CheckConfig`, which the CLI cannot
  import. A config can pass every CLI command and be refused at ingest.
  [#272]'s first check on a real install found 22 of 68 configs in that
  state.
- `Config.Validate` returns a list of warning strings and the *first*
  error, so a config with two errors reports one.
- With no documents, `--format json` prints `schema_version`, `errors`,
  and `warnings` and nothing about the config it just warned on.

### Observation 6: a library consumer cannot ask "does this conform"

- **The schema is regions only.** Each type has a marker skeleton
  (`templates/schema/<type>.md`) and a document can name one with
  `schema:` in its frontmatter. It says which regions must exist. What a
  region must hold (the question grammar, a phase's tasks, `**Answer:**`)
  is in the Go readers and in no schema. Neither has a version.
- **Only the CLI composes the three tiers.** `repo.Validate` returns the
  generic and repository findings, and `typeValidator` in
  `cmd/validate.go` adds the type tier with a switch on the type name,
  because `repo` may not import a type package. A Go consumer that wants
  the whole answer copies that switch.
- **docz-api validates no document.** The one `Validate` call under
  `internal/` is the config's, in `internal/ingest/config.go`. The
  server ingests and serves documents the CLI would flag and has nothing
  to log or show for them.
- **`Parse` is lenient and `Validate` is separate.** `impl.Parse` skips
  a phase it cannot read; `impl.Validate` reports it. A consumer can
  call both, which parses twice and covers the type tier only.
- **Severity does not follow what consumers depend on.**
  `tasks.nested-checkbox` is a warning (111 in repository B) and those
  are tasks a tool reading the plan will miss.
- **Non-Go consumers have no schema to read.** The plugins and
  donald-loop learn the grammar from prose.

### Observation 7: a finished document can show every question as open

IMPL-0016 in this repository is Completed. Its nine questions are
written in the grammar, and its answers are in a separate Decisions
section, so no question has a `> **Resolved ...**` line. The reader
draws "9 open, 0 resolved" under a paragraph that says all were
resolved, and validate has no finding.

A design or an RFC in that state is an error:
`design.status.open-question` at Approved and Implemented,
`rfc.status.open-question` at Accepted. ADRs, IMPLs, and investigations
have no such rule.

### Observation 8: a small thing found on the way

The summary line reads "2 drifted indexs".

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** No

Validate does not tell an author everything docz will fail to read, and
the hypothesis holds: it is one gap. A content rule runs over what the
parser read, so a region the parser read nothing from is silent, and the
layout model then falls back to text. In the second repository that is
every Open Questions section (98 of 98). The gap is narrower than the
hypothesis said, though: decisions and conclusions are covered by rules
that wait for the status, and the sections of those kinds that draw as
text are unfinished work, not unread work. The unread-region problem is
Open Questions, and to a small degree Findings.

Severity is the second half. What is wrong in real documents today
(nested checkboxes, phases with no tasks, unread questions) lands on
rules set to warning, so a repository with 554 findings has 0 errors and
"validate passes" does not mean "this document displays and is read
correctly".

[#287] and [#288] are the same fix. [#272] asks for a versioned config
schema; the documents need the same thing for the same reason.

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

Two pieces of work, in this order. Decided with the maintainer on
2026-12-30.

### 1. Now: make validate's errors mean "docz cannot read this"

A hand-written change, one pull request. The rule for what is an error:
a section written so that docz cannot read it into what the reader
draws and tools consume is an error; style and completeness stay
warnings. It is about format, never about whether a question has been
answered.

`docz validate`'s exit rules do not change: errors fail it, and
`--strict` makes warnings and index drift fail too.

Agreed:

| Code | Change |
| --- | --- |
| `open-questions.unread` | New, an error: the region has content and no question was read. Closes [#287] and [#288] with one code. |
| `open-questions.numbering` | Warning to error |
| `tasks.nested-checkbox` | Warning to error |
| `impl.phase.no-tasks` | Warning to error |

Proposed in the same change, to confirm in its pull request:

| Code | Change |
| --- | --- |
| `inv.conclusion.verdict` | Warning to error: the verdict is drawn from it |
| `region.duplicate-singleton` | Warning to error: the model reads one and drops the other |
| `adr.status.open-question` | New, an error at Accepted |
| `impl.status.open-question` | New, an error at Completed |
| `inv.status.open-question` | New, an error at Concluded |

Also in that change:

- An Open Questions region holding a line or two of prose and no list
  or heading ("None.") is not a finding.
- The status rules do not fire at Rejected, Superseded, Abandoned,
  Cancelled, Inconclusive, or Deprecated, and runbooks and custom types
  get none.
- This repository's own documents are fixed in the same pull request:
  six unread Open Questions sections, one unknown verdict, and
  IMPL-0016's nine resolution lines. Completed IMPLs and Accepted ADRs
  with open questions are counted before the status rules are promoted.
- The design template's Open Questions region shows the grammar with
  one worked example.

What it costs: a repository written before the rule has errors until
its documents are rewritten, about 235 in repository B. `--fix` repairs
none of them.

Left as warnings: `open-questions.no-options`, `references.no-link`,
`adr.consequences.empty`, `design.goals.empty`, `inv.context.no-trigger`,
`toc.stale`, `marker.in-fence`, the `content.*` shape rules.

Not recommended: accepting `Q1.` in the parser. It would fix 22 sections
and leave 74, and every consumer would inherit a second spelling.

### 2. Next: a design document for one versioned schema and a generator

One schema file per type is the source, and a generator writes the rest
from it.

| Generated | Today |
| --- | --- |
| The code catalogue: id, severity, the version it arrived in, meaning, fix | String constants in eight files |
| A page of documentation per code, per version | None |
| The published schema, as JSON, for consumers that are not Go | None |
| The document-type parts of `api/openapi.yaml` and the layout schema | Written by hand; the reader's client is already generated from them |
| The Go types of each type package | Written by hand |
| The marker skeletons in `templates/schema/` | Written by hand |

- **Generate the wiring, not the readers.** The schema names a type's
  regions, which reader each uses, what is required, which statuses gate
  which rules, and each code's severity. The readers themselves
  (numbered questions, a checklist, a table with named columns, ordered
  steps, a bold field with allowed values) stay a small hand-written
  set, which is what `kinds` already is. A schema language that had to
  express those grammars would be a grammar language.
- **One lenient read in `pkg/`** returns the typed model and every
  finding from all three tiers. `Parse` does not change. The reader
  draws what it got, docz-api logs the findings and can show them at
  ingest, and a tool running a plan refuses one with an error.
  `docz validate` becomes a consumer of that call.
- **The config comes under the same schema and command** ([#272]):
  structured findings, an unknown key reported, a removed type and a
  custom type no longer sharing "(typo?)", and the required-block check
  moved out of `internal/ingest`.
- **The acceptance test for generated types** is each package's
  existing golden corpus, unchanged.

Questions the design has to answer:

- The schema file's format. HCL carries labelled nested blocks and a
  rule block per code better than YAML; docz has no HCL dependency
  today, and it need not gain one in `pkg/` if only the generator reads
  the file.
- Custom types: whether a repository can write its own schema, which
  means something reads one at run time.
- Where a repository states its schema version (`.docz.yaml`, a
  document's `schema:` field, or both), and what an old version gets:
  warnings where a new one gets errors.
- What a consumer does with a schema newer than it knows.
- How a schema version is tied to the module version, given the typed
  models are semver-governed.
- Whether `--fix` ever rewrites content.
- Whether Findings gets an unread rule.
- Whether an unknown config key is a warning or an error.

<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. What makes a finding an error?

- **a. The section cannot be read into what the reader draws and tools
  consume.** *(recommendation)* It is the same test as "the section
  fell back to text", and it does not depend on whether a question has
  been answered.
- b. Code by code, by hand.
- c. Every existing code becomes an error.

> **Resolved 2026-12-30: (a).** Format is enforced; answered-ness is
> only looked at once a status says the document is finished.

### 2. Is this a `docz lint` command or more of `docz validate`?

- **a. More of `docz validate`, with its exit rules unchanged.**
  *(recommendation)* It already has the codes, the JSON, `--strict`,
  and the exit codes, and CI already runs it.
- b. A `docz lint` for content rules, leaving validate for structure.
- c. Plain validate only reports, and `--strict` fails on errors.

> **Resolved 2026-12-30: (a).**

### 3. Three patches, or a schema?

- **a. Both, in order: the hand-written severity change now, then a
  design document for a versioned schema and a generator.**
  *(recommendation)* The first is small and its codes become the
  catalogue's first entries.
- b. Only the hand-written change.
- c. The schema first, and no change until it exists.

> **Resolved 2026-12-30: (a).**

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- [#287](https://github.com/donaldgifford/docz/issues/287): validate:
  report an open-questions section docz cannot read as questions
- [#288](https://github.com/donaldgifford/docz/issues/288): validate:
  open questions written as plain bullets pass `--strict` but are read
  as none
- [#272](https://github.com/donaldgifford/docz/issues/272): a versioned
  schema for `.docz.yaml`
- [DESIGN-0032](../design/0032-one-document-layout-for-the-reader-the-export-and-the-review.md):
  the layout model whose text fallback made the gap visible
- [IMPL-0036](../impl/0036-the-layout-model-and-the-readers-document-view.md):
  Phase 8's walk, where it was found
- [ADR-0003](../adr/0003-remove-plan-from-the-built-in-document-types.md):
  the removed `plan` type

[#272]: https://github.com/donaldgifford/docz/issues/272
[#287]: https://github.com/donaldgifford/docz/issues/287
[#288]: https://github.com/donaldgifford/docz/issues/288

<!--docz:references:end-->
