// Package design interprets a DESIGN document as a typed value.
//
// Parse returns a Doc with one field per section of the DESIGN template, and
// Validate reports the rules only a typed model can check. Neither touches
// the filesystem, and neither reads the document's type name (ADR-0002 R7):
// spans are located by region kind, so a repo's custom type whose documents
// carry an overview, goals, and open questions parses with this package.
//
// The package has no grammar of its own beyond the shared field rules
// (DESIGN-0014 §2.9), and Detailed Design is why. It is the longest section a
// design has and the one authors shape most freely, so its numbered
// subsections are reported as part of the region's body rather than split
// into a structure. A reader that split on the numbers would be inventing a
// grammar out of one repo's habits, and a consumer that wants the subsections
// walks docparse.Headings over the body, where a heading is a fact.
//
// A document that carries no docz markers parses too. Its regions are
// inferred from its headings and Doc.Inferred is set, which is the
// backwards-compatibility path for every document created before markers
// existed. Markers, once present, are authoritative.
package design
