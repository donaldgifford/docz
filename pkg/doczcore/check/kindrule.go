package check

import (
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// KindRule is what the catalogue knows about one region kind (DESIGN-0015
// §2): whether a document may hold more than one, and what its content has
// to look like.
//
// The catalogue is data, not an interface. Adding a kind is one map entry,
// which is the whole reason it grew from nine kinds to forty-one without a
// redesign when every built-in became a structured type, and to fifty when
// runbook joined them.
type KindRule struct {
	// Singleton is true when a document may hold only one region of this
	// kind under a given parent. Scoping by parent is what lets an ADR have
	// exactly one positive list inside each consequences region while an
	// IMPL has one tasks region inside each of five phases.
	Singleton bool

	// Check reports the content findings for one region of this kind, or
	// nil when the kind has no content rule. A kind with no rule is still a
	// named span a package reads, which is why it is in the catalogue at
	// all.
	//
	// region is the region's bytes, heading included, as kinds.RegionBytes
	// cuts them. at is the span, for the line numbers a finding needs.
	Check func(region []byte, at docparse.Region) []finding.Finding
}

// The kinds whose own content rules name them, so the catalogue key and the
// findings it produces cannot drift apart.
const (
	kindOpenQuestions = "open-questions"
	kindTasks         = "tasks"
)

// catalogue is the kind catalogue of DESIGN-0015 §2, fifty kinds since
// runbook's nine (DESIGN-0019 §5).
//
// A kind absent from it is well-formedness only: validate checks that its
// markers pair and nothing more. That is deliberate — an unknown kind is
// allowed (DESIGN-0015 Open Question 8), so a repo can mark up something
// docz has no opinion about and still have the markers checked.
//
// Content findings use the content.* family. DESIGN-0015 §4 names codes for
// the families that are about a document as a whole, and §2 gives each kind
// a content rule without naming one; region.* stays what §4 defines it as,
// presence and structure, and the rule a kind failed is content.*, with the
// finding's Kind saying which kind it was.
var catalogue = map[string]KindRule{
	// Spans docz owns and splices. Their content is checked against a fresh
	// render by the document-level ToC and index rules, not per region.
	docparse.TocKind:   {Singleton: true},
	docparse.IndexKind: {Singleton: true},

	// Shared across every type.
	"references":      {Singleton: true, Check: checkReferences},
	kindOpenQuestions: {Singleton: true, Check: checkOpenQuestions},
	"decisions":       {Singleton: true},

	// rfc and adr.
	"summary":      {Singleton: true},
	"alternatives": {Singleton: true},

	// adr and investigation.
	"context": {Singleton: true},

	// rfc at the top level, impl inside a phase. One rule, both positions.
	"criteria": {Singleton: true, Check: checkCriteria},

	// design and impl.
	"testing": {Singleton: true},

	// rfc.
	"problem":  {Singleton: true},
	"proposal": {Singleton: true},
	"risks":    {Singleton: true, Check: checkRisksTable},

	// adr.
	"decision":     {Singleton: true},
	"consequences": {Singleton: true},
	"positive":     {Singleton: true, Check: checkItems},
	"negative":     {Singleton: true, Check: checkItems},
	"neutral":      {Singleton: true, Check: checkItems},

	// design.
	"overview":        {Singleton: true},
	"background":      {Singleton: true},
	"detailed-design": {Singleton: true},
	"api-changes":     {Singleton: true},
	"data-model":      {Singleton: true},
	"rollout":         {Singleton: true},
	"goals":           {Singleton: true, Check: checkItems},
	"non-goals":       {Singleton: true, Check: checkItems},

	// investigation.
	"question":       {Singleton: true},
	"hypothesis":     {Singleton: true},
	"recommendation": {Singleton: true},
	"approach":       {Singleton: true, Check: checkOrderedList},
	"environment":    {Singleton: true, Check: checkEnvironmentTable},
	"findings":       {Singleton: true},
	"conclusion":     {Singleton: true},

	// impl.
	"objective":    {Singleton: true},
	"scope":        {Singleton: true},
	"in-scope":     {Singleton: true, Check: checkItems},
	"out-of-scope": {Singleton: true, Check: checkItems},
	"phase":        {Singleton: false},
	kindTasks:      {Singleton: true, Check: checkTasks},
	"file-changes": {Singleton: true, Check: checkFileChangesTable},
	"dependencies": {Singleton: true},

	// runbook (DESIGN-0019 §5). A procedure and a scenario each hold one
	// steps region, which Singleton's scoping by parent already allows.
	"last-verified": {Singleton: true, Check: checkLastVerifiedTable},
	"when":          {Singleton: true, Check: checkItems},
	"prerequisites": {Singleton: true, Check: checkItems},
	"procedure":     {Singleton: false},
	"steps":         {Singleton: true, Check: checkSteps},
	"verification":  {Singleton: true, Check: checkItems},
	"rollback":      {Singleton: true},
	"scenario":      {Singleton: false},
	"escalation":    {Singleton: true, Check: checkEscalationTable},
}

// checkReferences reports a top-level bullet with no markdown link. The
// reader is kinds.References, which is why the finding names the same
// bullet the parsed value would hold.
func checkReferences(region []byte, at docparse.Region) []finding.Finding {
	var out []finding.Finding

	for _, ref := range kinds.References(region) {
		if ref.URL != "" {
			continue
		}

		out = append(out, finding.Finding{
			Code:     finding.CodeReferencesNoLink,
			Severity: finding.SeverityOf(finding.CodeReferencesNoLink),
			Line:     at.Start + ref.Line,
			Kind:     "references",
			Detail:   fmt.Sprintf("reference has no link: %s", truncate(ref.Text)),
		})
	}

	return out
}

// checkOpenQuestions reports a section no question was read from, questions
// numbered out of order, and questions with no options.
//
// The first is the one the other two cannot see: both read what
// kinds.OpenQuestions returned, so a section it returned nothing for used to
// report nothing, and a reader drew it as plain text (INV-0042).
//
// Numbering is checked against the previous number rather than against
// position, because a gap is legitimate and a repeat or a reversal is not. A
// document that resolves nine of its ten questions and keeps the tenth for
// its alternatives — which the corpus does — numbers that survivor 10, and
// against position every such document reported a finding for doing the right
// thing. What is left is the error worth catching: two questions numbered the
// same, or a later question numbered lower than an earlier one, either of
// which makes a reference like "Open Question 4" ambiguous.
func checkOpenQuestions(region []byte, at docparse.Region) []finding.Finding {
	questions := kinds.OpenQuestions(region)
	if len(questions) == 0 {
		return unreadQuestions(region, at)
	}

	var out []finding.Finding

	prev := 0

	for _, q := range questions {
		if q.Number <= prev {
			out = append(out, finding.Finding{
				Code:     finding.CodeOpenQuestionsNumbering,
				Severity: finding.SeverityOf(finding.CodeOpenQuestionsNumbering),
				Line:     at.Start + q.Line,
				Kind:     kindOpenQuestions,
				Detail: fmt.Sprintf("question is numbered %d, which does not follow %d",
					q.Number, prev),
			})
		}

		prev = q.Number

		if len(q.Options) == 0 {
			out = append(out, finding.Finding{
				Code:     finding.CodeOpenQuestionsNoOptions,
				Severity: finding.SeverityOf(finding.CodeOpenQuestionsNoOptions),
				Line:     at.Start + q.Line,
				Kind:     kindOpenQuestions,
				Detail:   fmt.Sprintf("question %d has no lettered options", q.Number),
			})
		}
	}

	return out
}

// unreadQuestions reports an open-questions region that holds something and
// no question.
//
// An error, because it is the difference between what the author wrote and
// what every consumer sees: the layout model draws the section as text, the
// typed models report no questions, and a status rule that counts open
// questions counts none (INV-0042). It is about how the section is written
// and never about whether a question has been answered.
//
// One paragraph of prose is not reported. "None outstanding; see Decisions
// below." is the commonest honest way to say there are no questions, and it
// is what the section should say once they have moved elsewhere. Paragraphs
// rather than lines, because a sentence wrapped at 80 columns is as many
// lines as its author's editor made it.
func unreadQuestions(region []byte, at docparse.Region) []finding.Finding {
	body := kinds.Body(region)
	if body == "" {
		return nil
	}

	const want = `a question is a heading like "### 1. Title" with lettered options under it`

	unread := func(line int, detail string) []finding.Finding {
		return []finding.Finding{{
			Code:     finding.CodeOpenQuestionsUnread,
			Severity: finding.SeverityOf(finding.CodeOpenQuestionsUnread),
			Line:     line,
			Kind:     kindOpenQuestions,
			Detail:   detail,
		}}
	}

	for _, h := range docparse.Headings(region) {
		if h.Level != questionLevel {
			continue
		}

		return unread(at.Start+h.Line, fmt.Sprintf(
			"no question was read: %s, and this section has %q",
			want, "### "+truncate(h.Text)))
	}

	for _, item := range docparse.ListItems(region) {
		if item.Indent != 0 || item.Text == "" {
			continue
		}

		return unread(at.Start+item.Line,
			"questions are written as a list, so none was read: "+want)
	}

	if len(docparse.Tables(region)) == 0 && paragraphs(body) <= 1 {
		return nil
	}

	return unread(at.Start, "section has content and no question was read: "+want)
}

// questionLevel is the heading level kinds.OpenQuestions reads.
const questionLevel = 3

// paragraphs counts the runs of non-blank lines in a body.
func paragraphs(body string) int {
	n, inside := 0, false

	for line := range strings.SplitSeq(body, "\n") {
		blank := strings.TrimSpace(line) == ""
		if !blank && !inside {
			n++
		}

		inside = !blank
	}

	return n
}

// checkTasks reports a top-level bullet in a tasks region that is not a
// checkbox, and a nested checkbox.
//
// A nested checkbox is an error. The corpus has them and they read fine as
// prose, but they are not tasks: no consumer counts them, so a plan whose
// work is written that way reports progress it does not have (INV-0010 Obs
// 3, INV-0042).
func checkTasks(region []byte, at docparse.Region) []finding.Finding {
	var out []finding.Finding

	checkboxes := make(map[int]bool)
	for _, task := range docparse.TaskItems(region) {
		checkboxes[task.Line] = true

		if task.Indent > 0 {
			out = append(out, finding.Finding{
				Code:     finding.CodeTasksNestedCheckbox,
				Severity: finding.SeverityOf(finding.CodeTasksNestedCheckbox),
				Line:     at.Start + task.Line,
				Kind:     kindTasks,
				Detail: fmt.Sprintf("nested checkbox is not a task: %s",
					truncate(task.Text)),
			})
		}
	}

	for _, item := range docparse.ListItems(region) {
		if item.Indent > 0 || checkboxes[item.Line] || item.Text == "" {
			continue
		}

		out = append(out, finding.Finding{
			Code:     finding.CodeTasksNotCheckbox,
			Severity: finding.SeverityOf(finding.CodeTasksNotCheckbox),
			Line:     at.Start + item.Line,
			Kind:     kindTasks,
			Detail:   fmt.Sprintf("task list item is not a checkbox: %s", truncate(item.Text)),
		})
	}

	return append(out, checklistUnread(region, at)...)
}

// The content rules below check that what a region holds is the right
// shape. They do not check that it holds anything.
//
// An empty section is incomplete, not malformed, and completeness belongs to
// the type tier: DESIGN-0015 §4 names rfc.alternatives.empty,
// adr.decision.empty, adr.consequences.empty, and design.goals.empty as
// findings the type packages emit. Reporting emptiness here too would make
// `docz validate` fail on the document `docz create` had just written, which
// is the behaviour the zero-findings golden exists to prevent.

// checkCriteria reports a criteria region written as something other than
// dash bullets. The kind is documented as dash bullets, so a section written
// as a numbered list is a procedure rather than a checklist anyone can tick
// off.
func checkCriteria(region []byte, at docparse.Region) []finding.Finding {
	items := docparse.ListItems(region)
	if len(items) == 0 || len(kinds.Criteria(region)) > 0 {
		return nil
	}

	return []finding.Finding{{
		Code:     finding.CodeContentNotBullets,
		Severity: finding.SeverityOf(finding.CodeContentNotBullets),
		Line:     at.Start + items[0].Line,
		Kind:     "criteria",
		Detail:   "criteria are dash bullets, and this section has none",
	}}
}

// checkItems reports a region the catalogue says is a list of statements
// that holds prose instead.
func checkItems(region []byte, at docparse.Region) []finding.Finding {
	if len(kinds.Items(region)) > 0 || len(docparse.ListItems(region)) > 0 {
		return nil
	}

	if kinds.Body(region) == "" {
		return nil
	}

	return []finding.Finding{{
		Code:     finding.CodeContentNotBullets,
		Severity: finding.SeverityOf(finding.CodeContentNotBullets),
		Line:     at.Start,
		Detail:   "section is prose where the kind is a list of bullets",
	}}
}

// checkOrderedList reports an investigation's approach written as a bullet
// list. The steps are a sequence someone else has to replicate, and a bullet
// list does not say what order to do them in.
func checkOrderedList(region []byte, at docparse.Region) []finding.Finding {
	for _, item := range docparse.ListItems(region) {
		if item.Indent == 0 && !item.Ordered && item.Text != "" {
			return []finding.Finding{{
				Code:     finding.CodeContentNotOrdered,
				Severity: finding.SeverityOf(finding.CodeContentNotOrdered),
				Line:     at.Start + item.Line,
				Detail:   "steps are a sequence and should be a numbered list",
			}}
		}
	}

	return orderedUnread(region, at)
}

// checkSteps reports a runbook steps region whose list has no numbered item
// at all. A runbook is followed in order, again and again, and a bullet list
// does not say what that order is (DESIGN-0019 OQ 3). It is an error, unlike
// an investigation's approach, because steps are addressed by number: a
// list with no numbered item gives the runbook package no step to report.
//
// Bullets beside numbered steps are notes and pass, and a region with no
// list at all is incomplete rather than malformed, as checkTable treats a
// region with no table.
func checkSteps(region []byte, at docparse.Region) []finding.Finding {
	items := docparse.ListItems(region)
	if len(items) == 0 {
		return orderedUnread(region, at)
	}

	for _, item := range items {
		if item.Ordered {
			return nil
		}
	}

	return []finding.Finding{{
		Code:     finding.CodeStepsNotOrdered,
		Severity: finding.SeverityOf(finding.CodeStepsNotOrdered),
		Line:     at.Start + items[0].Line,
		Kind:     "steps",
		Detail:   "steps are a bullet list; number them so they can be followed and addressed",
	}}
}

func checkRisksTable(region []byte, at docparse.Region) []finding.Finding {
	return checkTable(region, at, "risks", "risk", "mitigation")
}

func checkEnvironmentTable(region []byte, at docparse.Region) []finding.Finding {
	return checkTable(region, at, "environment", "component")
}

func checkFileChangesTable(region []byte, at docparse.Region) []finding.Finding {
	return checkTable(region, at, "file-changes", "file", "action", "description")
}

func checkLastVerifiedTable(region []byte, at docparse.Region) []finding.Finding {
	return checkTable(region, at, "last-verified", "date", "pr", "commit", "verified by")
}

func checkEscalationTable(region []byte, at docparse.Region) []finding.Finding {
	return checkTable(region, at, "escalation", "who", "when", "how")
}

// checkTable reports a region the catalogue says holds a table that either
// has none or is missing a column the readers need.
//
// Only the first table is examined. A region with two is ambiguous about
// which one carries the data, and every reader in the module takes the
// first, so the check has to agree with them.
func checkTable(region []byte, at docparse.Region, kind string, columns ...string) []finding.Finding {
	tables := docparse.Tables(region)
	if len(tables) == 0 {
		// Nothing there at all is incomplete, not malformed. Prose where a
		// table belongs is the shape finding.
		if kinds.Body(region) == "" {
			return nil
		}

		return []finding.Finding{{
			Code:     finding.CodeContentNoTable,
			Severity: finding.SeverityOf(finding.CodeContentNoTable),
			Line:     at.Start,
			Kind:     kind,
			Detail:   "section is prose where the kind is a table",
		}}
	}

	have := make(map[string]bool, len(tables[0].Header))
	for _, cell := range tables[0].Header {
		have[strings.ToLower(strings.TrimSpace(cell))] = true
	}

	var missing []string

	for _, want := range columns {
		if !have[want] {
			missing = append(missing, want)
		}
	}

	if len(missing) == 0 {
		return nil
	}

	return []finding.Finding{{
		Code:     finding.CodeContentTableColumns,
		Severity: finding.SeverityOf(finding.CodeContentTableColumns),
		Line:     at.Start + tables[0].Line,
		Kind:     kind,
		Detail: fmt.Sprintf("table is missing the %s column(s)",
			strings.Join(missing, ", ")),
	}}
}

// truncate keeps a quoted excerpt short enough to read in a terminal.
func truncate(s string) string {
	const limit = 60

	if len(s) <= limit {
		return s
	}

	return s[:limit] + "…"
}
