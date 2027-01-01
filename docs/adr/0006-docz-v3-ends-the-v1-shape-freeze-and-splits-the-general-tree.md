---
id: ADR-0006
title: "docz v3 ends the v1 shape freeze and splits the general tree from docz's own"
status: Accepted
author: Donald Gifford
created: 2026-12-30
---

<!-- markdownlint-disable-file MD025 MD041 -->

# ADR-0006: docz v3 ends the v1 shape freeze and splits the general tree from docz's own

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Summary](#summary)
- [Context](#context)
- [Decision](#decision)
  - [Supporting Data](#supporting-data)
- [Consequences](#consequences)
  - [Positive](#positive)
  - [Negative](#negative)
  - [Neutral](#neutral)
- [Alternatives Considered](#alternatives-considered)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:summary:start-->
## Summary

docz v3 is a breaking release. The module path becomes
`github.com/donaldgifford/docz/v3`, the freeze that held `config`,
`document`, `docparse`, `docwrite`, and `toc` at their v1 shapes ends,
and `pkg/` is laid out as two trees: `pkg/doczcore/` for the code that
knows nothing about docz's own document types or config, and `pkg/docz/`
for what is docz's own. The shapes settle again at v3.0.0.

<!--docz:summary:end-->

<!--docz:context:start-->
## Context

ADR-0001 promoted five packages and froze them at their v1 shapes.
ADR-0002 kept that freeze through the v2 line and added the type
packages, `kinds`, `validate`, and `repo` beside them.

DESIGN-0033 describes a schema per document type and a generator that
writes each type package's tables and types. Its general half (the
markdown facts, the readers, the region and reader rules, the writers,
the table of contents) has no need of docz's config or frontmatter, and
the design wants that held by a layer test so another typed-markdown
tool could use it.

Three of the frozen packages stand in the way. `validate` holds the
frontmatter rules beside the region rules and takes a `config.TypeConfig`
in its options. `toc` and `docwrite` take a line-ending helper, two
error values, and a file mode from `document` and `config`. `docwrite`
also holds `Create`, which renders docz's templates. `Config.Validate`
returns warning strings and one error where the design wants findings.
Splitting these without changing a frozen shape means keeping every old
name as a forwarding copy, for as long as v2 lives.

<!--docz:context:end-->

<!--docz:decision:start-->
## Decision

1. **A new major.** The work in IMPL-0038 ships as docz v3, on the
   module path `github.com/donaldgifford/docz/v3`. It is cut as a beta
   line, one beta per phase, and v3.0.0 follows the last.
2. **The v1-shape freeze ends for the v3 line.** This supersedes
   ADR-0001 Decision 6 and the part of ADR-0002 Decision 7 that carried
   it forward. A package may move, split, or change a signature during
   the betas. Every such change is listed in `docs/migrating-to-v3.md`.
3. **Two trees.** `pkg/doczcore/` is the general tree: `docparse`,
   `kinds`, `check` (the region, marker, and reader rules, today's
   `validate` less its frontmatter rules), `finding`, `source`, `toc`,
   and `docwrite` less `Create`. `pkg/docz/` is docz's own: `config`,
   `document`, `doctemplate`, `index`, `repo`, the frontmatter rules,
   and `Create`. The type packages stay at `pkg/<type>`.
4. **The general tree imports nothing from docz's.** A layer test holds
   it. The rules that stay from ADR-0002 are unchanged: the core imports
   no type package, nothing under `pkg/` imports `internal/`, bytes in
   and values out, and no library interfaces.
5. **The shapes settle at v3.0.0.** From that release every package
   under `pkg/` is semver-governed again, and a breaking change needs a
   new major.
6. **v2 gets fixes only.** They are made on `release/v2`, until v3.0.0,
   and security fixes for six months after.

### Supporting Data

Measured on main at v2.11.0. 356 Go files import the `/v2` path.
`docparse` imports nothing from docz and `kinds` imports only
`docparse`. `toc` takes `document.NormalizeLineEndings` and
`config.FileMode`. `docwrite`'s status and task writers take those two
and two error values; its `create.go` takes `doctemplate` and two config
types. `validate` is 1,700 lines, of which `frontmatter.go` is 253 and
the one `config.TypeConfig` option is the only other tie.

`config` is imported by 134 files, `document` by 60, `repo` by 30,
`doctemplate` by 27, and `index` by 12. Moving them is the largest part
of the change and is a rename.

<!--docz:decision:end-->

<!--docz:consequences:start-->
## Consequences

<!--docz:positive:start-->
### Positive

- The line between general code and docz's own is a directory and a
  test, where it was a convention.
- The generator's output can take the shape that suits it, without a
  forwarding copy of each old name.
- `Config.Validate` can return findings, so a config problem has a code
  like any other.
- If the general tree is ever wanted elsewhere, the move is a directory
  and a module path.

<!--docz:positive:end-->

<!--docz:negative:start-->
### Negative

- Every consumer of docz's Go packages edits its imports, and those
  that use `config` or `document` edit them twice over: the major and
  the new directory.
- Two lines are maintained until v2's support ends.
- The betas may break a consumer more than once before v3.0.0.

<!--docz:negative:end-->

<!--docz:neutral:start-->
### Neutral

- The CLI, its JSON contracts, and docz-api's HTTP contract do not
  change with the cut. A repository's documents and `.docz.yaml` need
  no edit.
- The parity suite still replays the v1.2.2 goldens.
- The chart and the images take the v3 version numbers.

<!--docz:neutral:end-->
<!--docz:consequences:end-->

<!--docz:alternatives:start-->
## Alternatives Considered

- **Stay on v2 and add beside the frozen names.** Possible, and every
  moved function would need a forwarding copy and a deprecation, with
  the general tree's layer test weakened by the exceptions. Rejected as
  the more complicated plan and document.
- **A general tree at a new `pkg/core/`, leaving `pkg/doczcore/` as
  docz's own.** Less churn, since `config` and `document` would not
  move. Rejected in IMPL-0038's question 16: with a new major the
  directory names should say what they hold.
- **A second repository for the general tree.** Rejected for now in
  DESIGN-0033's question 13. Nothing needs it yet, and the layer test
  keeps it possible.

<!--docz:alternatives:end-->

<!--docz:references:start-->
## References

- [DESIGN-0033](../design/0033-a-versioned-schema-per-document-type-and-a-generator.md):
  the design this release carries
- [IMPL-0038](../impl/0038-the-schema-files-the-generator-and-one-lenient-read.md):
  the plan, whose Phase 0 is this cut
- [ADR-0001](0001-pkgdoczcore-as-the-single-public-core-cmd-as-a-thin-cli-shell.md):
  the freeze, Decision 6
- [ADR-0002](0002-docz-is-an-api-package-whose-first-consumer-is-the-cli.md):
  the v2 line, Decision 7
- [ADR-0004](0004-one-repository-docz-docz-api-and-docz-site-as-a-single-go-module.md):
  one module, which stands

<!--docz:references:end-->
