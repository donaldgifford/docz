package design

import (
	"bytes"
	"fmt"

	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// Parse interprets a DESIGN document. It never touches the filesystem.
//
// It fails for exactly two things: no frontmatter, and a lone carriage
// return. Nothing about the content can make it fail — a
// document missing a section leaves that field zero and is reported by
// validate.Document against the document's schema. The division is
// deliberate, because a half-written design is the normal state of a design
// and a parser that refused one would be useless during the thinking it
// records.
//
// CRLF line endings are read as LF (docfile.NormalizeLineEndings), so a
// document checked out by Git for Windows gives the same Doc, line numbers
// included, as the one git stores. A carriage return that ends no line is
// the failure above.
func Parse(doc []byte) (Doc, error) {
	// CRLF in, LF through (DESIGN-0030 part 1). What is left to refuse is
	// a CR that ends no line.
	doc = docfile.NormalizeLineEndings(doc)
	if bytes.IndexByte(doc, '\r') >= 0 {
		return Doc{}, fmt.Errorf("design: %w", docfile.ErrUnsupportedLineEndings)
	}

	fm, err := document.ParseFrontmatter(doc)
	if err != nil {
		return Doc{}, fmt.Errorf("design: %w", err)
	}

	regions, inferred := kinds.ResolveRegions(doc, headings)

	out := Doc{
		ID:       fm.ID,
		Title:    fm.Title,
		Status:   fm.Status,
		Author:   fm.Author,
		Created:  fm.Created,
		Inferred: inferred,
	}

	// The switch from a region's kind to the field it fills is generated
	// from the schema (doc_gen.go). It selects on the kind and never on
	// the document's type name (ADR-0002 R7), which is what lets a custom
	// type carrying these regions parse with this package. Every line a
	// Doc carries is the document's: the kinds.Shift helpers convert a
	// reader's region-relative lines, here and in the functions below.
	fillRegions(&out, doc, regions)

	return out, nil
}
