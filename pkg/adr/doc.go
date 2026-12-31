// Package adr interprets an ADR document as a typed value.
//
// Parse returns a Doc with one field per section of the ADR template, and
// Validate reports the rules only a typed model can check. Neither touches
// the filesystem, and neither reads the document's type name (ADR-0002 R7):
// spans are located by region kind, so a repo's custom type whose documents
// carry a decision region and consequence lists parses with this package.
//
// The package has no grammar of its own beyond the field rules the five type
// packages share (DESIGN-0014 §2.9): a string field is its region's body, a
// list field is the region's top-level items, and a shared kind is read by
// its kinds reader. That is also why there is no adr equivalent of
// impl.ErrNoPhases — a document missing a region parses with that field zero
// and is reported by validate.Document against its schema, because an ADR
// under review is normally half-written and a parser that refused one would
// be useless during the review it was written for.
//
// A document that carries no docz markers parses too. Its regions are
// inferred from its headings and Doc.Inferred is set, which is the
// backwards-compatibility path for every document created before markers
// existed. Markers, once present, are authoritative.
package adr
