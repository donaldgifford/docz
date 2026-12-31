// Package consumer is a standalone-module smoke test: it imports the public
// docz packages exactly as an external consumer (docz-api, sdk-booty-sh)
// would, so a regression that narrows the promoted visibility or breaks the
// document -> config typed-field link fails here at compile time
// (DESIGN-0007 Testing Strategy; IMPL-0013 Phase 3; IMPL-0014 Phase 5).
//
// The surface is two trees (ADR-0006). The general one, pkg/doczcore, is
// docfile, finding, docparse, kinds, check, toc, and docwrite: code that
// knows nothing of docz's types or config. docz's own, pkg/docz, is config,
// document, doctemplate, index, repo, validate, and doccreate. Above both
// are the six type packages (pkg/rfc, pkg/adr, pkg/design, pkg/impl,
// pkg/investigation, pkg/runbook), pkg/layout, pkg/wiki, pkg/theme, and the
// two exporters. Every one is imported here by its public path.
//
// The files are named for what they exercise: consumer_v1 and consumer_v12
// for the surface v1 promoted, consumer_types for the readers, rules, and
// type packages, consumer_repo for the repository tier, and one file each
// for the rest.
//
// repo is the one that decides whether the library claim holds. Every other file
// here proves a primitive is reachable; repo proves the operation is, so a
// consumer that wants to scaffold a repo, refresh its indexes, move a
// status, validate a tree, or migrate an unmarked document does not
// reimplement cmd/ to get it.
//
// Almost every call here is bytes in and values out, because docz-api reads a
// document through the GitHub API and has no checkout to point at. The few
// that take a path take a t.TempDir(), never a path in this repo.
package consumer
