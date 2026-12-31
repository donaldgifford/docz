# Design Documents

This directory contains detailed design documents for feature implementation.

## What are Design Documents?

Design documents describe **how a feature or system will be built**. Each design
document includes:

- **Overview**: What is being designed and why
- **Goals and Non-Goals**: Scope boundaries
- **Detailed Design**: Architecture, APIs, data models
- **Testing Strategy**: How the design will be validated
- **Migration Plan**: How to roll out the changes

## Creating a New Design Document

```bash
docz create design "Your Design Title"
```

## Design Status

- **Draft**: Initial draft, still being written
- **In Review**: Ready for review and feedback
- **Approved**: Approved and ready for implementation
- **Implemented**: Design has been fully implemented
- **Abandoned**: Design was not pursued

<!-- BEGIN DOCZ AUTO-GENERATED -->
## All Design

<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
| ID | Title | Status | Date | Author | Link |
| --- | --- | --- | --- | --- | --- |
| DESIGN-0001 | docz CLI Tool | Implemented | 2026-02-22 | Donald Gifford | [0001-docz-cli-design.md](0001-docz-cli-design.md) |
| DESIGN-0002 | Wiki Command for MkDocs TechDocs Integration | Implemented | 2026-03-11 | Donald Gifford | [0002-wiki-command-for-mkdocs-techdocs-integration.md](0002-wiki-command-for-mkdocs-techdocs-integration.md) |
| DESIGN-0003 | Table of Contents Generation | Implemented | 2026-03-22 | Donald Gifford | [0003-table-of-contents-generation.md](0003-table-of-contents-generation.md) |
| DESIGN-0004 | Runner Pattern and DocType Registry | Approved | 2026-05-27 | Donald Gifford | [0004-runner-pattern-and-doctype-registry.md](0004-runner-pattern-and-doctype-registry.md) |
| DESIGN-0005 | Status Set CLI Primitive | Implemented | 2026-05-30 | Donald Gifford | [0005-status-set-cli-primitive.md](0005-status-set-cli-primitive.md) |
| DESIGN-0006 | Custom Document Type Support | Implemented | 2026-06-17 | Donald Gifford | [0006-custom-document-type-support.md](0006-custom-document-type-support.md) |
| DESIGN-0007 | docz changes to support docz-api and docz-site | Implemented | 2026-06-23 | Donald Gifford | [0007-docz-changes-to-support-docz-api-and-docz-site.md](0007-docz-changes-to-support-docz-api-and-docz-site.md) |
| DESIGN-0008 | docz-api: cross-repo docz registry and ingestion service | Approved | 2026-06-23 | Donald Gifford | [0008-docz-api-cross-repo-docz-registry-and-ingestion-service.md](0008-docz-api-cross-repo-docz-registry-and-ingestion-service.md) |
| DESIGN-0009 | docz-site: cross-repo docz viewer and search UI | Implemented | 2026-06-23 | Donald Gifford | [0009-docz-site-cross-repo-docz-viewer-and-search-ui.md](0009-docz-site-cross-repo-docz-viewer-and-search-ui.md) |
| DESIGN-0010 | Changelog config block and ParseChangelog | Implemented | 2026-08-02 | Donald Gifford | [0010-changelog-config-block-and-parsechangelog.md](0010-changelog-config-block-and-parsechangelog.md) |
| DESIGN-0011 | api config block: index page and additional_docs for docz-api and docz-site | Implemented | 2026-08-10 | Donald Gifford | [0011-api-config-block-index-page-and-additionaldocs-for-docz-api-and.md](0011-api-config-block-index-page-and-additionaldocs-for-docz-api-and.md) |
| DESIGN-0012 | Updated frontmatter field: opt-in stamp pass in docz update | Abandoned | 2026-09-12 | Donald Gifford | [0012-updated-frontmatter-field-opt-in-stamp-pass-in-docz-update.md](0012-updated-frontmatter-field-opt-in-stamp-pass-in-docz-update.md) |
| DESIGN-0013 | Library-first docz: per-type document packages and a core API the CLI can sit on | Abandoned | 2026-09-13 | Donald Gifford | [0013-library-first-docz-per-type-document-packages-and-a-core-api.md](0013-library-first-docz-per-type-document-packages-and-a-core-api.md) |
| DESIGN-0014 | The docz API as one unit: packages, types, functions, and the cmd swap | Implemented | 2026-09-14 | Donald Gifford | [0014-the-docz-api-as-one-unit-packages-types-functions-and-the-cmd.md](0014-the-docz-api-as-one-unit-packages-types-functions-and-the-cmd.md) |
| DESIGN-0015 | Structured regions and docz validate | Implemented | 2026-09-19 | Donald Gifford | [0015-structured-regions-and-docz-validate.md](0015-structured-regions-and-docz-validate.md) |
| DESIGN-0016 | Move docz-api in: internal, cmd/docz-api, api, charts, and config.ParseBytes | Implemented | 2026-09-22 | Donald Gifford | [0016-move-docz-api-in-internal-cmddocz-api-api-charts-and.md](0016-move-docz-api-in-internal-cmddocz-api-api-charts-and.md) |
| DESIGN-0017 | Move docz-site in: ui/, charts/docz-site, and orval on the one spec | Implemented | 2026-09-23 | Donald Gifford | [0017-move-docz-site-in-ui-chartsdocz-site-and-orval-on-the-one-spec.md](0017-move-docz-site-in-ui-chartsdocz-site-and-orval-on-the-one-spec.md) |
| DESIGN-0018 | One Helm chart for docz: charts/docz replaces docz-api and docz-site | Implemented | 2026-09-25 | Donald Gifford | [0018-one-helm-chart-for-docz-chartsdocz-replaces-docz-api-and-docz.md](0018-one-helm-chart-for-docz-chartsdocz-replaces-docz-api-and-docz.md) |
| DESIGN-0019 | Runbook: a sixth built-in document type, disabled by default | Implemented | 2026-09-30 | Donald Gifford | [0019-runbook-a-sixth-built-in-document-type-disabled-by-default.md](0019-runbook-a-sixth-built-in-document-type-disabled-by-default.md) |
| DESIGN-0020 | Confluence export: docz documents as Confluence Cloud pages | Implemented | 2026-10-05 | Donald Gifford | [0020-confluence-export-docz-documents-as-confluence-cloud-pages.md](0020-confluence-export-docz-documents-as-confluence-cloud-pages.md) |
| DESIGN-0021 | Confluence export from docz-api: per-repository folders in shared spaces | Implemented | 2026-10-06 | Donald Gifford | [0021-confluence-export-from-docz-api-per-repository-folders-in.md](0021-confluence-export-from-docz-api-per-repository-folders-in.md) |
| DESIGN-0022 | Incident and root cause analysis: INC and RCA as built-in document types | Draft | 2026-10-16 | Donald Gifford | [0022-incident-and-root-cause-analysis-inc-and-rca-as-built-in.md](0022-incident-and-root-cause-analysis-inc-and-rca-as-built-in.md) |
| DESIGN-0023 | A read-only MCP server in docz-api: OAuth 2.1 tokens, tools, and resources | Implemented | 2026-10-17 | Donald Gifford | [0023-a-read-only-mcp-server-in-docz-api-oauth-21-tokens-tools-and.md](0023-a-read-only-mcp-server-in-docz-api-oauth-21-tokens-tools-and.md) |
| DESIGN-0024 | docz-review: a blocking review page for agent-written documents | Implemented | 2026-10-23 | Donald Gifford | [0024-docz-review-a-blocking-review-page-for-agent-written-documents.md](0024-docz-review-a-blocking-review-page-for-agent-written-documents.md) |
| DESIGN-0025 | docz-html: standalone HTML pages from docz documents, and one themeable design for docz's HTML | Implemented | 2026-10-31 | Donald Gifford | [0025-docz-html-standalone-html-pages-from-docz-documents-and-one.md](0025-docz-html-standalone-html-pages-from-docz-documents-and-one.md) |
| DESIGN-0026 | docz-site's shell in repo-guardian's look, and the reader's documents as docz-html pages | Implemented | 2026-11-01 | Donald Gifford | [0026-docz-sites-shell-in-repo-guardians-look-and-the-readers.md](0026-docz-sites-shell-in-repo-guardians-look-and-the-readers.md) |
| DESIGN-0027 | docz view and docz-review-rex: a terminal renderer for docz documents and a Rex client for docz-review | Draft | 2026-11-12 | Donald Gifford | [0027-docz-view-and-docz-review-rex-a-terminal-renderer-for-docz.md](0027-docz-view-and-docz-review-rex-a-terminal-renderer-for-docz.md) |
| DESIGN-0028 | docz-site and docz-review's page on the shared design-system package | Draft | 2026-11-23 | Donald Gifford | [0028-docz-site-and-docz-reviews-page-on-the-shared-design-system.md](0028-docz-site-and-docz-reviews-page-on-the-shared-design-system.md) |
| DESIGN-0029 | Projects: nested .docz.yaml files in one repository | Draft | 2026-11-23 | Donald Gifford | [0029-projects-nested-doczyaml-files-in-one-repository.md](0029-projects-nested-doczyaml-files-in-one-repository.md) |
| DESIGN-0030 | Windows support for the docz CLI and library | Implemented | 2026-12-03 | Donald Gifford | [0030-windows-support-for-the-docz-cli-and-library.md](0030-windows-support-for-the-docz-cli-and-library.md) |
| DESIGN-0031 | A repository ingest page: check for missed docz repositories and re-ingest them | Implemented | 2026-12-24 | Donald Gifford | [0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md](0031-a-repository-ingest-page-check-for-missed-docz-repositories-and.md) |
| DESIGN-0032 | One document layout for the reader, the export, and the review page, in the design system's look | Draft | 2026-12-28 | Donald Gifford | [0032-one-document-layout-for-the-reader-the-export-and-the-review.md](0032-one-document-layout-for-the-reader-the-export-and-the-review.md) |
| DESIGN-0033 | A versioned schema per document type and a generator | Draft | 2026-12-30 | Donald Gifford | [0033-a-versioned-schema-per-document-type-and-a-generator.md](0033-a-versioned-schema-per-document-type-and-a-generator.md) |
<!-- markdownlint-restore -->
<!-- END DOCZ AUTO-GENERATED -->
