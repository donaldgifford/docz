package layout

import (
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
)

// SchemaVersion is the schema_version every [Layout] carries. A removed,
// renamed, or retyped field bumps it; an added one does not.
const SchemaVersion = 1

// Layout is one document's layout.
type Layout struct {
	// SchemaVersion is [SchemaVersion].
	SchemaVersion int `json:"schema_version"`
	// Header is what a surface draws above the sections.
	Header Header `json:"header"`
	// Sections are the document's sections, in document order.
	Sections []Section `json:"sections"`
	// Inferred reports that the regions were inferred from headings: the
	// document has no markers.
	Inferred bool `json:"inferred"`
	// Problems lists what fell back to a text section.
	Problems []Problem `json:"problems"`

	// Headings and Regions are the document's, as Build read them: every
	// heading docparse finds and every region, nested ones included. They
	// are for a Go writer, which so reads the document once, and are not
	// in the JSON.
	Headings []docparse.Heading `json:"-"`
	Regions  []docparse.Region  `json:"-"`
}

// Lines is a span of the source: 1-based, inclusive, the frontmatter's
// lines counted. End is below Start for an empty span.
type Lines struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Header is the document's header.
type Header struct {
	// Eyebrow is "<site> · <type label>", or whichever of the two exists.
	Eyebrow string `json:"eyebrow"`
	// Title, ID, Status, Author, and Created are the frontmatter's.
	Title   string `json:"title"`
	ID      string `json:"id"`
	Status  string `json:"status"`
	Author  string `json:"author"`
	Created string `json:"created"`
	// Summary is the lead paragraph a surface lifts into the header, nil
	// when the first summary-like region opens with anything else.
	Summary *Lines `json:"summary,omitempty"`
}

// Section is one section: an H2 and what is under it, or a region with a
// component of its own.
type Section struct {
	// ID is the anchor the section is linked by: its H2's id when it has
	// one, else its first heading's, else a slug of the title.
	ID string `json:"id"`
	// Title is the rail's and the heading's text.
	Title string `json:"title"`
	// Kind is the region kind the section's regions share, or "".
	Kind string `json:"kind"`
	// Component names how the section is drawn: one of the Component
	// constants. A surface draws a name it does not know as text.
	Component string `json:"component"`
	// Lines bound the section.
	Lines Lines `json:"lines"`
	// Regions are the spans the section is made of, in order.
	Regions []Region `json:"regions"`
	// Headings are every heading inside the section.
	Headings []Heading `json:"headings"`
	// Count is the section's progress, nil for a section with none.
	Count *Count `json:"count,omitempty"`
	// Facts are the component's typed data, nil for text.
	Facts *Facts `json:"facts,omitempty"`
}

// Region is one span of a section: a depth-0 region together with the
// text that introduces it, or text outside every region.
type Region struct {
	// Kind is the region kind, or "" for text outside every region.
	Kind string `json:"kind"`
	// Lines bound the span. A region's own lines are those strictly
	// between its markers.
	Lines Lines `json:"lines"`
	// Body is the first line of the region itself: Lines.Start, unless
	// text before the region introduces it and moved Start up.
	Body int `json:"body"`
	// Heading is the span's first heading, nil when it has none. It is
	// for a Go writer and is not part of the JSON: Headings has it.
	Heading *docparse.Heading `json:"-"`
}

// Heading is one heading of the document.
type Heading struct {
	// Depth is 2 through 6. The H1 is the document's title, not structure.
	Depth int `json:"depth"`
	// Text is the heading's text, HTML comments removed.
	Text string `json:"text"`
	// ID is the heading's anchor, as docparse slugs it.
	ID string `json:"id"`
	// Line is the heading's line.
	Line int `json:"line"`
}

// Problem is something Build could not lay out as its component, which it
// laid out as text.
type Problem struct {
	// Message says what, with the package that could not read it.
	Message string `json:"message"`
	// Line is where, or 0 when the problem has no one line.
	Line int `json:"line"`
	// Code is the finding's code when the problem is a finding a check
	// reported, as "open-questions.unread", and empty for one Build found
	// itself. Build sets none; a caller that checks the document appends
	// its findings with theirs.
	Code string `json:"code,omitempty"`

	// Err is the error behind the message, for a Go caller to match.
	Err error `json:"-"`
}
