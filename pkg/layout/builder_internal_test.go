package layout

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const fm = "---\nid: X-0001\ntitle: A document\nstatus: Draft\nauthor: Test\ncreated: 2026-03-04\n---\n\n# X-0001: A document\n\n"

func region(kind, body string) string {
	return "<!--docz:" + kind + ":start-->\n" + body + "\n<!--docz:" + kind + ":end-->\n\n"
}

// TestTypePackagesAreReadLazilyAndOnce holds the type packages to being
// parsed by region kind, the first time a kind they read is laid out, and
// never again: whatever the type's name, and however many regions ask.
func TestTypePackagesAreReadLazilyAndOnce(t *testing.T) {
	t.Parallel()

	phase := func(n string) string {
		return region("phase", "### Phase "+n+": Work\n\n"+region("tasks", "#### Tasks\n\n- [ ] Do it."))
	}
	procedure := func(token string) string {
		return region("procedure", "### Procedure "+token+": Deploy\n\n"+region("steps", "#### Steps\n\n1. Run it."))
	}

	tests := []struct {
		name     string
		typ      string
		body     string
		parsed   []string
		problems int
	}{
		{"no typed region", "impl", region("objective", "## Objective\n\nText."), nil, 0},
		{"an impl type with no phase region", "impl", region("risks", "## Risks\n\nNone."), nil, 0},
		{"phases in a custom type", "frameworks", phase("1") + phase("2") + phase("3"), []string{"impl"}, 0},
		{
			"consequences in a custom type",
			"frameworks",
			region("consequences", "## Consequences\n\n"+region("positive", "### Positive\n\n- Good.")),
			[]string{"adr"},
			0,
		},
		{"a conclusion", "rfc", region("conclusion", "## Conclusion\n\n**Answer:** Yes, it does."), []string{"investigation"}, 0},
		{"phases and procedures", "rfc", phase("1") + procedure("1"), []string{"impl", "runbook"}, 0},
		{
			"two procedures claiming one token are one problem",
			"runbook",
			procedure("1") + procedure("1") + region("scenario", "### Scenario: It broke\n\n**Symptom:** It broke."),
			[]string{"runbook"},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l, b, err := build([]byte(fm+tt.body), Options{Type: tt.typ})
			if err != nil {
				t.Fatal(err)
			}

			if got := slices.Sorted(maps.Keys(b.parsed)); !slices.Equal(got, tt.parsed) {
				t.Errorf("parsed %v, want %v", got, tt.parsed)
			}

			if len(l.Problems) != tt.problems {
				t.Fatalf("problems %+v, want %d", l.Problems, tt.problems)
			}

			for _, p := range l.Problems {
				if p.Line == 0 || p.Err == nil || !strings.Contains(p.Message, " layout: ") {
					t.Errorf("problem %+v names no line, error, or package", p)
				}
			}
		})
	}
}

// TestSectionWithoutFactsIsText holds a section whose component found
// nothing to lay out, or whose type package failed, to the text component
// with no facts, and a failed read to a problem at the section's line.
func TestSectionWithoutFactsIsText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		problems []string
	}{
		{"a phase region with no phase heading", region("phase", "Prose with no heading.\n"), []string{"impl layout: "}},
		{"an open-questions region with no question", region("open-questions", "## Open Questions\n\nNone."), nil},
		{"a decision with nothing under its heading", region("decision", "## Decision\n"), nil},
		{"a scope with no child region", region("scope", "## Scope\n\nAll of it."), nil},
		{"criteria with no list", region("criteria", "## Success Criteria\n\nIt works."), nil},
		{"a checklist with no list", region("prerequisites", "## Prerequisites\n\nNone."), nil},
		{"findings with no finding", region("findings", "## Findings\n\nNothing yet."), nil},
		{"a conclusion with no answer", region("conclusion", "## Conclusion\n\nStill looking."), nil},
		{"alternatives with none", region("alternatives", "## Alternatives\n\nNone weighed."), nil},
		{
			"procedures claiming one token",
			region("procedure", "### Procedure 1: A\n\n"+region("steps", "1. Run it.")) +
				region("procedure", "### Procedure 1: B\n\n"+region("steps", "1. Run it.")),
			[]string{"runbook layout: "},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l, err := Build([]byte(fm+tt.body), Options{})
			if err != nil {
				t.Fatal(err)
			}

			if len(l.Sections) != 1 {
				t.Fatalf("sections %+v, want one", l.Sections)
			}

			sec := l.Sections[0]
			if sec.Component != Text || sec.Facts != nil {
				t.Errorf("component %q with facts %+v, want text and none", sec.Component, sec.Facts)
			}

			if len(l.Problems) != len(tt.problems) {
				t.Fatalf("problems %+v, want %d", l.Problems, len(tt.problems))
			}

			for i, p := range l.Problems {
				if !strings.HasPrefix(p.Message, tt.problems[i]) || p.Line != sec.Lines.Start {
					t.Errorf("problem %+v, want %q at line %d", p, tt.problems[i], sec.Lines.Start)
				}
			}
		})
	}
}

// TestSectionCount holds a section's count to its facts: an IMPL's tasks
// as impl.Doc.Progress counts them, and the questions resolved of all.
func TestSectionCount(t *testing.T) {
	t.Parallel()

	tasks := "#### Tasks\n\n- [x] One.\n- [ ] Two.\n- [ ] Three. **Deferred** — later.\n- [ ] ~~Four~~ — skipped: no need.\n"
	body := region("phase", "### Phase 1: A\n\n"+region("tasks", tasks)) +
		region("phase", "### Phase 2: B\n\n"+region("tasks", "#### Tasks\n\n- [x] Five.\n")) +
		region("open-questions", "## Open Questions\n\n### 1. First?\n\n- a. Yes.\n- b. No.\n\n"+
			"> **Resolved 2026-03-04: (a).**\n\n### 2. Second?\n\n- a. Yes.\n") +
		region("risks", "## Risks\n\nNone.")

	l, b, err := build([]byte(fm+body), Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(l.Sections) != 3 {
		t.Fatalf("sections %+v, want three", l.Sections)
	}

	done, total := b.impl.Progress()
	if got := l.Sections[0].Count; got == nil || got.Done != done || got.Total != total || total != 4 || done != 2 {
		t.Errorf("phases count %+v, want %d of %d", got, done, total)
	}

	if got := l.Sections[1].Count; got == nil || got.Done != 1 || got.Total != 2 {
		t.Errorf("questions count %+v, want 1 of 2", got)
	}

	if got := l.Sections[2].Count; got != nil {
		t.Errorf("risks count %+v, want none", got)
	}
}
