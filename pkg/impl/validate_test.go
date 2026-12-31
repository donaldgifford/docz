package impl_test

import (
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/impl"
)

// codes returns the findings' codes in order, which is what a table case
// asserts: the wording of a Detail is not a contract, the code is.
func codes(findings []finding.Finding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Code)
	}

	return out
}

// TestValidate_CleanDocument is the guard that keeps the rules from turning
// into noise. The grammar fixture is a correct IMPL document, so the only
// finding it may produce is the one its own verify line earns.
func TestValidate_CleanDocument(t *testing.T) {
	t.Parallel()

	got := impl.Validate(grammar(t))

	want := []string{impl.CodeTaskVerifyNoCommand}
	if !equal(codes(got), want) {
		t.Errorf("Validate() = %v, want %v", codes(got), want)
	}
}

// TestValidate_Rules is one case per code: a document that trips it and the
// codes it produces.
func TestValidate_Rules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		edit func(string) string
		want []string
	}{
		{
			name: "a phase with no title",
			edit: replace("### Phase 2B: Cleanup", "### Phase 2B:"),
			want: []string{impl.CodePhaseNoTitle, impl.CodeTaskVerifyNoCommand},
		},
		{
			name: "a phase with no tasks",
			edit: replace("- [x] ~~Delete the compatibility shim~~ — skipped: the shim shipped\n"+
				"- [ ] Update the docs\n      **verify:** run the linter by hand\n", ""),
			want: []string{impl.CodePhaseNoTasks},
		},
		{
			name: "a task with no text",
			edit: replace("- [x] Write the parser", "- [ ]"),
			want: []string{impl.CodeTaskEmpty, impl.CodeTaskVerifyNoCommand},
		},
		{
			name: "a skipped task with no reason",
			edit: replace("— skipped: the shim shipped", "— skipped:"),
			want: []string{impl.CodeTaskSkippedNoNote, impl.CodeTaskVerifyNoCommand},
		},
		{
			name: "a phase region whose heading is not a phase heading",
			edit: replace("### Phase 2B: Cleanup", "### Cleanup"),
			want: []string{impl.CodePhaseNoHeading},
		},
		{
			// The fixture's own verify-line finding, plus one per question a
			// finished plan leaves open. The resolved one is not reported.
			name: "completed with a question still open",
			edit: chain(
				replace("status: In Progress", "status: Completed"),
				replace("<!--docz:references:start-->", questions+"<!--docz:references:start-->"),
			),
			want: []string{impl.CodeTaskVerifyNoCommand, impl.CodeStatusOpenQuestion},
		},
		{
			name: "in progress with a question still open",
			edit: replace("<!--docz:references:start-->", questions+"<!--docz:references:start-->"),
			want: []string{impl.CodeTaskVerifyNoCommand},
		},
		{
			// The verify line that is already in the fixture, plus a second.
			name: "a verify line with no command",
			edit: replace("verify: `go test ./pkg/impl/...`", "verify: run the tests"),
			want: []string{impl.CodeTaskVerifyNoCommand, impl.CodeTaskVerifyNoCommand},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := impl.Validate([]byte(tt.edit(string(grammar(t)))))

			if !equal(codes(got), tt.want) {
				t.Errorf("Validate() = %v, want %v\nfindings: %+v", codes(got), tt.want, got)
			}
		})
	}
}

// TestValidate_FindingLines pins that a finding points at the line a person
// has to edit. A code with the wrong line is worse than no code: it sends the
// reader somewhere correct.
func TestValidate_FindingLines(t *testing.T) {
	t.Parallel()

	doc := grammar(t)

	got := impl.Validate(doc)
	if len(got) != 1 {
		t.Fatalf("Validate() = %+v, want one finding", got)
	}

	// The verify-no-command finding points at the checkbox, not the verify
	// line: the task is the unit a reader fixes.
	if want := lineOf(t, doc, "- [ ] Update the docs"); got[0].Line != want {
		t.Errorf("Line = %d, want the task at %d", got[0].Line, want)
	}

	noTitle := impl.Validate([]byte(strings.ReplaceAll(string(doc),
		"### Phase 1: Foundations", "### Phase 1:")))

	if len(noTitle) == 0 || noTitle[0].Code != impl.CodePhaseNoTitle {
		t.Fatalf("Validate() = %+v, want the no-title finding first", noTitle)
	}

	if want := lineOf(t, doc, "### Phase 1: Foundations"); noTitle[0].Line != want {
		t.Errorf("Line = %d, want the phase heading at %d", noTitle[0].Line, want)
	}
}

// TestValidate_ParseErrorIsOneFinding pins the contract for a document Parse
// rejects: one finding, never a guess at the rest.
func TestValidate_ParseErrorIsOneFinding(t *testing.T) {
	t.Parallel()

	doc := grammar(t)

	tests := []struct {
		name string
		doc  []byte
		code string
	}{
		{
			name: "no frontmatter",
			doc:  []byte("### Phase 1: One\n\n#### Tasks\n\n- [ ] a\n"),
			code: impl.CodeParse,
		},
		{
			name: "a lone CR",
			doc:  []byte(string(doc) + "a lone\rcarriage return\n"),
			code: impl.CodeParse,
		},
		{
			name: "no phases",
			doc:  dropPhases(doc),
			code: impl.CodeParse,
		},
		{
			name: "duplicate phase token",
			doc: []byte(strings.ReplaceAll(string(doc),
				"### Phase 2B: Cleanup", "### Phase 1: Cleanup")),
			code: impl.CodePhaseDuplicateToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := impl.Validate(tt.doc)

			if len(got) != 1 {
				t.Fatalf("Validate() returned %d findings, want exactly 1: %+v", len(got), got)
			}

			if got[0].Code != tt.code {
				t.Errorf("Code = %q, want %q", got[0].Code, tt.code)
			}

			if got[0].Severity != finding.Error {
				t.Errorf("Severity = %v, want Error", got[0].Severity)
			}

			if got[0].Detail == "" {
				t.Error("Detail is empty: a rejected document must say why")
			}
		})
	}
}

// TestValidate_DuplicateTokenPointsAtTheSecondPhase pins which of the two
// colliding phases the finding names. The first is where the token belongs;
// the second is the one to rename.
func TestValidate_DuplicateTokenPointsAtTheSecondPhase(t *testing.T) {
	t.Parallel()

	doc := grammar(t)
	edited := strings.ReplaceAll(string(doc), "### Phase 2B: Cleanup", "### Phase 1: Cleanup")

	got := impl.Validate([]byte(edited))

	want := lineOf(t, []byte(edited), "### Phase 1: Cleanup")
	if got[0].Line != want {
		t.Errorf("Line = %d, want the second phase at %d", got[0].Line, want)
	}
}

// TestValidate_Template pins what the freshly created document reports: three
// phases whose titles are still the template's placeholder comments, and
// nothing else.
//
// Not zero findings, unlike the generic tier's template guard: DESIGN-0014 §3
// names the placeholder as exactly the case impl.phase.no-title exists for. So
// the assertion is that the template trips that rule three times and no other
// rule at all — anything more would be a rule firing on correct markdown.
func TestValidate_Template(t *testing.T) {
	t.Parallel()

	got := impl.Validate(renderedTemplate(t))

	for _, f := range got {
		if f.Code != impl.CodePhaseNoTitle {
			t.Errorf("template reports %s at line %d: %s", f.Code, f.Line, f.Detail)
		}
	}

	if len(got) != 3 {
		t.Errorf("template reports %d findings, want 3 no-title warnings: %+v", len(got), got)
	}
}

// replace makes a one-substitution edit, failing loudly at use time if the
// fixture no longer contains the text.
func replace(old, with string) func(string) string {
	return func(doc string) string {
		if !strings.Contains(doc, old) {
			panic("fixture has no " + old)
		}

		return strings.Replace(doc, old, with, 1)
	}
}

// questions is an open-questions region with one question settled and one
// not, which the grammar fixture does not carry.
const questions = "<!--docz:open-questions:start-->\n## Open Questions\n\n" +
	"### 1. Settled?\n\n- a. Yes.\n\n> **Resolved 2026-09-21: (a).**\n\n" +
	"### 2. Still open?\n\n- a. Yes.\n- b. No.\n" +
	"<!--docz:open-questions:end-->\n\n"

// chain applies edits in order.
func chain(edits ...func(string) string) func(string) string {
	return func(doc string) string {
		for _, edit := range edits {
			doc = edit(doc)
		}

		return doc
	}
}
