// Package api holds the OpenAPI contract for docz-api's HTTP surface.
//
// Spec is the embedded contents of openapi.yaml (OpenAPI 3.1.0) — the single
// source of truth for the wire contract. It is served as-is at GET
// /openapi.yaml by cmd/docz-api and loaded via kin-openapi's LoadFromData in
// internal/httpapi's contract test, so served bytes and tested bytes are
// provably identical. Treat Spec as read-only.
package api

import _ "embed"

// Spec is the embedded OpenAPI 3.1.0 contract (openapi.yaml) — the single
// source of truth for docz-api's wire contract. It is served verbatim at GET
// /openapi.yaml and loaded via kin-openapi's LoadFromData in the contract test,
// so served bytes and tested bytes are provably identical. Treat as read-only.
//
//go:embed openapi.yaml
var Spec []byte

// LayoutSchema is the embedded JSON Schema of a document's layout
// (layout.schema.json, draft 2020-12), the model pkg/layout computes and
// docz-api and `docz inspect` hand out (DESIGN-0032 §2). Every object in it
// is closed, which is the producer's view. Treat as read-only.
//
//go:embed layout.schema.json
var LayoutSchema []byte
