# Implementation Plans

This directory contains implementation plans with concrete tasks and milestones.

## What are Implementation Plans?

Implementation plans describe **the concrete steps to build a feature or system**.
Each plan includes:

- **Objective**: What is being implemented and which RFC/design it implements
- **Scope**: What is in and out of scope
- **Implementation Steps**: Ordered tasks with checkboxes
- **File Changes**: Key files that will be created or modified
- **Testing Plan**: How the implementation will be validated

## Creating a New Implementation Plan

```bash
docz create impl "Your Implementation Title"
```

## Implementation Status

- **Draft**: Plan is being written
- **In Progress**: Implementation is underway
- **Completed**: Implementation is finished
- **Paused**: Work is temporarily stopped
- **Cancelled**: Plan was abandoned

<!-- BEGIN DOCZ AUTO-GENERATED -->
## All Implementation Plans

<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
| ID | Title | Status | Date | Author | Link |
| --- | --- | --- | --- | --- | --- |
| IMPL-0001 | docz CLI Implementation | Completed | 2026-02-22 | Donald Gifford | [0001-docz-cli-implementation.md](0001-docz-cli-implementation.md) |
| IMPL-0002 | Wiki Command for MkDocs TechDocs Integration | Completed | 2026-03-11 | Donald Gifford | [0002-wiki-command-for-mkdocs-techdocs-integration.md](0002-wiki-command-for-mkdocs-techdocs-integration.md) |
| IMPL-0003 | Table of Contents Generation | Completed | 2026-03-22 | Donald Gifford | [0003-table-of-contents-generation.md](0003-table-of-contents-generation.md) |
| IMPL-0004 | Wiki Init Template and Init Enabled Fix | Completed | 2026-04-02 | Donald Gifford | [0004-wiki-init-template-and-init-enabled-fix.md](0004-wiki-init-template-and-init-enabled-fix.md) |
| IMPL-0005 | Mechanical Style and Idiom Cleanup | Completed | 2026-05-15 | Donald Gifford | [0005-mechanical-style-and-idiom-cleanup.md](0005-mechanical-style-and-idiom-cleanup.md) |
| IMPL-0006 | Correctness and Duplication Cleanup | Completed | 2026-05-15 | Donald Gifford | [0006-correctness-and-duplication-cleanup.md](0006-correctness-and-duplication-cleanup.md) |
| IMPL-0007 | Eliminate Redundant File Reads and Heading Parses | Completed | 2026-05-15 | Donald Gifford | [0007-eliminate-redundant-file-reads-and-heading-parses.md](0007-eliminate-redundant-file-reads-and-heading-parses.md) |
| IMPL-0008 | Move Stranded Business Logic Into Internal Packages | Completed | 2026-05-15 | Donald Gifford | [0008-move-stranded-business-logic-into-internal-packages.md](0008-move-stranded-business-logic-into-internal-packages.md) |
| IMPL-0009 | Runner Pattern and DocType Registry Refactor | Completed | 2026-05-15 | Donald Gifford | [0009-runner-pattern-and-doctype-registry-refactor.md](0009-runner-pattern-and-doctype-registry-refactor.md) |
| IMPL-0011 | Status Set CLI Primitive | Completed | 2026-06-01 | Donald Gifford | [0011-status-set-cli-primitive.md](0011-status-set-cli-primitive.md) |
| IMPL-0012 | Custom Document Type Support | Completed | 2026-06-18 | Donald Gifford | [0012-custom-document-type-support.md](0012-custom-document-type-support.md) |
| IMPL-0013 | Promote parsing core to pkg/doczcore | Completed | 2026-06-30 | Donald Gifford | [0013-promote-parsing-core-to-pkgdoczcore.md](0013-promote-parsing-core-to-pkgdoczcore.md) |
| IMPL-0014 | v1.0.0: the five-package pkg/doczcore public core | Completed | 2026-07-03 | Donald Gifford | [0014-v100-the-five-package-pkgdoczcore-public-core.md](0014-v100-the-five-package-pkgdoczcore-public-core.md) |
| IMPL-0015 | v1.1.0 — changelog config block and ParseChangelog | Completed | 2026-08-02 | Donald Gifford | [0015-v110-changelog-config-block-and-parsechangelog.md](0015-v110-changelog-config-block-and-parsechangelog.md) |
| IMPL-0016 | v1.2.0 — api config block and docparse.Title | Completed | 2026-08-11 | Donald Gifford | [0016-v120-api-config-block-and-docparsetitle.md](0016-v120-api-config-block-and-docparsetitle.md) |
| IMPL-0017 | v1.3.0 — updated frontmatter field and the docz update stamp pass | Cancelled | 2026-09-12 | Donald Gifford | [0017-v130-updated-frontmatter-field-and-the-docz-update-stamp-pass.md](0017-v130-updated-frontmatter-field-and-the-docz-update-stamp-pass.md) |
| IMPL-0018 | v2.0.0-beta.1 — the docz API as one unit, structured regions, and the cmd swap | Completed | 2026-09-19 | Donald Gifford | [0018-v200-beta1-the-docz-api-as-one-unit-structured-regions-and-the.md](0018-v200-beta1-the-docz-api-as-one-unit-structured-regions-and-the.md) |
| IMPL-0019 | docz-api move-in: v2.0.0-beta.3 | Completed | 2026-09-22 | Donald Gifford | [0019-docz-api-move-in-v200-beta3.md](0019-docz-api-move-in-v200-beta3.md) |
| IMPL-0020 | docz-site move-in: v2.0.0-beta.4 | Completed | 2026-09-23 | Donald Gifford | [0020-docz-site-move-in-v200-beta4.md](0020-docz-site-move-in-v200-beta4.md) |
| IMPL-0021 | charts/docz: one Helm chart, v2.0.0-beta.5 | Completed | 2026-09-25 | Donald Gifford | [0021-chartsdocz-one-helm-chart-v200-beta5.md](0021-chartsdocz-one-helm-chart-v200-beta5.md) |
| IMPL-0022 | Runbook: the sixth built-in type (v2.0.0-beta.6) | Completed | 2026-09-30 | Donald Gifford | [0022-runbook-the-sixth-built-in-type-v200-beta6.md](0022-runbook-the-sixth-built-in-type-v200-beta6.md) |
| IMPL-0023 | Confluence export: the package and the CLI (DESIGN-0020 Phase A) | Completed | 2026-10-05 | Donald Gifford | [0023-confluence-export-the-package-and-the-cli-design-0020-phase-a.md](0023-confluence-export-the-package-and-the-cli-design-0020-phase-a.md) |
| IMPL-0024 | Confluence export from docz-api: folders, comments, and the server job (DESIGN-0021) | Completed | 2026-10-07 | Donald Gifford | [0024-confluence-export-from-docz-api-folders-comments-and-the-server.md](0024-confluence-export-from-docz-api-folders-comments-and-the-server.md) |
| IMPL-0025 | Pre-cut markdown and lint fixes | Completed | 2026-10-12 | Donald Gifford | [0025-pre-cut-markdown-and-lint-fixes.md](0025-pre-cut-markdown-and-lint-fixes.md) |
| IMPL-0026 | A read-only MCP server in docz-api: tokens, scoped access, and the six tools | Completed | 2026-10-17 | Donald Gifford | [0026-a-read-only-mcp-server-in-docz-api-tokens-scoped-access-and-the.md](0026-a-read-only-mcp-server-in-docz-api-tokens-scoped-access-and-the.md) |
| IMPL-0027 | docz-review: the CLI contract, the review page, the binary, and the plugin | In Progress | 2026-10-25 | Donald Gifford | [0027-docz-review-the-cli-contract-the-review-page-the-binary-and-the.md](0027-docz-review-the-cli-contract-the-review-page-the-binary-and-the.md) |
| IMPL-0028 | docz-html: pkg/theme, the skill, docz export html, and the review page on paper | Completed | 2026-10-31 | Donald Gifford | [0028-docz-html-pkgtheme-the-skill-docz-export-html-and-the-review.md](0028-docz-html-pkgtheme-the-skill-docz-export-html-and-the-review.md) |
| IMPL-0029 | docz-site on paper, with the widgets as React components | Cancelled | 2026-10-31 | Donald Gifford | [0029-docz-site-on-paper-with-the-widgets-as-react-components.md](0029-docz-site-on-paper-with-the-widgets-as-react-components.md) |
| IMPL-0030 | One theme system across docz-html, docz-review, and docz-site, with the widgets in the reader | Completed | 2026-11-01 | Donald Gifford | [0030-one-theme-system-across-docz-html-docz-review-and-docz-site.md](0030-one-theme-system-across-docz-html-docz-review-and-docz-site.md) |
| IMPL-0031 | The review page laid out like docz-html's exported page | Cancelled | 2026-11-01 | Donald Gifford | [0031-the-review-page-laid-out-like-docz-htmls-exported-page.md](0031-the-review-page-laid-out-like-docz-htmls-exported-page.md) |
| IMPL-0032 | The repo-guardian-look shell, the reader's document pane from pkg/export/html, and per-type accents | Completed | 2026-11-01 | Donald Gifford | [0032-the-repo-guardian-look-shell-the-readers-document-pane.md](0032-the-repo-guardian-look-shell-the-readers-document-pane.md) |
| IMPL-0033 | docz-site and docz-review's page onto the design-system package, in nine phases | Draft | 2026-11-23 | Donald Gifford | [0033-docz-site-and-docz-reviews-page-onto-the-design-system-package.md](0033-docz-site-and-docz-reviews-page-onto-the-design-system-package.md) |
| IMPL-0034 | Windows support for the docz CLI and library | Completed | 2026-12-04 | Donald Gifford | [0034-windows-support-for-the-docz-cli-and-library.md](0034-windows-support-for-the-docz-cli-and-library.md) |
| IMPL-0035 | Missed repositories: the push fix, batched reads, and the ingest page | Completed | 2026-12-24 | Donald Gifford | [0035-missed-repositories-the-push-fix-batched-reads-and-the-ingest.md](0035-missed-repositories-the-push-fix-batched-reads-and-the-ingest.md) |
| IMPL-0036 | The layout model and the reader's document view | Draft | 2026-12-28 | Donald Gifford | [0036-the-layout-model-and-the-readers-document-view.md](0036-the-layout-model-and-the-readers-document-view.md) |
| IMPL-0037 | The docz look, the exported page's new frame, and the review page on the document view | Draft | 2026-12-28 | Donald Gifford | [0037-the-docz-look-the-exported-pages-new-frame-and-the-review-page.md](0037-the-docz-look-the-exported-pages-new-frame-and-the-review-page.md) |
| IMPL-0038 | The schema files, the generator, and one lenient read | Draft | 2026-12-30 | Donald Gifford | [0038-the-schema-files-the-generator-and-one-lenient-read.md](0038-the-schema-files-the-generator-and-one-lenient-read.md) |
<!-- markdownlint-restore -->
<!-- END DOCZ AUTO-GENERATED -->
