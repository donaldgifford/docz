package rfc

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// Parse interprets an RFC document. It never touches the filesystem.
//
// It fails for exactly two things: no frontmatter, and a lone carriage
// return.
// Everything else a document might be missing leaves its field zero and is
// reported by validate.Document against the document's schema — the division
// is deliberate, because a half-written proposal is the normal state of a
// proposal and a parser that refused one would be useless during the review
// it is written for. Unlike impl, this package has no content failure of its
// own: an RFC with no risks and no alternatives is an early draft, not a
// document with nothing of the type in it.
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
		return Doc{}, fmt.Errorf("rfc: %w", docfile.ErrUnsupportedLineEndings)
	}

	fm, err := document.ParseFrontmatter(doc)
	if err != nil {
		return Doc{}, fmt.Errorf("rfc: %w", err)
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

// risks reads the first table in the risks region, mapping columns by
// position: Risk, Impact, Likelihood, Mitigation.
//
// By position rather than by name, per the shared field rules (DESIGN-0014
// §2.9). A row with fewer cells keeps the fields it has; a wholly empty row is
// the template's placeholder and is dropped, so a document nobody has filled
// in reports no risks rather than one blank one. A row that names a risk and
// nothing else is kept: that is rfc.risks.no-mitigation, which cannot be
// reported about a row the parser threw away.
func risks(region []byte, at docparse.Region) []Risk {
	tables := docparse.Tables(region)
	if len(tables) == 0 {
		return nil
	}

	out := make([]Risk, 0, len(tables[0].Rows))

	for i, row := range tables[0].Rows {
		risk := Risk{
			Risk: cell(row, 0), Impact: cell(row, 1),
			Likelihood: cell(row, 2), Mitigation: cell(row, 3),
			// The header, then the delimiter row, then the body.
			Line: at.Start + tables[0].Line + 2 + i,
		}

		if risk.Risk == "" && risk.Impact == "" &&
			risk.Likelihood == "" && risk.Mitigation == "" {
			continue
		}

		out = append(out, risk)
	}

	if len(out) == 0 {
		return nil
	}

	return out
}

func cell(row []string, i int) string {
	if i >= len(row) {
		return ""
	}

	return strings.TrimSpace(row[i])
}

// readAlternatives reads the alternatives region, whichever shape the
// document writes it in.
func readAlternatives(body []byte, r docparse.Region) []kinds.Alternative {
	return kinds.ShiftAlternatives(kinds.Alternatives(body), r)
}

// readCriteria reads the criteria region's list as criteria, which keep
// a checkbox's state where the plain list reader would not.
func readCriteria(body []byte, r docparse.Region) []kinds.Criterion {
	return kinds.ShiftCriteria(kinds.Criteria(body), r)
}
