package layout

import (
	"bytes"
	"slices"
	"strings"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/docparse"
)

// span is one piece of the document a section is made of: a depth-0
// region, or an H2 section outside every region. Lines are 1-based and
// inclusive; a region's span is the lines strictly between its markers.
type span struct {
	// Kind is the region kind, or "" for text outside every region.
	Kind string
	// From and Through bound the span's lines.
	From, Through int
	// Body is the first line of the region itself: From until an intro
	// before the region is attached, which moves From up and leaves Body.
	Body int
	// Heading is the span's first H2 to H6, nil when it has none.
	Heading *docparse.Heading
}

// cut cuts a document into spans: one per depth-0 region in document
// order, the ToC dropped, and every H2 section outside a region a span of
// its own, so a document with no regions at all gets one span per H2. Text
// outside a region with no H2 above it joins the next span, or the last
// when none follows; text that is only blank lines, an H1, comments, or a
// thematic break is dropped.
func cut(lines []string, regions []docparse.Region, headings []docparse.Heading) []span {
	var spans []span

	// gap splits the text before a region, or after the last; next is the
	// region that follows, nil after the last.
	gap := func(from, through int, next *docparse.Region) {
		introduces := false

		if next != nil {
			h := firstHeading(headings, next.Start+1, next.End-1)
			introduces = h != nil && h.Level > 2
		}

		spans = append(spans, gapSpans(lines, headings, from, through, introduces)...)
	}

	next := 1

	for i := range regions {
		r := regions[i]
		if r.Depth != 0 {
			continue
		}

		// Inference can give two regions that overlap, for two headings
		// of one kind with nothing between them. The first already holds
		// the second's lines, so the second is not a span of its own. An
		// inferred region may start on the line the one before ends on:
		// both lines are synthetic markers, and that is no overlap.
		if r.Start < next-2 {
			continue
		}

		gap(next, r.Start-1, &regions[i])

		next = r.End + 1
		if r.Kind == docparse.TocKind {
			continue
		}

		s := span{Kind: r.Kind, From: r.Start + 1, Through: r.End - 1, Body: r.Start + 1}
		s.Heading = firstHeading(headings, s.From, s.Through)
		spans = append(spans, s)
	}

	gap(next, len(lines), nil)

	return attachIntros(spans)
}

// gapSpans splits text outside every region at its H2s. A piece that
// opens with an H2 and has content under it is a span labelled by it; a
// piece before the first H2, an H2 with nothing under it, and, when
// introduces is set, the last H2 piece, are intro spans (Heading nil),
// kept only when they have content. introduces says the region after the
// gap opens with a heading deeper than H2, so the gap's last H2 is the
// heading over it ("## Implementation Phases" over "### Phase 1") and its
// paragraph opens that region's span.
func gapSpans(lines []string, headings []docparse.Heading, from, through int, introduces bool) []span {
	if from > through {
		return nil
	}

	var out []span

	start := from

	flush := func(end int, h *docparse.Heading, last bool) {
		if start > end {
			return
		}

		switch {
		case h != nil && (!hasContent(lines, start+1, end) || last && introduces):
			// A heading that only introduces the regions under it is not
			// a span of its own: it joins the next one, which shows it.
			out = append(out, span{From: start, Through: end, Body: start})
		case h != nil || hasContent(lines, start, end):
			out = append(out, span{From: start, Through: end, Body: start, Heading: h})
		}
	}

	var open *docparse.Heading

	for i := range headings {
		h := &headings[i]
		if h.Level != 2 || h.Line < from || h.Line > through {
			continue
		}

		flush(h.Line-1, open, false)
		start, open = h.Line, h
	}

	flush(through, open, true)

	return out
}

// attachIntros folds each intro span (outside every region, with no
// heading) into the span after it, or the one before when it is last.
func attachIntros(spans []span) []span {
	var out []span

	var pending *span

	for i := range spans {
		s := spans[i]

		if s.Kind == "" && s.Heading == nil {
			if pending == nil {
				pending = &spans[i]
			} else {
				pending.Through = s.Through
			}

			continue
		}

		if pending != nil {
			s.From = pending.From
			if s.Heading == nil {
				s.Heading = pending.Heading
			}

			pending = nil
		}

		out = append(out, s)
	}

	if pending != nil {
		if len(out) == 0 {
			return []span{*pending}
		}

		out[len(out)-1].Through = pending.Through
	}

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

// hasContent reports whether lines from through through hold anything a
// reader would see: not blank, not an H1, not only a comment, not a
// thematic break.
func hasContent(lines []string, from, through int) bool {
	for n := from; n <= through && n <= len(lines); n++ {
		t := strings.TrimSpace(lines[n-1])

		switch {
		case t == "", strings.HasPrefix(t, "# "), t == "#":
		case strings.HasPrefix(t, "<!--") && strings.HasSuffix(t, "-->"):
		case isThematicBreak(t):
		default:
			return true
		}
	}

	return false
}

// isThematicBreak reports a line of three or more -, *, or _ alone.
func isThematicBreak(t string) bool {
	t = strings.ReplaceAll(t, " ", "")
	if len(t) < 3 {
		return false
	}

	return strings.Trim(t, "-") == "" || strings.Trim(t, "*") == "" || strings.Trim(t, "_") == ""
}

// StripComments removes HTML comments from heading text, which keeps
// them: a template's placeholder heading "Phase 1: <!-- Name -->" reads
// "Phase 1:".
func StripComments(s string) string {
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

// blankFrontmatter returns a copy of src with the frontmatter block's
// lines emptied rather than removed, so every line number the layout
// reports is the document's own. The caller has already parsed the
// frontmatter, so both delimiters exist. pkg/export/html's and
// pkg/export/confluence's are its twins.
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
