package layout

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// Options configures one Build. The zero value lays out a document with
// no heading spec, so one without markers has no inferred regions, and
// gives the header no eyebrow.
type Options struct {
	// Spec is the type's heading spec, for an unmarked document's regions.
	Spec kinds.HeadingSpec
	// Type is the document's canonical type name, for the eyebrow's label.
	Type string
	// Site is the eyebrow's first part, usually the repository's name.
	Site string
}

// ErrNoFrontmatter reports a document with no frontmatter block, which
// gives a layout no id and no title. It wraps docfile.ErrNoFrontmatter.
var ErrNoFrontmatter = fmt.Errorf("layout: %w", docfile.ErrNoFrontmatter)

// ErrLineEndings reports a document holding a carriage return that is not
// part of a CRLF line ending. CRLF itself is read as LF. It wraps
// docfile.ErrUnsupportedLineEndings.
var ErrLineEndings = fmt.Errorf("layout: %w", docfile.ErrUnsupportedLineEndings)

// Build computes a document's layout.
//
// It never modifies src, touches no filesystem, and keeps no state between
// calls. CRLF line endings are converted to LF first. It fails for what
// the type packages fail for, a lone carriage return ([ErrLineEndings])
// and a document with no frontmatter ([ErrNoFrontmatter]), and for
// frontmatter that does not parse. Anything else it cannot lay out as its
// component becomes a text section and an entry in [Layout.Problems].
func Build(src []byte, opts Options) (Layout, error) {
	l, _, err := build(src, opts)

	return l, err
}

// build is Build, with the builder it read the facts through.
func build(src []byte, opts Options) (Layout, *builder, error) {
	src = docfile.NormalizeLineEndings(src)
	if bytes.IndexByte(src, '\r') >= 0 {
		return Layout{}, nil, ErrLineEndings
	}

	fm, err := document.ParseFrontmatter(src)
	if errors.Is(err, docfile.ErrNoFrontmatter) {
		return Layout{}, nil, ErrNoFrontmatter
	}

	if err != nil {
		return Layout{}, nil, fmt.Errorf("layout: %w", err)
	}

	body := blankFrontmatter(src)
	lines := strings.Split(string(body), "\n")
	headings := docparse.Headings(body)
	regions, inferred := kinds.ResolveRegions(body, opts.Spec)

	spans := cut(lines, regions, headings)
	secs := sections(group(spans, headings), headings)

	b := &builder{src: src, body: body, lines: lines, headings: headings, regions: regions, problems: []Problem{}}
	b.facts(secs)

	return Layout{
		SchemaVersion: SchemaVersion,
		Header: Header{
			Eyebrow: Eyebrow(opts.Site, opts.Type),
			Title:   fm.Title, ID: fm.ID, Status: string(fm.Status),
			Author: fm.Author, Created: fm.Created,
			Summary: summary(lines, spans),
		},
		Sections: secs,
		Inferred: inferred,
		Problems: b.problems,
		Headings: headings,
		Regions:  regions,
	}, b, nil
}
