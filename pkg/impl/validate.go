package impl

import (
	"errors"
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// statusCompleted is the one status a rule reads, folded: a repo may
// capitalise its statuses however it likes.
const statusCompleted = "completed"

// Validate reports the findings only the typed model can see.
//
// It is the type tier of DESIGN-0015 §4, not the whole of validation: the
// generic tier (validate.Document) checks markers, frontmatter, and region
// presence against the document's schema, and the two run side by side. So
// nothing here repeats a generic finding — a phase with no tasks region is
// region.missing there and impl.phase.no-tasks here, and the two say
// different things: one that the section is absent, one that the plan has a
// phase nobody can make progress on.
//
// A document Parse rejects yields exactly one finding. Every check below
// reads a parsed Doc, so reporting more would mean guessing at a document the
// parser could not read.
func Validate(doc []byte) []finding.Finding {
	// The same conversion Parse makes, so the rules below read the bytes
	// the parsed lines number.
	doc = docfile.NormalizeLineEndings(doc)

	parsed, err := Parse(doc)

	return typeFindings(doc, &parsed, err)
}

// typeFindings is Validate over a document already parsed, so Read, which
// returns the parsed Doc as well, parses once. doc is in LF, parsed is what
// Parse made of it, and err is what Parse returned.
func typeFindings(doc []byte, parsed *Doc, err error) []finding.Finding {
	if err != nil {
		return []finding.Finding{parseFinding(err)}
	}

	lines := strings.Split(strings.TrimSuffix(string(doc), "\n"), "\n")

	var out []finding.Finding

	out = append(out, unreadablePhases(doc, parsed)...)

	for i := range parsed.Phases {
		out = append(out, phaseFindings(&parsed.Phases[i], lines)...)
	}

	out = append(out, openQuestionsPastCompleted(parsed)...)

	return out
}

// openQuestionsPastCompleted reports a question left open in a plan whose
// status says the work is done.
//
// An error, as it is for a design past approval: a reader draws the section
// as so many open questions under a status that says nothing is open, so
// either the status or the question is wrong. A question answered somewhere
// else in the document is still open here, because the resolution blockquote
// is the only place a consumer reads the answer from.
func openQuestionsPastCompleted(parsed *Doc) []finding.Finding {
	if !strings.EqualFold(strings.TrimSpace(string(parsed.Status)), statusCompleted) {
		return nil
	}

	var out []finding.Finding

	for _, question := range parsed.OpenQuestions {
		if question.Resolved != nil {
			continue
		}

		out = append(out, finding.Finding{
			Code:     CodeStatusOpenQuestion,
			Severity: finding.SeverityOf(CodeStatusOpenQuestion),
			Line:     question.Line,
			Kind:     kindOpenQuestions,
			Detail: fmt.Sprintf(
				"status is %s while open question %d is unresolved",
				parsed.Status, question.Number),
		})
	}

	return out
}

// parseFinding turns a Parse error into the one finding a rejected document
// gets.
func parseFinding(err error) finding.Finding {
	var dup *DuplicatePhaseError
	if errors.As(err, &dup) {
		line := 0
		if len(dup.Lines) > 1 {
			// The second phase to claim the token, which is the one to rename:
			// the first is where the token legitimately belongs.
			line = dup.Lines[1]
		}

		return finding.Finding{
			Code:     CodePhaseDuplicateToken,
			Severity: finding.SeverityOf(CodePhaseDuplicateToken),
			Line:     line,
			Kind:     kindPhase,
			Detail: fmt.Sprintf("phase token %q is claimed twice, so its task IDs are ambiguous",
				dup.Token),
		}
	}

	return finding.Finding{
		Code:     CodeParse,
		Severity: finding.SeverityOf(CodeParse),
		Detail:   strings.TrimPrefix(err.Error(), "impl: "),
	}
}

// unreadablePhases reports a phase region whose heading Parse could not read.
//
// Parse skips such a region rather than inventing a token for it, so the
// finding cannot come from the Doc — it is the difference between the phase
// regions the document has and the phases Parse returned. Resolving the
// regions a second time is the same call Parse makes, so the two agree about
// what a phase region is.
func unreadablePhases(doc []byte, parsed *Doc) []finding.Finding {
	regions, _ := kinds.ResolveRegions(doc, headings)

	var out []finding.Finding

	for i := range regions {
		r := regions[i]
		if r.Kind != kindPhase || r.Depth != 0 || !r.Closed {
			continue
		}

		if becameAPhase(doc, regions[i], parsed) {
			continue
		}

		out = append(out, finding.Finding{
			Code:     CodePhaseNoHeading,
			Severity: finding.SeverityOf(CodePhaseNoHeading),
			Line:     r.Start,
			Kind:     kindPhase,
			Detail: "phase region has no heading matching " +
				`"Phase <token>:", so its tasks have no address`,
		})
	}

	return out
}

// becameAPhase reports whether a phase region turned into one of the Doc's
// phases, matched by the line its heading sits on.
func becameAPhase(doc []byte, r docparse.Region, parsed *Doc) bool {
	heading, ok := phaseHeadingIn(doc, r)
	if !ok {
		return false
	}

	at := r.Start + heading.Line

	for _, phase := range parsed.Phases {
		if phase.Line == at {
			return true
		}
	}

	return false
}

// phaseFindings reports the rules that read one parsed phase.
func phaseFindings(phase *Phase, lines []string) []finding.Finding {
	var out []finding.Finding

	if phase.Title == "" {
		// A warning, not an error: the template's own placeholder is a
		// comment, so a freshly created document has three of these and is
		// not broken. It is still worth saying, because a phase with no title
		// reads as "Phase 2" in every list a consumer renders.
		out = append(out, finding.Finding{
			Code:     CodePhaseNoTitle,
			Severity: finding.SeverityOf(CodePhaseNoTitle),
			Line:     phase.Line,
			Kind:     kindPhase,
			Detail:   fmt.Sprintf("phase %s has no title", phase.Token),
		})
	}

	if len(phase.Tasks) == 0 {
		// An error: a phase is its tasks. One with none gives a consumer
		// nothing to count and a tool running the plan nothing to do, and the
		// template's own phases each ship with one (INV-0042).
		out = append(out, finding.Finding{
			Code:     CodePhaseNoTasks,
			Severity: finding.SeverityOf(CodePhaseNoTasks),
			Line:     phase.Line,
			Kind:     kindPhase,
			Detail:   fmt.Sprintf("phase %s has no tasks", phase.Token),
		})
	}

	for i := range phase.Tasks {
		out = append(out, taskFindings(&phase.Tasks[i], lines)...)
	}

	return out
}

// taskFindings reports the rules that read one task.
func taskFindings(task *Task, lines []string) []finding.Finding {
	var out []finding.Finding

	if task.Text == "" {
		out = append(out, finding.Finding{
			Code:     CodeTaskEmpty,
			Severity: finding.SeverityOf(CodeTaskEmpty),
			Line:     task.Line,
			Kind:     kindTasks,
			Detail:   fmt.Sprintf("task %s has no text", task.ID),
		})
	}

	// A verify line naming no command is worse than none: it reads as covered
	// while leaving nobody able to run it.
	if task.Verify == "" && hasVerifyLine(task, lines) {
		out = append(out, finding.Finding{
			Code:     CodeTaskVerifyNoCommand,
			Severity: finding.SeverityOf(CodeTaskVerifyNoCommand),
			Line:     task.Line,
			Kind:     kindTasks,
			Detail: fmt.Sprintf("task %s has a verify line with no command in backticks",
				task.ID),
		})
	}

	if task.Skipped != nil && task.Skipped.Note == "" {
		// Skipping work is a decision, and a decision with no reason cannot be
		// reviewed later. This is the one place the package asks for prose.
		out = append(out, finding.Finding{
			Code:     CodeTaskSkippedNoNote,
			Severity: finding.SeverityOf(CodeTaskSkippedNoNote),
			Line:     task.Skipped.Line,
			Kind:     kindTasks,
			Detail:   fmt.Sprintf("task %s is skipped with no reason given", task.ID),
		})
	}

	return out
}

// hasVerifyLine reports whether any of a task's continuation lines is a
// verify line.
//
// Read off the document rather than carried on Task, because "a verify line
// with nothing runnable on it" is a finding about how the document is written
// and not a fact the typed model needs. Task stays what a consumer reads: a
// Verify that is empty means there is no command, which is all a consumer
// acts on.
func hasVerifyLine(task *Task, lines []string) bool {
	for n := task.Line + 1; n <= task.EndLine && n <= len(lines); n++ {
		if verifyLine.MatchString(strings.TrimSpace(lines[n-1])) {
			return true
		}
	}

	return false
}
