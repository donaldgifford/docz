package layout

import (
	"regexp"
	"strings"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/kinds"
)

// resolutionLine opens a blockquote that records a question's resolution
// or a revision of it.
var resolutionLine = regexp.MustCompile(`^\s*>\s*\*{0,2}(Resolved|Revised)\b`)

// questions reads an open-questions section: each question kinds finds,
// from its heading through the line before the next.
func (b *builder) questions(sec *Section) bool {
	var out []Question

	for _, lr := range sec.Regions {
		r, ok := b.region(lr)
		if !ok {
			continue
		}

		qs := kinds.ShiftQuestions(kinds.OpenQuestions(kinds.RegionBytes(b.body, r)), r)

		for i := range qs {
			q := &qs[i]

			end := lr.Lines.End
			if i+1 < len(qs) {
				end = qs[i+1].Line - 1
			}

			question := Question{
				Number: q.Number, Title: q.Title,
				Line: q.Line, Lines: Lines{Start: q.Line, End: end},
				Options:     make([]Option, 0, len(q.Options)),
				Resolutions: b.resolutions(q.Line+1, end),
			}

			for _, o := range q.Options {
				question.Options = append(question.Options, Option{Letter: o.Letter, Line: o.Line, Recommended: o.Recommended})
			}

			if q.Resolved != nil {
				question.Resolved = &Resolution{Choice: q.Resolved.Choice, Date: q.Resolved.Date, Line: q.Resolved.Line}
			}

			out = append(out, question)
		}
	}

	if len(out) == 0 {
		return false
	}

	sec.Facts = &Facts{Questions: &QuestionsFacts{Questions: out}}

	return true
}

// resolutions are the blockquotes on lines from through through that open
// with "Resolved" or "Revised", each from its first line through its last.
func (b *builder) resolutions(from, through int) []Lines {
	out := []Lines{}

	for n := from; n <= through && n <= len(b.lines); n++ {
		if !strings.HasPrefix(strings.TrimSpace(b.lines[n-1]), ">") {
			continue
		}

		end := quoteEnd(b.lines, n, through)

		if resolutionLine.MatchString(b.lines[n-1]) {
			out = append(out, Lines{Start: n, End: end})
		}

		n = end
	}

	return out
}

// quoteEnd is the last line of the blockquote that starts on line n: the
// line before the first blank line, or before the first line with no ">"
// that cannot continue a paragraph.
func quoteEnd(lines []string, n, through int) int {
	end := n

	for m := n + 1; m <= through && m <= len(lines); m++ {
		line := lines[m-1]
		t := strings.TrimSpace(line)

		if t == "" {
			break
		}

		if !strings.HasPrefix(t, ">") && (atxHeading.MatchString(line) || fenceOpen.MatchString(line) ||
			strings.HasPrefix(t, "<!--") || isThematicBreak(t) || interruptingItem(line)) {
			break
		}

		end = m
	}

	return end
}
