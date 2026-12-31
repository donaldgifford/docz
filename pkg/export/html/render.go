package html

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
	"github.com/donaldgifford/docz/v3/pkg/layout"
)

// MermaidMode chooses how a mermaid fence renders.
type MermaidMode int

const (
	// MermaidEmbed draws diagrams with mermaid inlined in the page, on
	// pages that have one. The zero value.
	MermaidEmbed MermaidMode = iota
	// MermaidSource leaves each diagram as a labelled code block.
	MermaidSource
	// MermaidCDN draws diagrams with mermaid loaded from a pinned URL.
	MermaidCDN
)

// LinkResolver maps a relative link as written in the markdown at from
// (the document's repository-relative path) to a URL: a relative path to
// another page, or an absolute URL. An empty result means unresolved: the
// page shows the link's text alone and records it in [Page.Links].
type LinkResolver func(from, href string) string

// RenderOptions configures one Render. The zero value renders a paper page
// with every relative link unresolved and no eyebrow site.
type RenderOptions struct {
	// Theme is a pkg/theme name. Empty means "paper".
	Theme string
	// Mermaid chooses how mermaid fences render.
	Mermaid MermaidMode
	// Spec is the type's heading spec, for an unmarked document's regions.
	Spec kinds.HeadingSpec
	// Type is the document's canonical type name; it sets [Page.Type] and
	// the type's label in the eyebrow.
	Type string
	// Source is the repository-relative path the footer names and the from
	// argument Resolve receives.
	Source string
	// Resolve places relative links. Nil leaves every one unresolved.
	Resolve LinkResolver
	// Site is the eyebrow's first part, the repository's name. Empty
	// leaves the type's label alone.
	Site string
	// Version is the docz version the footer names.
	Version string
	// Fragment renders the document alone, for a host page to embed: one
	// div.docz-page holding the header, the tab bar, the panels, and the
	// footer, with no stylesheet, runtime, mermaid loader, or mode toggle.
	// The host brings pkg/theme's styles scoped to .docz-page, calls the
	// runtime's docz.mount on the element, and draws each pre.mermaid.
	Fragment bool
}

// Link is a relative link or image the resolver could not place.
type Link struct {
	// Href is the destination as written.
	Href string `json:"href"`
	// Text is the link text, or the image's alt text.
	Text string `json:"text"`
	// Line is the 1-based line in the document.
	Line int `json:"line"`
}

// Page is one rendered document.
type Page struct {
	// ID is the frontmatter id, Title its title, Type the type rendered as.
	ID, Title, Type string
	// Body is the whole HTML page, or the fragment when
	// [RenderOptions.Fragment] is set.
	Body []byte
	// Hash is "sha256:<hex>" of Body.
	Hash string
	// Links lists the relative links and in-page anchors the page could not
	// place, in document order.
	Links []Link
	// Inferred reports that the regions were inferred from headings.
	Inferred bool
	// Problems lists what fell back to plain rendering, such as a widget
	// whose YAML did not validate.
	Problems []error
}

// ErrNoFrontmatter reports a document with no frontmatter block, which
// gives a page no id and no title. It wraps docfile.ErrNoFrontmatter.
var ErrNoFrontmatter = fmt.Errorf("html: %w", docfile.ErrNoFrontmatter)

// ErrLineEndings reports a document holding a carriage return that is not
// part of a CRLF line ending. CRLF itself is read as LF (DESIGN-0030 part 1).
// It wraps docfile.ErrUnsupportedLineEndings.
var ErrLineEndings = fmt.Errorf("html: %w", docfile.ErrUnsupportedLineEndings)

// Render converts one docz document to a standalone HTML page.
//
// It never modifies src, touches no filesystem, and keeps no state between
// calls. It fails for a lone carriage return ([ErrLineEndings]), for a
// document with no frontmatter ([ErrNoFrontmatter]), for frontmatter that
// does not parse, and for an unknown theme.
//
// CRLF line endings are converted to LF first, so a document checked out by
// Git for Windows renders the page, the hash, and the link lines of the one
// git stores.
//
//nolint:gocritic // RenderOptions by value is the API (DESIGN-0025); copied once per page.
func Render(src []byte, opts RenderOptions) (Page, error) {
	src = docfile.NormalizeLineEndings(src)
	if bytes.IndexByte(src, '\r') >= 0 {
		return Page{}, ErrLineEndings
	}

	fm, err := document.ParseFrontmatter(src)
	if errors.Is(err, docfile.ErrNoFrontmatter) {
		return Page{}, ErrNoFrontmatter
	}
	if err != nil {
		return Page{}, fmt.Errorf("html: %w", err)
	}

	d, err := prepare(src, &opts)
	if err != nil {
		return Page{}, fmt.Errorf("html: %w", err)
	}

	nr := d.md.nodes

	panels, err := d.panels()
	if err != nil {
		return Page{}, fmt.Errorf("html: rendering: %w", err)
	}

	d.rendered = panels

	out, err := writePage(src, &fm, d, opts)
	if err != nil {
		return Page{}, err
	}

	return Page{
		ID: fm.ID, Title: fm.Title, Type: opts.Type, Body: out, Hash: hashOf(out),
		Links: nr.links, Inferred: d.inferred, Problems: append(nr.problems, d.problems...),
	}, nil
}

// prepare asks pkg/layout for the document's layout, builds the tabs from
// its sections' regions, and parses the markdown. src has its frontmatter
// and LF line endings.
func prepare(src []byte, opts *RenderOptions) (*doc, error) {
	model, err := layout.Build(src, layout.Options{Spec: opts.Spec, Type: opts.Type, Site: opts.Site})
	if err != nil {
		return nil, errors.Unwrap(err)
	}

	body := blankFrontmatter(src)
	d := &doc{
		body:     body,
		lines:    strings.Split(string(body), "\n"),
		model:    &model,
		headings: model.Headings,
		regions:  model.Regions,
		inferred: model.Inferred,
		skip:     make(map[int]bool),
	}

	for _, p := range model.Problems {
		d.problems = append(d.problems, problemOf(p))
	}

	d.tabs = tabsOf(spansOf(&model))
	nr := newNodeRenderer(opts, d.headings)
	nr.tabs = make(map[string]string, len(d.tabs))

	for _, t := range d.tabs {
		nr.tabs[strings.ToLower(t.Label)] = t.Key
	}

	d.md = parseMarkdown(body, nr)

	return d, nil
}

// problemOf is a layout problem as a page's: "html: impl layout: ...",
// wrapping the type package's error.
func problemOf(p layout.Problem) error {
	if p.Err == nil {
		return fmt.Errorf("html: %s", p.Message)
	}

	return fmt.Errorf("html: %s%w", strings.TrimSuffix(p.Message, p.Err.Error()), p.Err)
}

// spansOf are the model's regions in document order, each the span of the
// document a tab shows.
func spansOf(model *layout.Layout) []section {
	var out []section

	for i := range model.Sections {
		for _, r := range model.Sections[i].Regions {
			out = append(out, section{
				Kind: r.Kind, From: r.Lines.Start, Through: r.Lines.End, Body: r.Body, Heading: r.Heading,
				Model: &model.Sections[i],
			})
		}
	}

	return out
}

// doc is one document on its way to a page.
type doc struct {
	body     []byte // the source, frontmatter lines blanked
	model    *layout.Layout
	lines    []string
	headings []docparse.Heading
	regions  []docparse.Region
	inferred bool
	tabs     []tab
	md       *markdown
	rendered []panel
	summary  []byte
	// summaryLine is the line of the paragraph the header lifted, 0 for
	// none.
	summaryLine int

	// skip holds the lines a panel leaves out: the header summary's
	// paragraph, and each heading an element stands for.
	skip map[int]bool
	// filtered says the Phases panel has its filter bar.
	filtered bool
	problems []error
}

// blankFrontmatter returns a copy of src with the frontmatter block's lines
// emptied rather than removed, so every line number the page reports is the
// document's own. The caller has already parsed the frontmatter, so both
// delimiters exist. pkg/export/confluence's cutFrontmatter is its twin.
func blankFrontmatter(src []byte) []byte {
	open := bytes.Index(src, []byte("---"))
	closeAt := bytes.Index(src[open+3:], []byte("\n---"))
	end := open + 3 + closeAt + len("\n---")

	if nl := bytes.IndexByte(src[end:], '\n'); nl >= 0 {
		end += nl
	} else {
		end = len(src)
	}

	out := make([]byte, 0, len(src))
	out = append(out, bytes.Repeat([]byte("\n"), bytes.Count(src[:end], []byte("\n")))...)

	return append(out, src[end:]...)
}

// hashOf is "sha256:<hex>" of a page body. The page holds nothing
// time-dependent, so one document and one set of options always hash the
// same.
func hashOf(body []byte) string {
	sum := sha256.Sum256(body)

	return "sha256:" + hex.EncodeToString(sum[:])
}
