package layout

// The components a section can be drawn with: DESIGN-0025 §4's table, as
// DESIGN-0032 §2 names them. The list is closed; a surface draws a name it
// does not know as text, so a newer layout never breaks an older surface.
const (
	// Text is the section's markdown as it is.
	Text = "text"
	// Cards pairs goals and non-goals as an ok and a neutral card.
	Cards = "cards"
	// Scope pairs in-scope and out-of-scope as an ok and a bad card.
	Scope = "scope"
	// Decision opens with the decision's first block in a callout.
	Decision = "decision"
	// Consequences is three cards: positive, negative, neutral.
	Consequences = "consequences"
	// Alternatives is one card per alternative.
	Alternatives = "alternatives"
	// Risks tints the risks table's likelihood and impact cells.
	Risks = "risks"
	// Criteria is one ok card per criterion.
	Criteria = "criteria"
	// Checklist draws the region's lists as open tasks.
	Checklist = "checklist"
	// Phases is the task filter, then one card per phase.
	Phases = "phases"
	// Findings is one card per finding.
	Findings = "findings"
	// Verdict opens with the **Answer:** line as a verdict.
	Verdict = "verdict"
	// Procedures is a runbook's procedures, steps numbered.
	Procedures = "procedures"
	// Scenarios is one expandable per runbook scenario.
	Scenarios = "scenarios"
	// LastVerified is a card around the Last Verified table.
	LastVerified = "last-verified"
	// Questions is one expandable per open question.
	Questions = "questions"
)

// Components lists every component name, in the order the schema does.
func Components() []string {
	return []string{
		Text, Cards, Scope, Decision, Consequences, Alternatives, Risks,
		Criteria, Checklist, Phases, Findings, Verdict, Procedures,
		Scenarios, LastVerified, Questions,
	}
}

// The region kinds this package names more than once.
const (
	kindSummary      = "summary"
	kindScope        = "scope"
	kindConsequences = "consequences"
	kindProcedure    = "procedure"
	kindPhase        = "phase"
	kindQuestions    = "open-questions"
)

// components is every region kind docz lays out as something other than
// text. A kind it does not list, a custom one included, is text.
var components = map[string]string{
	"goals":          Cards,
	"non-goals":      Cards,
	kindScope:        Scope,
	"prerequisites":  Checklist,
	"last-verified":  LastVerified,
	"decision":       Decision,
	kindConsequences: Consequences,
	"alternatives":   Alternatives,
	"risks":          Risks,
	"criteria":       Criteria,
	kindPhase:        Phases,
	"findings":       Findings,
	"conclusion":     Verdict,
	kindProcedure:    Procedures,
	"scenario":       Scenarios,
	kindQuestions:    Questions,
}

// ComponentFor is the component a region of kind is drawn with: [Text]
// for a kind docz has no component for, the empty kind of text outside
// every region included.
func ComponentFor(kind string) string {
	if c, ok := components[kind]; ok {
		return c
	}

	return Text
}
