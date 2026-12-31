package investigation

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/docz/doctemplate"
	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// TestRead_IsTheTwoTiersTogether holds Read, for every corpus document,
// marked and not, to the generic tier's findings and Validate's together,
// and its Doc to Parse's.
func TestRead_IsTheTwoTiersTogether(t *testing.T) {
	t.Parallel()

	skeleton, err := doctemplate.EmbeddedSchema(schemaName)
	if err != nil {
		t.Fatal(err)
	}

	paths, err := filepath.Glob(filepath.Join("testdata", "*.md"))
	if err != nil {
		t.Fatal(err)
	}

	checked := 0

	for _, path := range paths {
		if strings.EqualFold(filepath.Base(path), "README.md") {
			continue
		}

		checked++

		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()

			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			want := validate.Document(content, validate.Options{
				Schema:   check.SchemaFromMarkers(skeleton),
				Headings: headings,
			})
			want = append(want, Validate(content)...)
			finding.Sort(want)

			doc, got := Read(content, ReadOptions{})
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Read() findings =\n%v\nwant\n%v", got, want)
			}

			parsed, err := Parse(content)
			if err != nil {
				parsed = Doc{}
			}

			if !reflect.DeepEqual(doc, parsed) {
				t.Error("Read() Doc is not Parse's")
			}
		})
	}

	if checked == 0 {
		t.Fatal("no corpus document was read")
	}
}

// TestRead_ARejectedDocument: Parse refuses a document with no
// frontmatter, and Read returns a zero Doc with the findings that say why.
func TestRead_ARejectedDocument(t *testing.T) {
	t.Parallel()

	doc, found := Read([]byte("# No frontmatter\n\nText.\n"), ReadOptions{})
	if !reflect.DeepEqual(doc, Doc{}) {
		t.Errorf("Read() Doc = %+v, want the zero Doc", doc)
	}

	codes := map[string]bool{}
	for i := range found {
		codes[found[i].Code] = true
	}

	if !codes[CodeParse] || !codes[finding.CodeFrontmatterMissing] {
		t.Errorf("Read() findings = %v, want %s and %s among them", found, CodeParse, finding.CodeFrontmatterMissing)
	}
}
