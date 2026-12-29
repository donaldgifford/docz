package consumer

// DESIGN-0032's layout model exercised from outside the module:
// pkg/layout computes a document's sections and headings from bytes
// alone, and the result marshals to the JSON docz-api and `docz inspect`
// hand out. A consumer drawing its own view of a document starts here.

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/impl"
	"github.com/donaldgifford/docz/v2/pkg/layout"
)

func TestExternalConsumerBuildsALayout(t *testing.T) {
	src := []byte("---\nid: IMPL-0001\ntitle: \"A plan\"\nstatus: Draft\n---\n\n" +
		"# IMPL-0001: A plan\n\n## Objective\n\nShip it.\n\n" +
		"## Implementation Phases\n\n### Phase 1: First\n\n#### Tasks\n\n- [x] One\n- [ ] Two\n")

	l, err := layout.Build(src, layout.Options{Spec: impl.Headings(), Type: "impl", Site: "consumer"})
	if err != nil {
		t.Fatalf("Build = %v, want nil", err)
	}

	if l.SchemaVersion != layout.SchemaVersion || !l.Inferred {
		t.Errorf("Build: schema_version %d, inferred %v", l.SchemaVersion, l.Inferred)
	}

	if l.Header.ID != "IMPL-0001" || l.Header.Eyebrow != "consumer · Implementation plan" {
		t.Errorf("Header = %+v", l.Header)
	}

	if l.Header.Summary == nil || l.Header.Summary.Start != 11 {
		t.Errorf("Header.Summary = %+v, want the paragraph on line 11", l.Header.Summary)
	}

	var got []string
	for _, s := range l.Sections {
		got = append(got, s.ID+"="+s.Component)
	}

	if want := "objective=text implementation-phases=phases"; strings.Join(got, " ") != want {
		t.Errorf("sections = %v, want %s", got, want)
	}

	raw, err := json.Marshal(l)
	if err != nil {
		t.Fatalf("Marshal = %v", err)
	}

	for _, want := range []string{`"schema_version":1`, `"component":"phases"`, `"id":"phase-1-first"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the JSON lacks %s", want)
		}
	}

	if _, err := layout.Build([]byte("# no frontmatter\n"), layout.Options{}); !errors.Is(err, layout.ErrNoFrontmatter) {
		t.Errorf("Build with no frontmatter = %v, want ErrNoFrontmatter", err)
	}
}
