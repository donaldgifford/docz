package adr

import (
	"bytes"
	"fmt"

	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// Every reader in docparse and kinds numbers lines from the start of the bytes
// it was handed, which for a region is the region. A Doc's lines are the
// document's, because a Line is an address a consumer acts on — the line
// docwrite splices at, the line an editor jumps to (DESIGN-0014 §5).
//
// kinds owns that conversion for its own value types, which is why every
// reader below is wrapped in a Shift call and this package has no line
// arithmetic of its own. A nested region needs no special case: a region's
// Start is a document line at any depth.

// Parse interprets an ADR document. It never touches the filesystem.
//
// It fails for exactly two things: no frontmatter and a lone carriage
// return. A document missing a region — even its decision — leaves that field
// zero and is reported by validate.Document against its schema. The division
// is deliberate: an ADR is written to be argued over, so the half-written
// state is the normal one, and every rule that reads what is missing is a
// finding with a line on it rather than an error that hides the rest of the
// document.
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
		return Doc{}, fmt.Errorf("adr: %w", docfile.ErrUnsupportedLineEndings)
	}

	fm, err := document.ParseFrontmatter(doc)
	if err != nil {
		return Doc{}, fmt.Errorf("adr: %w", err)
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
	// from the schema (doc_gen.go). The three consequence kinds arrive in
	// the same flat slice at depth 1, and selecting on kind alone is enough
	// because a kind names one section of the type. The consequences region
	// itself has no case: it is a container for the three lists, which is
	// why an ADR whose prose sits directly under "## Consequences" reports
	// no consequences and earns the adr.consequences.empty warning.
	fillRegions(&out, doc, regions)

	return out, nil
}

// readAlternatives reads the alternatives region: the one field of an ADR
// no plain reader fills, since the schema's reader set has prose, lists,
// and tables and an alternative is a labelled subsection.
func readAlternatives(body []byte, r docparse.Region) []kinds.Alternative {
	return kinds.ShiftAlternatives(kinds.Alternatives(body), r)
}
