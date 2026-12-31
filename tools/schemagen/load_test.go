package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Parallel()

	schema, err := Load(filepath.Join("testdata", "valid"))
	if err != nil {
		t.Fatal(err)
	}

	if schema.Core.Package != "pkg/finding" || len(schema.Core.Rules) != 2 {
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
		"core.hcl:5", // severity
		"core.hcl:6", // since
		"core.hcl:7", // summary
		"note.hcl:4", // duplicate, and outside its type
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
