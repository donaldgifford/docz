package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Parallel()

	schema, err := Load(filepath.Join("testdata", "valid"))
	if err != nil {
		t.Fatal(err)
	}

	if schema.Core.Package != "pkg/finding" || len(schema.Core.Rules) != 4 {
		t.Errorf("core = %+v", schema.Core)
	}

	if len(schema.Types) != 1 {
		t.Fatalf("got %d types, want 1", len(schema.Types))
	}

	note := schema.Types[0]
	if note.Name != "note" || note.Prefix() != "nt" || len(note.Statuses) != 2 || !note.Statuses[1].Finished {
		t.Errorf("type = %+v", note)
	}

	steps := note.Regions[0]
	if steps.Kind != "steps" || steps.Reader != "ordered" || !steps.Repeat || steps.Heading.Prefix != "Step" {
		t.Errorf("region = %+v", steps)
	}

	checks := steps.Regions[0]
	if checks.Kind != "checks" || !checks.Required || checks.Heading.Level != 3 || checks.Heading.Text != "Checks" {
		t.Errorf("nested region = %+v", checks)
	}

	if rule := note.Rules[0]; rule.Code != "nt.steps.none" || rule.Since != 2 || rule.Severity != severityError {
		t.Errorf("rule = %+v", rule)
	}
}

// Every problem in a schema is reported in one run, each with the file and
// line it is on.
func TestLoad_ReportsEveryProblemWithItsPosition(t *testing.T) {
	t.Parallel()

	_, err := Load(filepath.Join("testdata", "broken"))
	if err == nil {
		t.Fatal("a broken schema loaded")
	}

	for _, want := range []string{
		"core.hcl:5",  // severity
		"core.hcl:6",  // since
		"core.hcl:7",  // summary
		"note.hcl:29", // duplicate, and outside its type
		"note.hcl:9",  // a reader outside the closed set
		"note.hcl:13", // a table with no columns
		"note.hcl:25", // fields on a text region
		"Schema version not reached",
		"Unknown key type",
		"Unknown required value",
		"Key holds no keys",
		"Key cannot hold keys",
		"Duplicate key",
		"Reference to undeclared reader",
		"Reader option missing",
		"Option of another reader",
		"Unknown severity",
		"Schema version below 1",
		"Empty summary",
		"Duplicate rule code",
		"Rule code outside its type",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q:\n%s", want, err)
		}
	}
}

func TestLoad_NeedsACoreBlock(t *testing.T) {
	t.Parallel()

	_, err := Load(filepath.Join("testdata", "nocore"))
	if err == nil || !strings.Contains(err.Error(), "no core block") {
		t.Errorf("err = %v", err)
	}
}

func TestReaders_ClosedSet(t *testing.T) {
	t.Parallel()

	readers, err := Readers()
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(readers))
	for i := range readers {
		names = append(names, readers[i].Name)

		for _, option := range readers[i].Options {
			if !slices.Contains(regionOptions, option) {
				t.Errorf("reader %s takes %q, which no region attribute holds", readers[i].Name, option)
			}
		}
	}

	want := []string{
		"checklist", "decisions", "field", "items", "ordered",
		"questions", "references", "table", readerText,
	}
	if !slices.Equal(names, want) {
		t.Errorf("readers = %v, want %v", names, want)
	}
}

func TestLoad_UnreadRulesCoverTheReaders(t *testing.T) {
	t.Parallel()

	schema, err := Load(filepath.Join("testdata", "valid"))
	if err != nil {
		t.Fatal(err)
	}

	if got := schema.unreadRule("ordered"); got != "steps.unread" {
		t.Errorf("ordered's unread rule = %q", got)
	}

	// Without its rule, a reader a region names is uncovered.
	without := schema
	without.Core = &Core{Rules: schema.Core.Rules[:3]}

	if err := checkUnreadRules(&without); err == nil || !strings.Contains(err.Error(), `"checklist" has no unread rule`) {
		t.Errorf("a missing unread rule: %v", err)
	}

	// Two rules for one reader, and a rule for a reader that need not read.
	extra := schema
	extra.Core = &Core{Rules: append(slices.Clone(schema.Core.Rules),
		Rule{Code: "steps.again", Unread: "ordered"}, Rule{Code: "prose.unread", Unread: readerText})}

	err = checkUnreadRules(&extra)
	if err == nil || !strings.Contains(err.Error(), "has 2 unread rules") ||
		!strings.Contains(err.Error(), `"text" need not read`) {
		t.Errorf("extra unread rules: %v", err)
	}
}
