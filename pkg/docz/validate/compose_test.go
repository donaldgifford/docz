package validate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// doczOnly reports whether a code is one this package adds to the general
// tier: the frontmatter rules, the schema name, and the filename.
func doczOnly(code string) bool {
	return strings.HasPrefix(code, "frontmatter.") || code == "schema.name" || code == "file.name"
}

// TestDocument_IsCheckPlusFrontmatter holds the split of ADR-0006 to what it
// claims: Document is check.Document with docz's frontmatter rules beside
// it, so taking those codes away leaves exactly the general tier's
// findings, in its order.
func TestDocument_IsCheckPlusFrontmatter(t *testing.T) {
	t.Parallel()

	bodies := map[string][]byte{
		"no frontmatter":   []byte("# A title\n\n## Summary\n\ntext\n"),
		"a stray end":      []byte(goodFrontmatter + "<!--docz:summary:end-->\n"),
		"a bare reference": []byte(goodFrontmatter + "<!--docz:references:start-->\n## References\n\n- x\n<!--docz:references:end-->\n"),
		"a lone CR":        []byte(goodFrontmatter + "text\rmore\n"),
	}

	for _, name := range config.DocTypeNames() {
		bodies[name+" template"] = renderTemplate(t, name)
		bodies[name+" template, unmarked"] = stripDoczMarkers(renderTemplate(t, name))
	}

	for label, body := range bodies {
		for _, name := range config.DocTypeNames() {
			t.Run(label+" as "+name, func(t *testing.T) {
				t.Parallel()

				opts := optionsFor(t, name, "notes.md")

				var got []finding.Finding

				for _, f := range validate.Document(body, opts) {
					if !doczOnly(f.Code) {
						got = append(got, f)
					}
				}

				want := check.Document(body, check.Options{
					Schema:      opts.Schema,
					Headings:    opts.Headings,
					MinHeadings: opts.MinHeadings,
				})

				if !slices.Equal(got, want) {
					t.Errorf("composed findings less docz's own:\n%v\ngeneral tier:\n%v", got, want)
				}
			})
		}
	}
}
