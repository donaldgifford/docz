// Package rfc interprets an RFC document as a typed value.
//
// Parse returns a Doc with one field per section of the RFC template, and
// Validate reports the rules only a typed model can check. Neither touches
// the filesystem, and neither reads the document's type name (ADR-0002 R7):
// spans are located by region kind, so a repo's custom type whose documents
// carry a risks table and a set of alternatives parses with this package.
//
// The package has no grammar of its own. Every field follows the rules the
// five type packages share (DESIGN-0014 §2.9) — a string field is its
// region's body, a list field is its region's reader, the risks table is
// read by column position — and the shared kinds come from the kinds
// package, so an open question means the same thing here as in an IMPL.
//
// A document that carries no docz markers parses too. Its regions are
// inferred from its headings and Doc.Inferred is set, which is the
// backwards-compatibility path for every document created before markers
// existed. Markers, once present, are authoritative.
package rfc

// Risk is one row of the risks table.
type Risk struct {
	Risk       string
	Impact     string
	Likelihood string
	Mitigation string

	// Line is the 1-based line of the row in the document.
	Line int
}
