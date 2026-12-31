# Investigations

Time-boxed research spikes and validation experiments. Use an investigation
doc to answer a specific question before committing to a design or
implementation — e.g. proving a library can handle a requirement, reproducing
a bug, or validating a performance assumption.

Design docs, plans, and implementation docs can reference investigations by ID
(e.g. `INV-0001`) to document how open questions were resolved.

<!-- BEGIN DOCZ AUTO-GENERATED -->
## All Investigations

<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
| ID | Title | Status | Date | Author | Link |
| --- | --- | --- | --- | --- | --- |
| INV-0001 | Wiki Init Template and Init Enabled Fix | Concluded | 2026-04-02 | Donald Gifford | [0001-wiki-init-template-and-init-enabled-fix.md](0001-wiki-init-template-and-init-enabled-fix.md) |
| INV-0002 | Architectural Review and Cleanup Opportunities | Concluded | 2026-05-15 | Donald Gifford | [0002-architectural-review-and-cleanup-opportunities.md](0002-architectural-review-and-cleanup-opportunities.md) |
| INV-0003 | Init and Update Should Respect Config-Listed Types Only | Concluded | 2026-05-20 | Donald Gifford | [0003-init-and-update-should-respect-config-listed-types-only.md](0003-init-and-update-should-respect-config-listed-types-only.md) |
| INV-0004 | v1 Release Plan: TUI, Markdown Preview, and CLI Parity | Concluded | 2026-05-22 | Donald Gifford | [0004-v1-release-plan-tui-markdown-preview-and-cli-parity.md](0004-v1-release-plan-tui-markdown-preview-and-cli-parity.md) |
| INV-0005 | docz-api and docz-site: centralized cross-repo docz registry and viewer | Concluded | 2026-06-23 | Donald Gifford | [0005-docz-api-and-docz-site-centralized-cross-repo-docz-registry-and.md](0005-docz-api-and-docz-site-centralized-cross-repo-docz-registry-and.md) |
| INV-0006 | Per-package core requirements: docz CLI vs docz-api, docz-site, sdk-booty-sh | Concluded | 2026-07-03 | Donald Gifford | [0006-per-package-core-requirements-docz-cli-vs-docz-api-docz-site.md](0006-per-package-core-requirements-docz-cli-vs-docz-api-docz-site.md) |
| INV-0007 | docz internals required for the api additional_docs block | Concluded | 2026-08-10 | Donald Gifford | [0007-docz-internals-required-for-the-api-additionaldocs-block.md](0007-docz-internals-required-for-the-api-additionaldocs-block.md) |
| INV-0008 | Last Updated frontmatter field: scope, git semantics, and effort | Concluded | 2026-09-12 | Donald Gifford | [0008-last-updated-frontmatter-field-scope-git-semantics-and-effort.md](0008-last-updated-frontmatter-field-scope-git-semantics-and-effort.md) |
| INV-0009 | ToC regeneration in docz update and markdownlint MD051 | Concluded | 2026-09-13 | Donald Gifford | [0009-toc-regeneration-in-docz-update-and-markdownlint-md051.md](0009-toc-regeneration-in-docz-update-and-markdownlint-md051.md) |
| INV-0010 | IMPL plan parse and write-back API for doczcore (issue 100) | Concluded | 2026-09-13 | Donald Gifford | [0010-impl-plan-parse-and-write-back-api-for-doczcore-issue-100.md](0010-impl-plan-parse-and-write-back-api-for-doczcore-issue-100.md) |
| INV-0011 | Consolidating docz-api and docz-site into one repo: layout, module topology, and the v2 upgrade | Concluded | 2026-09-21 | Donald Gifford | [0011-consolidating-docz-api-and-docz-site-into-one-repo-layout.md](0011-consolidating-docz-api-and-docz-site-into-one-repo-layout.md) |
| INV-0012 | docz-site consumes the OpenAPI contract from the same repository | Concluded | 2026-09-23 | Donald Gifford | [0012-docz-site-consumes-the-openapi-contract-from-the-same-repository.md](0012-docz-site-consumes-the-openapi-contract-from-the-same-repository.md) |
| INV-0013 | docz-site deferred features after the move: link graph, lifecycle, labels | Concluded | 2026-09-23 | Donald Gifford | [0013-docz-site-deferred-features-after-the-move-link-graph-lifecycle.md](0013-docz-site-deferred-features-after-the-move-link-graph-lifecycle.md) |
| INV-0014 | Consolidate the docz-api and docz-site Helm charts into one chart | Concluded | 2026-09-25 | Donald Gifford | [0014-consolidate-the-docz-api-and-docz-site-helm-charts-into-one.md](0014-consolidate-the-docz-api-and-docz-site-helm-charts-into-one.md) |
| INV-0015 | v2.0.0 acceptance: swap a running 1.x environment to the latest beta | Concluded | 2026-10-02 | Donald Gifford | [0015-v200-acceptance-swap-a-running-1x-environment-to-the-latest-beta.md](0015-v200-acceptance-swap-a-running-1x-environment-to-the-latest-beta.md) |
| INV-0016 | One ADR per built-in document type | Open | 2026-10-02 | Donald Gifford | [0016-one-adr-per-built-in-document-type.md](0016-one-adr-per-built-in-document-type.md) |
| INV-0017 | docz-api: serve runbook metadata as structured fields | Open | 2026-10-02 | Donald Gifford | [0017-docz-api-serve-runbook-metadata-as-structured-fields.md](0017-docz-api-serve-runbook-metadata-as-structured-fields.md) |
| INV-0018 | docz-site: a step-aware runbook view | Open | 2026-10-02 | Donald Gifford | [0018-docz-site-a-step-aware-runbook-view.md](0018-docz-site-a-step-aware-runbook-view.md) |
| INV-0019 | docz-api sync to external documentation services: Confluence and Notion | Concluded | 2026-10-02 | Donald Gifford | [0019-docz-api-sync-to-external-documentation-services-confluence-and.md](0019-docz-api-sync-to-external-documentation-services-confluence-and.md) |
| INV-0020 | docz-api Confluence export: running confluence.Export without a checkout | Concluded | 2026-10-06 | Donald Gifford | [0020-docz-api-confluence-export-running-confluenceexport-without-a.md](0020-docz-api-confluence-export-running-confluenceexport-without-a.md) |
| INV-0021 | Confluence comments as a view layer kept across source changes | Concluded | 2026-10-08 | Donald Gifford | [0021-confluence-comments-as-a-view-layer-kept-across-source-changes.md](0021-confluence-comments-as-a-view-layer-kept-across-source-changes.md) |
| INV-0022 | Leaving IMPL documents out of the Confluence export by default | Concluded | 2026-10-08 | Donald Gifford | [0022-leaving-impl-documents-out-of-the-confluence-export-by-default.md](0022-leaving-impl-documents-out-of-the-confluence-export-by-default.md) |
| INV-0023 | A Temporal control plane for docz with docz-api as coordinator | Concluded | 2026-10-08 | Donald Gifford | [0023-a-temporal-control-plane-for-docz-with-docz-api-as-coordinator.md](0023-a-temporal-control-plane-for-docz-with-docz-api-as-coordinator.md) |
| INV-0024 | An MCP server for docz-api with OAuth and token auth | Concluded | 2026-10-08 | Donald Gifford | [0024-an-mcp-server-for-docz-api-with-oauth-and-token-auth.md](0024-an-mcp-server-for-docz-api-with-oauth-and-token-auth.md) |
| INV-0025 | A Slack bot for creating and changing docz documents | Concluded | 2026-10-08 | Donald Gifford | [0025-a-slack-bot-for-creating-and-changing-docz-documents.md](0025-a-slack-bot-for-creating-and-changing-docz-documents.md) |
| INV-0026 | OpenBao for docz credentials and just-in-time tokens | Concluded | 2026-10-08 | Donald Gifford | [0026-openbao-for-docz-credentials-and-just-in-time-tokens.md](0026-openbao-for-docz-credentials-and-just-in-time-tokens.md) |
| INV-0027 | Interactive mode | Concluded | 2026-10-10 | Donald Gifford | [0027-interactive-mode.md](0027-interactive-mode.md) |
| INV-0028 | A document graph from the references docz already parses | Concluded | 2026-10-10 | Donald Gifford | [0028-a-document-graph-from-the-references-docz-already-parses.md](0028-a-document-graph-from-the-references-docz-already-parses.md) |
| INV-0029 | Executable acceptance in docz documents | Concluded | 2026-10-10 | Donald Gifford | [0029-executable-acceptance-in-docz-documents.md](0029-executable-acceptance-in-docz-documents.md) |
| INV-0030 | docz-review follow-ups after v2.3.0 | Open | 2026-10-31 | Donald Gifford | [0030-docz-review-follow-ups-after-v230.md](0030-docz-review-follow-ups-after-v230.md) |
| INV-0031 | Trial: docz-review on its own repository | Open | 2026-10-31 | Donald Gifford | [0031-trial-docz-review-on-its-own-repository.md](0031-trial-docz-review-on-its-own-repository.md) |
| INV-0032 | docz-review's page after Plannotator: adopt its layout or fork it | Open | 2026-11-02 | Donald Gifford | [0032-docz-reviews-page-after-plannotator-adopt-its-layout-or-fork-it.md](0032-docz-reviews-page-after-plannotator-adopt-its-layout-or-fork-it.md) |
| INV-0033 | docz-review inside a Rex floating pane instead of a browser | Open | 2026-11-09 | Donald Gifford | [0033-docz-review-inside-a-rex-floating-pane-instead-of-a-browser.md](0033-docz-review-inside-a-rex-floating-pane-instead-of-a-browser.md) |
| INV-0034 | A terminal viewer for docz documents: docz-html's page as a CLI, wrapped by Neovim and Rex | Open | 2026-11-12 | Donald Gifford | [0034-a-terminal-viewer-for-docz-documents-docz-htmls-page-as-a-cli.md](0034-a-terminal-viewer-for-docz-documents-docz-htmls-page-as-a-cli.md) |
| INV-0035 | Go or Bun, not Rust: building leaf's reader for docz view and docz-review-rex without a third toolchain | Concluded | 2026-11-18 | Donald Gifford | [0035-go-or-bun-not-rust-building-leafs-reader-for-docz-view-and-docz.md](0035-go-or-bun-not-rust-building-leafs-reader-for-docz-view-and-docz.md) |
| INV-0036 | docz-site on the shared design system, or docz as a backend of repo-guardian's UI | Concluded | 2026-11-19 | Donald Gifford | [0036-docz-site-on-the-shared-design-system-or-docz-as-a-backend-of.md](0036-docz-site-on-the-shared-design-system-or-docz-as-a-backend-of.md) |
| INV-0037 | Nested .docz.yaml files in one repository: monorepo projects in the CLI, API, site, and MCP | Concluded | 2026-11-23 | Donald Gifford | [0037-nested-doczyaml-files-in-one-repository-monorepo-projects-in.md](0037-nested-doczyaml-files-in-one-repository-monorepo-projects-in.md) |
| INV-0038 | A relative --repo-root or --config doubles the root: empty reads and misplaced writes | Concluded | 2026-11-23 | Donald Gifford | [0038-a-relative-repo-root-or-config-doubles-the-root-empty-reads-and.md](0038-a-relative-repo-root-or-config-doubles-the-root-empty-reads-and.md) |
| INV-0039 | Windows support for the client side | Concluded | 2026-12-03 | Donald Gifford | [0039-windows-support-for-the-client-side.md](0039-windows-support-for-the-client-side.md) |
| INV-0040 | Manual testing of the Windows builds on a Windows 11 Arm VM | Open | 2026-12-15 | Donald Gifford | [0040-manual-testing-of-the-windows-builds-on-a-windows-11-arm-vm.md](0040-manual-testing-of-the-windows-builds-on-a-windows-11-arm-vm.md) |
| INV-0041 | A repository docz-api first sees without a manifest is never ingested | Concluded | 2026-12-24 | Donald Gifford | [0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md](0041-a-repository-docz-api-first-sees-without-a-manifest-is-never.md) |
| INV-0042 | docz validate as a lint: what it checks, what it misses, and the config | Concluded | 2026-12-30 | Donald Gifford | [0042-docz-validate-as-a-lint-what-it-checks-what-it-misses-and-the.md](0042-docz-validate-as-a-lint-what-it-checks-what-it-misses-and-the.md) |
| INV-0043 | What docz does with an archived or removed repository | Concluded | 2026-12-28 | Donald Gifford | [0043-what-docz-does-with-an-archived-or-removed-repository.md](0043-what-docz-does-with-an-archived-or-removed-repository.md) |
| INV-0044 | Donald Loop template selection, activation, prompt weight, and run measurement | Open | 2026-12-30 | Donald Gifford | [0044-donald-loop-template-selection-activation-prompt-weight-and-run.md](0044-donald-loop-template-selection-activation-prompt-weight-and-run.md) |
<!-- markdownlint-restore -->
<!-- END DOCZ AUTO-GENERATED -->
<!-- BEGIN DOCZ AUTO-GENERATED -->
<!-- END DOCZ AUTO-GENERATED -->
