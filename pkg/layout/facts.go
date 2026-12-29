package layout

// Facts is a section's typed data: one field per component, of which a
// section sets its own. Facts carry structure, state, and lines, and
// never content: a surface takes the content from its own render of the
// lines a fact names (DESIGN-0032 §2). The strings they do carry are
// names a surface labels things with: a token, a title, a marker's note.
//
// A few fields are for a Go writer and are not in the JSON (`json:"-"`):
// the text a type package parsed, which pkg/export/html writes through
// its own inline renderer so that it need not parse the document again.
type Facts struct {
	Phases       *PhasesFacts       `json:"phases,omitempty"`
	Questions    *QuestionsFacts    `json:"questions,omitempty"`
	Cards        *CardsFacts        `json:"cards,omitempty"`
	Scope        *CardsFacts        `json:"scope,omitempty"`
	Consequences *CardsFacts        `json:"consequences,omitempty"`
	Decision     *DecisionFacts     `json:"decision,omitempty"`
	Alternatives *AlternativesFacts `json:"alternatives,omitempty"`
	Risks        *RisksFacts        `json:"risks,omitempty"`
	Criteria     *CriteriaFacts     `json:"criteria,omitempty"`
	Checklist    *ChecklistFacts    `json:"checklist,omitempty"`
	Findings     *FindingsFacts     `json:"findings,omitempty"`
	Verdict      *VerdictFacts      `json:"verdict,omitempty"`
	Procedures   *ProceduresFacts   `json:"procedures,omitempty"`
	Scenarios    *ScenariosFacts    `json:"scenarios,omitempty"`
	LastVerified *LastVerifiedFacts `json:"last_verified,omitempty"`
}

// Count is a section's progress, for a rail or a heading to show beside
// its title with no component code: for phases, tasks checked of every
// task but the skipped, as impl.Doc.Progress counts them; for questions,
// those resolved of all, so Total less Done are still open.
type Count struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// Task states.
const (
	TaskOpen     = "open"
	TaskDone     = "done"
	TaskSkipped  = "skipped"
	TaskDeferred = "deferred"
)

// PhasesFacts is an IMPL's phases, as pkg/impl reads them.
type PhasesFacts struct {
	Phases []Phase `json:"phases"`
}

// Phase is one phase.
type Phase struct {
	// Token is the phase's token, the "1" of "Phase 1: Foundations".
	Token string `json:"token"`
	// Title is its title, the token left off.
	Title string `json:"title"`
	// Line is its heading's line, and Lines its span in the section.
	Line  int   `json:"line"`
	Lines Lines `json:"lines"`
	// Done and Total count as impl.Doc.Progress does: checked tasks over
	// every task but the skipped, so a deferred task counts in Total.
	Done  int `json:"done"`
	Total int `json:"total"`
	// Tasks are its tasks, in order.
	Tasks []Task `json:"tasks"`
	// TaskLists are its tasks regions, each the lines between its
	// markers; Criteria are its criteria regions.
	TaskLists []Lines `json:"task_lists"`
	Criteria  []Lines `json:"criteria"`
}

// Task is one task of a phase.
type Task struct {
	// ID is the task's id, "1.3" for the third task of phase 1.
	ID string `json:"id"`
	// State is open, done, skipped, or deferred.
	State string `json:"state"`
	// Note is a skipped or deferred marker's note.
	Note string `json:"note,omitempty"`
	// Lines are the task's lines, its continuation lines included.
	Lines Lines `json:"lines"`

	// Text is the task's text and NoteLine its marker's line, for a Go
	// writer.
	Text     string `json:"-"`
	NoteLine int    `json:"-"`
}

// QuestionsFacts is a document's open questions, as kinds reads them.
type QuestionsFacts struct {
	Questions []Question `json:"questions"`
}

// Question is one question.
type Question struct {
	// Number is the question's number, and Title its heading's text.
	Number int    `json:"number"`
	Title  string `json:"title"`
	// Line is its heading's line, and Lines its span through the line
	// before the next question.
	Line  int   `json:"line"`
	Lines Lines `json:"lines"`
	// Options are its lettered options.
	Options []Option `json:"options"`
	// Resolved is its resolution, nil while it is open.
	Resolved *Resolution `json:"resolved,omitempty"`
	// Resolutions are the lines of each blockquote that records the
	// resolution or a revision of it, in order.
	Resolutions []Lines `json:"resolutions"`
}

// Option is one lettered option of a question.
type Option struct {
	Letter      string `json:"letter"`
	Line        int    `json:"line"`
	Recommended bool   `json:"recommended"`
}

// Resolution is a question's "> **Resolved DATE: (a).**" line.
type Resolution struct {
	Choice string `json:"choice"`
	Date   string `json:"date"`
	Line   int    `json:"line"`
}

// Card variants.
const (
	VariantOK      = "ok"
	VariantBad     = "bad"
	VariantNeutral = "neutral"
)

// CardsFacts is a section drawn as a row of cards: goals beside
// non-goals, in scope beside out of scope, an ADR's consequences.
type CardsFacts struct {
	Cards []Card `json:"cards"`
}

// Card is one card.
type Card struct {
	// Kind is the region kind the card stands for.
	Kind string `json:"kind"`
	// Variant is ok, bad, or neutral.
	Variant string `json:"variant"`
	// Label is the card's label when the region has no heading of its
	// own.
	Label string `json:"label"`
	// Lines are the region's lines.
	Lines Lines `json:"lines"`
	// Heading is the line of the heading that labels the card, the first
	// thing in it; 0 when it has none and Label stands.
	Heading int `json:"heading"`
}

// DecisionFacts is an ADR's decision.
type DecisionFacts struct {
	// Line is the first line of the block a surface draws as a callout:
	// the first thing after the region's heading.
	Line int `json:"line"`
}

// AlternativesFacts is the alternatives a document weighed.
type AlternativesFacts struct {
	// Form is "sections" when each alternative is a heading and what is
	// under it, and "items" when each is a bold-led bullet.
	Form         string        `json:"form"`
	Alternatives []Alternative `json:"alternatives"`
}

// Alternative forms.
const (
	FormSections = "sections"
	FormItems    = "items"
)

// Alternative is one alternative.
type Alternative struct {
	// Line is its heading's or its bullet's line; Lines its span, which
	// for a bullet is the one line.
	Line  int   `json:"line"`
	Lines Lines `json:"lines"`
	// Chosen reports the alternative the document says it picked.
	Chosen bool `json:"chosen"`

	// Label, Title, and Text are kinds.Alternative's, for a Go writer.
	Label string `json:"-"`
	Title string `json:"-"`
	Text  string `json:"-"`
}

// RisksFacts is a risks region's tables, whose likelihood and impact
// cells a surface tints.
type RisksFacts struct {
	Tables []Table `json:"tables"`
}

// Table is one pipe table.
type Table struct {
	// Line is the header row's line, and Rows the number of data rows.
	Line int `json:"line"`
	Rows int `json:"rows"`
}

// CriteriaFacts is a document's success criteria.
type CriteriaFacts struct {
	Criteria []Criterion `json:"criteria"`
}

// Criterion is one criterion.
type Criterion struct {
	Line int `json:"line"`
	// Executable reports a criterion that names a command to run.
	Executable bool `json:"executable"`
}

// ChecklistFacts is a region whose lists a surface draws as open tasks.
type ChecklistFacts struct {
	// Items are the top-level list items' lines.
	Items []int `json:"items"`
}

// FindingsFacts is an investigation's findings.
type FindingsFacts struct {
	Findings []Finding `json:"findings"`
}

// Finding is one finding: a level-3 heading and what is under it.
type Finding struct {
	Title string `json:"title"`
	Line  int    `json:"line"`
	Lines Lines  `json:"lines"`
}

// Verdicts.
const (
	VerdictYes          = "yes"
	VerdictNo           = "no"
	VerdictInconclusive = "inconclusive"
	VerdictUnknown      = "unknown"
)

// VerdictFacts is an investigation's answer.
type VerdictFacts struct {
	// Line is the **Answer:** line.
	Line int `json:"line"`
	// Verdict is yes, no, inconclusive, or unknown, as
	// investigation.Parse reads the answer's first word.
	Verdict string `json:"verdict"`

	// Answer is the answer's text, for a Go writer.
	Answer string `json:"-"`
}

// ProceduresFacts is a runbook's procedures.
type ProceduresFacts struct {
	Procedures []Procedure `json:"procedures"`
}

// Procedure is one procedure.
type Procedure struct {
	Token string `json:"token"`
	Title string `json:"title"`
	Line  int    `json:"line"`
	Lines Lines  `json:"lines"`
	// Steps and Rollback are its steps; StepLists, Verification, and
	// RollbackLists are the regions that hold them, each the lines
	// between its markers.
	Steps         []Step  `json:"steps"`
	Rollback      []Step  `json:"rollback"`
	StepLists     []Lines `json:"step_lists"`
	Verification  []Lines `json:"verification"`
	RollbackLists []Lines `json:"rollback_lists"`
}

// Step is one step of a procedure, a rollback, or a scenario.
type Step struct {
	// ID is the step's id, "2B.3" or "S1.2" or "2B.R1".
	ID string `json:"id"`
	// Lines are the step's lines, its commands included.
	Lines Lines `json:"lines"`
	// Children are the steps nested under it.
	Children []Step `json:"children"`

	// Text, Commands, and Expected are runbook.Step's, for a Go writer.
	Text     string    `json:"-"`
	Commands []Command `json:"-"`
	Expected string    `json:"-"`
}

// Command is a fenced block under a step, for a Go writer.
type Command struct {
	Lang, Body string
}

// ScenariosFacts is a runbook's troubleshooting scenarios.
type ScenariosFacts struct {
	Scenarios []Scenario `json:"scenarios"`
}

// Scenario is one scenario.
type Scenario struct {
	// Index is the scenario's 1-based place, the 1 of step id "S1.2".
	Index int `json:"index"`
	// Name is what a surface titles it: its symptom, else its heading
	// without the "Scenario:" prefix.
	Name  string `json:"name"`
	Line  int    `json:"line"`
	Lines Lines  `json:"lines"`
	// Steps are its steps, and StepLists the regions that hold them.
	Steps     []Step  `json:"steps"`
	StepLists []Lines `json:"step_lists"`

	// Symptom, Alert, and LikelyCause are runbook.Scenario's, for a Go
	// writer.
	Symptom     string `json:"-"`
	Alert       string `json:"-"`
	LikelyCause string `json:"-"`
}

// LastVerifiedFacts is a runbook's Last Verified table.
type LastVerifiedFacts struct {
	// Line is the table's header row, 0 when the region has no table.
	Line int `json:"line"`
}
