// Package layout computes the layout of one docz document: its header and
// its sections in document order, each with the component that draws it,
// its lines, its headings, and that component's typed facts (DESIGN-0032
// §2).
//
// EXPERIMENTAL: this package is new in the v2 line and its API may change
// in a minor release until the reader, the exported page, and the review
// page have all shipped on it (IMPL-0036, IMPL-0037).
//
// A layout holds no markup and no content. It says where things are and
// what state they are in: a phase's lines, its tasks' states, a question's
// options and which is recommended. A surface draws it over its own render
// of the document's markdown, taking the content from the lines the layout
// names. Three surfaces do: pkg/export/html in Go, and docz-site's reader
// and the review page in React, which get the layout as JSON from docz-api
// and from `docz inspect`. api/layout.schema.json is the JSON's schema.
//
// [Build] is pure: bytes in, a value out, no filesystem and no state. It
// needs no markdown renderer. Sections come from [kinds.ResolveRegions]
// and [docparse.Headings]; facts come from the type packages, each parsed
// the first time a region kind it reads is laid out and never because of
// the document's type name, so a custom type carrying IMPL regions gets
// phases (ADR-0002 R7).
//
// [kinds.ResolveRegions]: https://pkg.go.dev/github.com/donaldgifford/docz/v2/pkg/doczcore/kinds#ResolveRegions
// [docparse.Headings]: https://pkg.go.dev/github.com/donaldgifford/docz/v2/pkg/doczcore/docparse#Headings
package layout
