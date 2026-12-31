package layout

import (
	"regexp"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/adr"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
	"github.com/donaldgifford/docz/v3/pkg/investigation"
	"github.com/donaldgifford/docz/v3/pkg/runbook"
)

func (b *builder) runbookDoc(sec *Section) *runbook.Doc {
	b.once("runbook", sec.Lines.Start, func() error {
		v, err := runbook.Parse(b.src)
		if err == nil {
			b.runbook = &v
		}

		return err
	})

	return b.runbook
}

func (b *builder) adrDoc(sec *Section) *adr.Doc {
	b.once("adr", sec.Lines.Start, func() error {
		v, err := adr.Parse(b.src)
		if err == nil {
			b.adr = &v
		}

		return err
	})

	return b.adr
}

func (b *builder) invDoc(sec *Section) *investigation.Doc {
	b.once("investigation", sec.Lines.Start, func() error {
		v, err := investigation.Parse(b.src)
		if err == nil {
			b.inv = &v
		}

		return err
	})

	return b.inv
}

// procedures reads a section of procedure regions: for each region, the
// procedure pkg/runbook found inside it.
func (b *builder) procedures(sec *Section) bool {
	var out []Procedure

	for _, lr := range sec.Regions {
		r, ok := b.region(lr)
		if !ok {
			continue
		}

		doc := b.runbookDoc(sec)
		if doc == nil {
			return false
		}

		for i := range doc.Procedures {
			pr := &doc.Procedures[i]
			if pr.Line <= r.Start || pr.Line >= r.End {
				continue
			}

			out = append(out, Procedure{
				Token: pr.Token, Title: pr.Title,
				Line: pr.Line, Lines: lr.Lines,
				Steps:         steps(pr.Steps),
				Rollback:      steps(pr.Rollback),
				StepLists:     b.childrenOf(r, "steps"),
				Verification:  b.childrenOf(r, "verification"),
				RollbackLists: b.childrenOf(r, "rollback"),
			})

			break
		}
	}

	if len(out) == 0 {
		return false
	}

	sec.Facts = &Facts{Procedures: &ProceduresFacts{Procedures: out}}

	return true
}

// steps are a runbook's steps, children nested.
func steps(in []runbook.Step) []Step {
	out := make([]Step, 0, len(in))

	for i := range in {
		st := &in[i]

		step := Step{
			ID: st.ID, Lines: Lines{Start: st.Line, End: st.EndLine},
			Children: steps(st.Children),
			Text:     st.Text, Expected: st.Expected,
		}

		for _, c := range st.Commands {
			step.Commands = append(step.Commands, Command{Lang: c.Lang, Body: c.Body})
		}

		out = append(out, step)
	}

	return out
}

// scenarios reads a section of scenario regions: for each region, the
// scenario pkg/runbook found under a heading inside it.
func (b *builder) scenarios(sec *Section) bool {
	var out []Scenario

	for _, lr := range sec.Regions {
		r, ok := b.region(lr)
		if !ok {
			continue
		}

		doc := b.runbookDoc(sec)
		if doc == nil {
			return false
		}

		for i := range doc.Scenarios {
			sc := &doc.Scenarios[i]
			if sc.Line <= r.Start || sc.Line >= r.End {
				continue
			}

			h := b.headingAt(sc.Line)
			if h == nil {
				break
			}

			out = append(out, Scenario{
				Index: sc.Index, Name: scenarioName(sc, h),
				Line: sc.Line, Lines: lr.Lines,
				Steps:     steps(sc.Steps),
				StepLists: b.childrenOf(r, "steps"),
				Symptom:   sc.Symptom, Alert: sc.Alert, LikelyCause: sc.LikelyCause,
			})

			break
		}
	}

	if len(out) == 0 {
		return false
	}

	sec.Facts = &Facts{Scenarios: &ScenariosFacts{Scenarios: out}}

	return true
}

// scenarioName is the scenario's symptom, else its heading without the
// "Scenario:" prefix.
func scenarioName(sc *runbook.Scenario, h *docparse.Heading) string {
	if sc.Symptom != "" {
		return sc.Symptom
	}

	t := strings.TrimSpace(StripComments(h.Text))
	if i := strings.Index(t, ":"); i >= 0 {
		return strings.TrimSpace(t[i+1:])
	}

	return t
}

// decision reads an ADR's decision: the first line of the first block
// after the region's heading. A region that opens with another heading
// (a template nobody filled in, whose first content is "Supporting Data")
// states no decision, and is text.
func (b *builder) decision(sec *Section) bool {
	lr := sec.Regions[0]

	from := lr.Body
	if h := firstHeading(b.headings, lr.Body, lr.Lines.End); h != nil {
		from = h.Line + 1
	}

	line := b.firstContentLine(from, lr.Lines.End)
	if line == 0 || firstHeading(b.headings, line, line) != nil {
		return false
	}

	sec.Facts = &Facts{Decision: &DecisionFacts{Line: line}}

	return true
}

// firstContentLine is the first line from through through holding
// anything but blank space or a comment, 0 when none does.
func (b *builder) firstContentLine(from, through int) int {
	for n := max(from, 1); n <= through && n <= len(b.lines); n++ {
		t := strings.TrimSpace(b.lines[n-1])
		if t == "" {
			continue
		}

		if strings.HasPrefix(t, "<!--") {
			if end := commentEnd(b.lines, n, through); end > 0 {
				n = end

				continue
			}
		}

		return n
	}

	return 0
}

// card is the lines from through through as a card: labelled by its
// heading when that is the first thing in it, else by label.
func (b *builder) card(kind, variant, label string, from, through int) Card {
	// A region with nothing between its markers is empty, at the line
	// after its end.
	c := Card{Kind: kind, Variant: variant, Label: label, Lines: Lines{Start: min(from, through+1), End: through}}

	if h := firstHeading(b.headings, from, through); h != nil && h.Line == b.firstContentLine(from, through) {
		c.Heading = h.Line
	}

	return c
}

// cardStyle is a child region's card: its variant and the label it takes
// when it has no heading.
type cardStyle struct {
	Variant, Label string
}

// childCards are the cards of a section whose region holds child regions,
// one per child of a kind in styles. The section's lines stop one short of
// its region's end, which is where an inferred last child ends too.
func (b *builder) childCards(sec *Section, styles map[string]cardStyle) *CardsFacts {
	var out []Card

	for _, c := range b.regions {
		st, ok := styles[c.Kind]
		if !ok || c.Depth != 1 || c.Start < sec.Regions[0].Body || c.End > sec.Lines.End+1 {
			continue
		}

		out = append(out, b.card(c.Kind, st.Variant, st.Label, c.Start+1, c.End-1))
	}

	if len(out) == 0 {
		return nil
	}

	return &CardsFacts{Cards: out}
}

// consequences reads an ADR's consequences: a card for each of the
// positive, negative, and neutral regions, when pkg/adr reads the
// document.
func (b *builder) consequences(sec *Section) bool {
	if b.adrDoc(sec) == nil {
		return false
	}

	cards := b.childCards(sec, map[string]cardStyle{
		"positive": {VariantOK, "Positive"},
		"negative": {VariantBad, "Negative"},
		"neutral":  {VariantNeutral, "Neutral"},
	})
	if cards == nil {
		return false
	}

	sec.Facts = &Facts{Consequences: cards}

	return true
}

// chosen reads an alternative as the one picked: "(chosen)" or "(selected)"
// in its title, or a text that opens by saying so.
var chosen = regexp.MustCompile(`(?i)\((chosen|selected)\b|^\W*(chosen|selected)\b`)

// alternatives reads the alternatives kinds finds in each region:
// level-3 sections, or bold-led bullets. The form is the first's.
func (b *builder) alternatives(sec *Section) bool {
	facts := &AlternativesFacts{Form: FormItems}

	for _, lr := range sec.Regions {
		r, ok := b.region(lr)
		if !ok {
			continue
		}

		alts := kinds.ShiftAlternatives(kinds.Alternatives(kinds.RegionBytes(b.body, r)), r)
		if len(alts) == 0 {
			continue
		}

		sections := b.headingAt(alts[0].Line) != nil
		if sections && len(facts.Alternatives) == 0 {
			facts.Form = FormSections
		}

		for i, a := range alts {
			end := a.Line

			if sections {
				end = lr.Lines.End
				if i+1 < len(alts) {
					end = alts[i+1].Line - 1
				}
			}

			facts.Alternatives = append(facts.Alternatives, Alternative{
				Line: a.Line, Lines: Lines{Start: a.Line, End: end},
				Chosen: chosen.MatchString(a.Title) || chosen.MatchString(a.Text),
				Label:  a.Label, Title: a.Title, Text: a.Text,
			})
		}
	}

	if len(facts.Alternatives) == 0 {
		return false
	}

	sec.Facts = &Facts{Alternatives: facts}

	return true
}

// findings reads an investigation's findings: one per level-3 heading in
// the section, with what is under it.
func (b *builder) findings(sec *Section) bool {
	var out []Finding

	for _, h := range b.headings {
		if h.Level != 3 || h.Line < sec.Regions[0].Body || h.Line > sec.Lines.End {
			continue
		}

		if n := len(out); n > 0 {
			out[n-1].Lines.End = h.Line - 1
		}

		out = append(out, Finding{
			Title: strings.TrimSpace(StripComments(h.Text)),
			Line:  h.Line, Lines: Lines{Start: h.Line, End: sec.Lines.End},
		})
	}

	if len(out) == 0 {
		return false
	}

	sec.Facts = &Facts{Findings: &FindingsFacts{Findings: out}}

	return true
}

// answerLine reads the **Answer:** field, either bold spelling.
var answerLine = regexp.MustCompile(`^\s*\*\*Answer(:\*\*|\*\*:)`)

// verdict reads an investigation's conclusion: the **Answer:** line, and
// pkg/investigation's reading of the answer's first word.
func (b *builder) verdict(sec *Section) bool {
	inv := b.invDoc(sec)
	if inv == nil || inv.Answer == "" {
		return false
	}

	for n := sec.Regions[0].Body; n <= sec.Lines.End && n <= len(b.lines); n++ {
		if n < 1 || !answerLine.MatchString(b.lines[n-1]) {
			continue
		}

		sec.Facts = &Facts{Verdict: &VerdictFacts{Line: n, Verdict: inv.Verdict.String(), Answer: inv.Answer}}

		return true
	}

	return false
}
