package consumer

// Read and pkg/doccheck (IMPL-0038 Phase 4), from outside the module: one
// call for a document's model and every finding, and one call for the
// findings alone when the consumer holds a type's name and not its
// package.

import (
	"reflect"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/adr"
	"github.com/donaldgifford/docz/v3/pkg/design"
	"github.com/donaldgifford/docz/v3/pkg/doccheck"
	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/impl"
	"github.com/donaldgifford/docz/v3/pkg/investigation"
	"github.com/donaldgifford/docz/v3/pkg/rfc"
	"github.com/donaldgifford/docz/v3/pkg/runbook"
)

// TestExternalConsumerReadsEveryType calls each package's Read with the
// zero options and holds its Doc to Parse's and its findings to what
// pkg/doccheck returns for the type's name.
func TestExternalConsumerReadsEveryType(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		read    func([]byte) (doc any, found []finding.Finding)
		parse   func([]byte) (any, error)
	}{
		{"rfc", rfcFixture, func(b []byte) (any, []finding.Finding) {
			return rfc.Read(b, rfc.ReadOptions{})
		}, func(b []byte) (any, error) { return rfc.Parse(b) }},
		{"adr", adrFixture, func(b []byte) (any, []finding.Finding) {
			return adr.Read(b, adr.ReadOptions{})
		}, func(b []byte) (any, error) { return adr.Parse(b) }},
		{"design", designFixture, func(b []byte) (any, []finding.Finding) {
			return design.Read(b, design.ReadOptions{})
		}, func(b []byte) (any, error) { return design.Parse(b) }},
		{"impl", implFixture, func(b []byte) (any, []finding.Finding) {
			return impl.Read(b, impl.ReadOptions{})
		}, func(b []byte) (any, error) { return impl.Parse(b) }},
		{"investigation", investigationFixture, func(b []byte) (any, []finding.Finding) {
			return investigation.Read(b, investigation.ReadOptions{})
		}, func(b []byte) (any, error) { return investigation.Parse(b) }},
		{"runbook", runbookFixture, func(b []byte) (any, []finding.Finding) {
			return runbook.Read(b, runbook.ReadOptions{})
		}, func(b []byte) (any, error) { return runbook.Parse(b) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := []byte(tt.fixture)

			doc, found := tt.read(content)

			want, err := tt.parse(content)
			if err != nil {
				t.Fatalf("Parse() = %v, want nil", err)
			}

			if !reflect.DeepEqual(doc, want) {
				t.Error("Read()'s Doc is not Parse's")
			}

			byName := doccheck.Check(tt.name, content, doccheck.Options{})
			if !reflect.DeepEqual(found, byName) {
				t.Errorf("Read() findings = %v, want doccheck.Check's %v", found, byName)
			}
		})
	}
}

// TestExternalConsumerReadIsLenient: a document Parse rejects is a zero
// Doc and findings, never an error to handle.
func TestExternalConsumerReadIsLenient(t *testing.T) {
	doc, found := impl.Read([]byte("# No frontmatter\n"), impl.ReadOptions{})

	if len(doc.Phases) != 0 || doc.Title != "" {
		t.Errorf("Read() Doc = %+v, want the zero Doc", doc)
	}

	var parse, missing bool

	for _, f := range found {
		parse = parse || f.Code == impl.CodeParse
		missing = missing || f.Code == finding.CodeFrontmatterMissing
	}

	if !parse || !missing {
		t.Errorf("Read() findings = %v, want impl.parse and frontmatter.missing among them", found)
	}
}

// TestExternalConsumerChecksByName is the server's call: a type's name
// from a repository's config, the bytes, and that type's configuration.
func TestExternalConsumerChecksByName(t *testing.T) {
	cfg := config.DefaultConfig()

	opts := doccheck.Options{ReadOptions: doccheck.ReadOptions{
		Type:        cfg.Types["rfc"],
		MinHeadings: cfg.TOC.MinHeadings,
	}}

	if names := doccheck.Types(); len(names) != 6 {
		t.Errorf("Types() = %v, want the six built-ins", names)
	}

	// A status the type's configuration does not list is a frontmatter
	// finding, which the zero options cannot report.
	bad := []byte("---\nid: RFC-0001\ntitle: T\nstatus: Imaginary\n---\n\n# RFC-0001: T\n")

	var status bool

	for _, f := range doccheck.Check("rfc", bad, opts) {
		status = status || f.Code == finding.CodeFrontmatterStatus
	}

	if !status {
		t.Error("an unlisted status reported no frontmatter.status")
	}

	// The type tier alone, for a caller that ran the general tier itself.
	typed := doccheck.Check("rfc", []byte(rfcFixture), doccheck.Options{TypeTierOnly: true})
	if want := rfc.Validate([]byte(rfcFixture)); !reflect.DeepEqual(typed, want) {
		t.Errorf("Check(TypeTierOnly) = %v, want rfc.Validate's %v", typed, want)
	}

	// A custom type has no rules of its own and is still checked.
	if doccheck.Known("frameworks") {
		t.Error(`Known("frameworks") = true`)
	}

	if found := doccheck.Check("frameworks", bad, doccheck.Options{TypeTierOnly: true}); found != nil {
		t.Errorf("a custom type's type tier = %v, want nil", found)
	}
}
