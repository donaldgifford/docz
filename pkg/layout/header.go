package layout

import (
	"regexp"
	"strings"
)

// typeLabels are the built-in types' singular labels for the eyebrow; a
// custom type shows its name.
var typeLabels = map[string]string{
	"rfc": "RFC", "adr": "ADR", "design": "Design", "impl": "Implementation plan",
	"investigation": "Investigation", "runbook": "Runbook",
}

// TypeLabel is a type's label in the eyebrow: a built-in's singular name,
// "Implementation plan" for impl, and a custom type's own name.
func TypeLabel(typeName string) string {
	if l := typeLabels[typeName]; l != "" {
		return l
	}

	return typeName
}

// Eyebrow is "site · Label", or whichever of the two exists.
func Eyebrow(site, typeName string) string {
	label := TypeLabel(typeName)

	switch {
	case site != "" && label != "":
		return site + " · " + label
	case site != "":
		return site
	default:
		return label
	}
}

// summaryKinds are the regions whose lead paragraph can be the header's
// summary, in no order: the first one in the document wins.
var summaryKinds = map[string]bool{
	kindSummary: true, "overview": true, "objective": true,
	"question": true, "hypothesis": true, "context": true,
}

// summary is the lead paragraph of the first summary-like span: the first
// block after its headings and comments, when that block is a paragraph.
// A span that opens with anything else, a list or a table or a fence,
// gives no summary.
func summary(lines []string, spans []span) *Lines {
	for _, s := range spans {
		if summaryKinds[s.Kind] {
			return leadParagraph(lines, s.From, s.Through)
		}
	}

	return nil
}

var (
	atxHeading = regexp.MustCompile(`^ {0,3}#{1,6}(\s|$)`)
	setextLine = regexp.MustCompile(`^ {0,3}(=+|-+)\s*$`)
	fenceOpen  = regexp.MustCompile("^ {0,3}(```|~~~)")
	listItem   = regexp.MustCompile(`^ {0,3}([-*+]|\d{1,9}[.)])(\s|$)`)
	tableRule  = regexp.MustCompile(`^ {0,3}\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
)

// leadParagraph reads lines from through through as CommonMark blocks,
// far enough to tell whether the first one a reader sees is a paragraph,
// and returns that paragraph's lines. It needs no parser: it only has to
// skip blank lines, comments, and headings, and to know a paragraph's
// first and last line.
func leadParagraph(lines []string, from, through int) *Lines {
	through = min(through, len(lines))

	for n := from; n <= through; n++ {
		line := lines[n-1]
		t := strings.TrimSpace(line)

		switch {
		case t == "", atxHeading.MatchString(line):
			continue
		case strings.HasPrefix(t, "<!--"):
			end := commentEnd(lines, n, through)
			if end == 0 {
				return nil
			}

			n = end

			continue
		case !opensParagraph(lines, n, through):
			return nil
		}

		end := paragraphEnd(lines, n, through)
		if end < through && setextLine.MatchString(lines[end]) {
			// The paragraph is a setext heading's text.
			n = end + 1

			continue
		}

		return &Lines{Start: n, End: end}
	}

	return nil
}

// commentEnd is the line a comment opened on line n closes on, when
// nothing follows the close; 0 for a comment with text after it, which is
// an HTML block a reader sees, and for one that never closes.
func commentEnd(lines []string, n, through int) int {
	for m := n; m <= through; m++ {
		t := strings.TrimSpace(lines[m-1])

		i := strings.Index(t, "-->")
		if i < 0 {
			continue
		}

		if strings.TrimSpace(t[i+3:]) != "" {
			return 0
		}

		return m
	}

	return 0
}

// opensParagraph reports whether the block that starts on line n is a
// paragraph: not a list, a quote, a fence, a table, an HTML block, a
// thematic break, or indented code.
func opensParagraph(lines []string, n, through int) bool {
	line := lines[n-1]
	t := strings.TrimSpace(line)

	switch {
	case strings.HasPrefix(line, "    "), strings.HasPrefix(line, "\t"):
		return false
	case strings.HasPrefix(t, ">"), strings.HasPrefix(t, "<"):
		return false
	case fenceOpen.MatchString(line), listItem.MatchString(line), isThematicBreak(t):
		return false
	case strings.Contains(t, "|") && n < through && tableRule.MatchString(lines[n]) && strings.Contains(lines[n], "-"):
		return false
	}

	return true
}

// paragraphEnd is the last line of the paragraph that starts on line n:
// the line before the first blank line or the first line that interrupts
// a paragraph.
func paragraphEnd(lines []string, n, through int) int {
	end := n

	for m := n + 1; m <= through; m++ {
		line := lines[m-1]
		t := strings.TrimSpace(line)

		if t == "" || atxHeading.MatchString(line) || fenceOpen.MatchString(line) ||
			strings.HasPrefix(t, ">") || strings.HasPrefix(t, "<!--") || setextLine.MatchString(line) ||
			isThematicBreak(t) || interruptingItem(line) {
			break
		}

		end = m
	}

	return end
}

// interruptingItem reports a list item that can interrupt a paragraph: a
// bullet with text, or an ordered item numbered 1 with text.
func interruptingItem(line string) bool {
	m := listItem.FindStringSubmatch(line)
	if len(m) < 2 || strings.TrimSpace(line[len(m[0]):]) == "" {
		return false
	}

	marker := m[1]

	return len(marker) == 1 || marker == "1." || marker == "1)"
}
