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
