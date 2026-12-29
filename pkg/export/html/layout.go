package html

// The kinds and the tab this package names more than once.
const (
	kindSummary      = "summary"
	kindScope        = "scope"
	kindConsequences = "consequences"
	kindProcedure    = "procedure"
	kindPhase        = "phase"
	tabOverview      = "Overview"
)

// tabLabels is the tab half of DESIGN-0025 §4's table: every region kind
// docz lays out and the tab it goes to. How a kind is laid out is
// pkg/layout's half (layout.ComponentFor). Tabs appear in the order their first region
// does, so the table carries no order of its own. A kind it does not list
// gets a tab of its own named by its heading.
var tabLabels = map[string]string{
	kindSummary:  tabOverview,
	"overview":   tabOverview,
	"objective":  tabOverview,
	"question":   tabOverview,
	"hypothesis": tabOverview,
	"context":    tabOverview,
	"goals":      tabOverview,
	"non-goals":  tabOverview,
	kindScope:    tabOverview,
	"when":       tabOverview,

	"prerequisites": tabOverview,
	"last-verified": tabOverview,

	"problem":         "Problem",
	"background":      "Background",
	"proposal":        "Proposal",
	"detailed-design": "Design",
	"decision":        "Decision",
	kindConsequences:  "Consequences",
	"alternatives":    "Alternatives",
	"risks":           "Risks",
	"criteria":        "Success",
	"api-changes":     "Interfaces",
	"data-model":      "Data model",
	kindPhase:         "Phases",
	"file-changes":    "Changes",
	"testing":         "Testing",
	"rollout":         "Rollout",
	"dependencies":    "Dependencies",
	"approach":        "Approach",
	"environment":     "Approach",
	"findings":        "Findings",
	"conclusion":      "Conclusion",
	"recommendation":  "Conclusion",
	kindProcedure:     "Procedures",
	"scenario":        "Scenarios",
	"escalation":      "Escalation",
	"open-questions":  "Open questions",
	"decisions":       "Decisions",
	"references":      "References",
}

// tabFor is a kind's tab, and false for a kind the table does not list.
func tabFor(kind string) (string, bool) {
	label, ok := tabLabels[kind]

	return label, ok
}
