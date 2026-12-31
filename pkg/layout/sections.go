package layout

import (
	"strconv"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
)

// group gathers spans into sections (IMPL-0036 question 1). A span that
// holds an H2 opens a section. A span that holds none, a phase under
// "## Implementation Phases", joins the section before it when the two are
// drawn by one component, and opens a section of its own when they are
// not, so a section has one component.
func group(spans []span, headings []docparse.Heading) [][]span {
	var out [][]span

	for _, s := range spans {
		last := len(out) - 1

		if last >= 0 && !hasH2(headings, s) && ComponentFor(s.Kind) == ComponentFor(out[last][0].Kind) {
			out[last] = append(out[last], s)

			continue
		}

		out = append(out, []span{s})
	}

	return out
}

// hasH2 reports whether the span holds a level-2 heading.
func hasH2(headings []docparse.Heading, s span) bool {
	return h2Of(headings, s) != nil
}

// h2Of is the span's first level-2 heading, nil when it has none.
func h2Of(headings []docparse.Heading, s span) *docparse.Heading {
	for i := range headings {
		h := &headings[i]
		if h.Level == 2 && h.Line >= s.From && h.Line <= s.Through {
			return h
		}
	}

	return nil
}

// sections builds each group's Section: its title and id from its H2 when
// it has one, else from its first heading, else from its kind; its lines;
// its regions; and every heading inside it.
func sections(groups [][]span, headings []docparse.Heading) []Section {
	out := make([]Section, 0, len(groups))

	taken := make(map[string]bool, len(headings)+len(groups))
	for _, h := range headings {
		taken[h.Slug] = true
	}

	for _, g := range groups {
		first, last := g[0], g[len(g)-1]

		title := first.Heading
		if h := h2Of(headings, first); h != nil {
			title = h
		}

		sec := Section{
			Title:     spanLabel(first.Kind, title),
			Kind:      sharedKind(g),
			Component: ComponentFor(first.Kind),
			Lines:     Lines{Start: first.From, End: last.Through},
			Regions:   make([]Region, 0, len(g)),
			Headings:  []Heading{},
		}

		if title != nil && title.Slug != "" {
			sec.ID = title.Slug
		} else {
			sec.ID = uniqueID(taken, slug(sec.Title))
		}

		for _, s := range g {
			// A region whose end marker is missing and whose start marker
			// is the document's last line has no lines of its own; its
			// span is empty, at the line after it.
			sec.Regions = append(sec.Regions, Region{
				Kind: s.Kind, Lines: Lines{Start: min(s.From, s.Through+1), End: s.Through}, Body: s.Body, Heading: s.Heading,
			})
		}

		sec.Lines.Start = sec.Regions[0].Lines.Start

		for _, h := range headings {
			if h.Line >= sec.Lines.Start && h.Line <= sec.Lines.End {
				sec.Headings = append(sec.Headings, Heading{
					Depth: h.Level, Text: strings.TrimSpace(StripComments(h.Text)), ID: h.Slug, Line: h.Line,
				})
			}
		}

		out = append(out, sec)
	}

	return out
}

// sharedKind is the kind every span of the group has, "" when they differ.
func sharedKind(g []span) string {
	for _, s := range g[1:] {
		if s.Kind != g[0].Kind {
			return ""
		}
	}

	return g[0].Kind
}

// spanLabel is the heading's text, else the kind as words, else
// "Document" for text with no heading over it.
func spanLabel(kind string, h *docparse.Heading) string {
	if h != nil {
		if t := strings.TrimSpace(StripComments(h.Text)); t != "" {
			return t
		}
	}

	return KindLabel(kind)
}

// KindLabel is a region kind as a label, "open-questions" as "Open
// questions", and "Document" for the empty kind.
func KindLabel(kind string) string {
	if kind == "" {
		return "Document"
	}

	words := strings.Split(kind, "-")
	words[0] = strings.ToUpper(words[0][:1]) + words[0][1:]

	return strings.Join(words, " ")
}

// slug is a label as an id: lower case, runs of anything but a letter or
// digit as one "-", and "section" for a label with neither.
func slug(label string) string {
	var b strings.Builder

	dash := false

	for _, r := range strings.ToLower(label) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)

			dash = false

			continue
		}

		if !dash && b.Len() > 0 {
			b.WriteByte('-')

			dash = true
		}
	}

	key := strings.TrimSuffix(b.String(), "-")
	if key == "" {
		return "section"
	}

	return key
}

// uniqueID suffixes an id already taken, by a heading or by a section,
// with -2, -3, and so on.
func uniqueID(taken map[string]bool, id string) string {
	out := id
	for n := 2; taken[out]; n++ {
		out = id + "-" + strconv.Itoa(n)
	}

	taken[out] = true

	return out
}
