package html

import (
	"slices"
	"strconv"
	"strings"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v2/pkg/layout"
)

// section is one span of the document that a tab shows: a depth-0 region,
// or an H2 section outside every region, as pkg/layout cut it (a region
// of one of the model's sections). Lines are 1-based and inclusive; a
// region's span is the lines strictly between its markers.
type section struct {
	// Kind is the region kind, or "" for text outside every region.
	Kind string
	// From and Through bound the span's lines.
	From, Through int
	// Body is the first line of the region itself: From until an intro
	// before the region is attached, which moves From up and leaves Body.
	Body int
	// Heading is the span's first H2 to H6, nil when it has none.
	Heading *docparse.Heading
	// Model is the model's section the span is a region of, whose facts
	// lay it out.
	Model *layout.Section
}

// tab is one tab and its panel.
type tab struct {
	// Key names the tab: data-tab and the panel's id after "p-".
	Key string
	// Label is the tab's text.
	Label string
	// Sections are the spans the panel shows, in document order.
	Sections []section
}

// tabsOf places each section in a tab: the tab its kind's row names, which
// it shares with every other section naming that tab, or else a tab of its
// own labelled by its heading. Tabs appear in the order of their first
// section, and keys are unique.
func tabsOf(spans []section) []tab {
	taken := make(map[string]bool)
	byLabel := make(map[string]int)

	var out []tab

	for _, s := range spans {
		label, shared := tabFor(s.Kind)

		if !shared {
			label = sectionLabel(s)
		} else if i, ok := byLabel[label]; ok {
			out[i].Sections = append(out[i].Sections, s)

			continue
		}

		if shared {
			byLabel[label] = len(out)
		}

		out = append(out, tab{Key: uniqueKey(taken, tabKey(label)), Label: label, Sections: []section{s}})
	}

	return out
}

// sectionLabel is the section's heading text, else its kind as words.
func sectionLabel(s section) string {
	if s.Heading != nil && strings.TrimSpace(stripComments(s.Heading.Text)) != "" {
		return strings.TrimSpace(stripComments(s.Heading.Text))
	}

	if s.Kind == "" {
		return "Document"
	}

	words := strings.Split(s.Kind, "-")
	words[0] = strings.ToUpper(words[0][:1]) + words[0][1:]

	return strings.Join(words, " ")
}

// tabKey is a label as a tab name: lower case, runs of anything but a
// letter or digit as one "-".
func tabKey(label string) string {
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
		return "tab"
	}

	return key
}

// uniqueKey suffixes a key already taken with -2, -3, and so on.
func uniqueKey(taken map[string]bool, key string) string {
	out := key
	for n := 2; taken[out]; n++ {
		out = key + "-" + strconv.Itoa(n)
	}

	taken[out] = true

	return out
}

// firstHeading is the first heading on lines from through through.
func firstHeading(headings []docparse.Heading, from, through int) *docparse.Heading {
	i := slices.IndexFunc(headings, func(h docparse.Heading) bool {
		return h.Line >= from && h.Line <= through
	})
	if i < 0 {
		return nil
	}

	return &headings[i]
}

// stripComments removes HTML comments from heading text, which keeps them:
// a template's placeholder heading "Phase 1: <!-- Name -->" reads "Phase 1:".
func stripComments(s string) string {
	for {
		i := strings.Index(s, "<!--")
		if i < 0 {
			return s
		}

		j := strings.Index(s[i:], "-->")
		if j < 0 {
			return s[:i]
		}

		s = s[:i] + s[i+j+3:]
	}
}
