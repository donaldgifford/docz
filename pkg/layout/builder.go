package layout

import (
	"github.com/donaldgifford/docz/v3/pkg/adr"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/impl"
	"github.com/donaldgifford/docz/v3/pkg/investigation"
	"github.com/donaldgifford/docz/v3/pkg/runbook"
)

// builder holds one document while its sections' facts are read.
//
// The type packages' readings are each parsed the first time a region kind
// they read is laid out, never because of the document's type name, so a
// custom type carrying IMPL regions gets phases (ADR-0002 R7). A failed
// parse leaves its reading nil and is recorded once in problems.
type builder struct {
	// src is the document, line endings normalised; body is src with its
	// frontmatter blanked, so both count lines alike.
	src, body []byte
	lines     []string
	headings  []docparse.Heading
	regions   []docparse.Region

	parsed  map[string]bool
	impl    *impl.Doc
	runbook *runbook.Doc
	adr     *adr.Doc
	inv     *investigation.Doc

	// tables and items are the document's, read the first time a section
	// asks.
	tables []docparse.Table
	items  []docparse.ListItem

	problems []Problem
}

// readers maps a component to the reader of its facts. A reader sets the
// section's facts and reports whether it found anything to lay out.
var readers = map[string]func(*builder, *Section) bool{
	Phases:       (*builder).phases,
	Questions:    (*builder).questions,
	Procedures:   (*builder).procedures,
	Scenarios:    (*builder).scenarios,
	Decision:     (*builder).decision,
	Consequences: (*builder).consequences,
	Alternatives: (*builder).alternatives,
	Findings:     (*builder).findings,
	Verdict:      (*builder).verdict,
	Cards:        (*builder).cards,
	Scope:        (*builder).scope,
	Risks:        (*builder).risks,
	Criteria:     (*builder).criteria,
	Checklist:    (*builder).checklist,
	LastVerified: (*builder).lastVerified,
}

// facts reads the facts of every section. A section whose reader found
// nothing it can lay out, or whose type package could not read the
// document, is left as text, so nothing in the document is lost; the
// failed read is in problems.
func (b *builder) facts(secs []Section) {
	for i := range secs {
		sec := &secs[i]

		if read, ok := readers[sec.Component]; ok && !read(b, sec) {
			sec.Component, sec.Facts = Text, nil
		}

		sec.Count = count(sec.Facts)
	}
}

// once runs parse the first time name is asked for. A failure is a problem
// at the line of the section that asked.
func (b *builder) once(name string, line int, parse func() error) {
	if b.parsed == nil {
		b.parsed = make(map[string]bool)
	}

	if b.parsed[name] {
		return
	}

	b.parsed[name] = true

	if err := parse(); err != nil {
		b.problems = append(b.problems, Problem{Message: name + " layout: " + err.Error(), Line: line, Err: err})
	}
}

func (b *builder) implDoc(sec *Section) *impl.Doc {
	b.once("impl", sec.Lines.Start, func() error {
		v, err := impl.Parse(b.src)
		if err == nil {
			b.impl = &v
		}

		return err
	})

	return b.impl
}

// region is the depth-0 region a section's region stands for: the one
// whose start marker is the line before the body.
func (b *builder) region(r Region) (docparse.Region, bool) {
	for _, d := range b.regions {
		if d.Depth == 0 && d.Start+1 == r.Body {
			return d, true
		}
	}

	return docparse.Region{}, false
}

// childrenOf are the regions of kind directly inside r, each as the lines
// between its markers. An inferred child can end on its parent's last
// line, where a marked one always ends above it.
func (b *builder) childrenOf(r docparse.Region, kind string) []Lines {
	out := []Lines{}

	for _, c := range b.regions {
		if c.Depth == r.Depth+1 && c.Start > r.Start && c.End <= r.End && c.Kind == kind {
			out = append(out, Lines{Start: c.Start + 1, End: c.End - 1})
		}
	}

	return out
}

// headingAt is the heading on line, nil when there is none.
func (b *builder) headingAt(line int) *docparse.Heading {
	for i := range b.headings {
		if b.headings[i].Line == line {
			return &b.headings[i]
		}
	}

	return nil
}

// count is a section's count from its facts, nil for a component that
// counts nothing.
func count(f *Facts) *Count {
	switch {
	case f == nil:
		return nil
	case f.Phases != nil:
		c := &Count{}

		for i := range f.Phases.Phases {
			c.Done += f.Phases.Phases[i].Done
			c.Total += f.Phases.Phases[i].Total
		}

		return c
	case f.Questions != nil:
		c := &Count{Total: len(f.Questions.Questions)}

		for i := range f.Questions.Questions {
			if f.Questions.Questions[i].Resolved != nil {
				c.Done++
			}
		}

		return c
	}

	return nil
}
