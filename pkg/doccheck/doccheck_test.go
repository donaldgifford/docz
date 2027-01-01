package doccheck_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	apischema "github.com/donaldgifford/docz/v3/api/schema"
	"github.com/donaldgifford/docz/v3/pkg/adr"
	"github.com/donaldgifford/docz/v3/pkg/design"
	"github.com/donaldgifford/docz/v3/pkg/doccheck"
	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/impl"
	"github.com/donaldgifford/docz/v3/pkg/investigation"
	"github.com/donaldgifford/docz/v3/pkg/rfc"
	"github.com/donaldgifford/docz/v3/pkg/runbook"
)

// tiers is each type's two calls, written out by hand: the switch under
// test is generated, and this is what it is held to.
var tiers = map[string]struct {
	read     func([]byte, doccheck.ReadOptions) []finding.Finding
	validate func([]byte) []finding.Finding
}{
	"adr": {func(b []byte, o doccheck.ReadOptions) []finding.Finding {
		_, f := adr.Read(b, o)
		return f
	}, adr.Validate},
	"design": {func(b []byte, o doccheck.ReadOptions) []finding.Finding {
		_, f := design.Read(b, o)
		return f
	}, design.Validate},
	"impl": {func(b []byte, o doccheck.ReadOptions) []finding.Finding {
		_, f := impl.Read(b, o)
		return f
	}, impl.Validate},
	"investigation": {func(b []byte, o doccheck.ReadOptions) []finding.Finding {
		_, f := investigation.Read(b, o)
		return f
	}, investigation.Validate},
	"rfc": {func(b []byte, o doccheck.ReadOptions) []finding.Finding {
		_, f := rfc.Read(b, o)
		return f
	}, rfc.Validate},
	"runbook": {func(b []byte, o doccheck.ReadOptions) []finding.Finding {
		_, f := runbook.Read(b, o)
		return f
	}, runbook.Validate},
}

// TestTypes_AreTheSchemaFiles holds the generated switch to the schema
// set: a type with a schema file is a type Check knows, and no other.
func TestTypes_AreTheSchemaFiles(t *testing.T) {
	t.Parallel()

	if got, want := doccheck.Types(), apischema.Names(); !slices.Equal(got, want) {
		t.Errorf("Types() = %v, want the schema files' %v", got, want)
	}

	for _, name := range doccheck.Types() {
		if _, ok := tiers[name]; !ok {
			t.Errorf("type %q has no entry in this test's table", name)
		}

		if !doccheck.Known(name) {
			t.Errorf("Known(%q) = false", name)
		}
	}

	if doccheck.Known("spike") {
		t.Error(`Known("spike") = true`)
	}
}

// TestCheck_IsTheTypesRead runs every corpus document of every type
// through Check and holds it to that type's own Read, and under
// TypeTierOnly to its Validate.
func TestCheck_IsTheTypesRead(t *testing.T) {
	t.Parallel()

	for name, tier := range tiers {
		paths, err := filepath.Glob(filepath.Join("..", name, "testdata", "*.md"))
		if err != nil {
			t.Fatal(err)
		}

		if len(paths) < 2 {
			t.Fatalf("%s: no corpus under pkg/%s/testdata", name, name)
		}

		for _, path := range paths {
			if strings.EqualFold(filepath.Base(path), "README.md") {
				continue
			}

			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			opts := doccheck.ReadOptions{Filename: filepath.Base(path), MinHeadings: 3}

			got := doccheck.Check(name, content, doccheck.Options{ReadOptions: opts})
			if want := tier.read(content, opts); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: Check() =\n%v\nwant Read's\n%v", path, got, want)
			}

			typed := doccheck.Check(name, content, doccheck.Options{TypeTierOnly: true})
			if want := tier.validate(content); !reflect.DeepEqual(typed, want) {
				t.Errorf("%s: Check(TypeTierOnly) =\n%v\nwant Validate's\n%v", path, typed, want)
			}
		}
	}
}

// TestCheck_ACustomType: a name that is no built-in's has no rules of its
// own, so it is the general and frontmatter findings and nothing else.
func TestCheck_ACustomType(t *testing.T) {
	t.Parallel()

	content := []byte("---\nid: FW-0001\ntitle: A framework\nstatus: Draft\n---\n\n# FW-0001\n\n" +
		"<!--docz:summary:start-->\n## Summary\n\nText.\n")

	got := doccheck.Check("frameworks", content, doccheck.Options{})
	want := validate.Document(content, validate.Options{})

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Check() = %v, want validate.Document's %v", got, want)
	}

	if len(got) == 0 {
		t.Error("an unclosed region reported nothing")
	}

	if typed := doccheck.Check("frameworks", content, doccheck.Options{TypeTierOnly: true}); typed != nil {
		t.Errorf("Check(TypeTierOnly) = %v, want nil", typed)
	}
}

// TestCheck_CRLF holds a CRLF document to its LF twin's findings.
func TestCheck_CRLF(t *testing.T) {
	t.Parallel()

	lf, err := os.ReadFile(filepath.Join("..", "rfc", "testdata", "grammar.md"))
	if err != nil {
		t.Skip("no grammar fixture")
	}

	crlf := []byte(strings.ReplaceAll(string(lf), "\n", "\r\n"))

	for _, name := range []string{"rfc", "frameworks"} {
		got := doccheck.Check(name, crlf, doccheck.Options{})
		if want := doccheck.Check(name, lf, doccheck.Options{}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: CRLF findings differ from LF's", name)
		}
	}
}
