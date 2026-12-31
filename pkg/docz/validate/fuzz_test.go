package validate_test

import (
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// FuzzDocument pins the contract that makes Document usable in a CI gate: it
// is total. Arbitrary bytes are a document with findings, never a panic and
// never an error, because the documents that most need validating are the
// broken ones.
func FuzzDocument(f *testing.F) {
	for _, seed := range []string{
		goodFrontmatter,
		goodFrontmatter + "<!--docz:summary:start-->\n## Summary\n\ntext\n<!--docz:summary:end-->\n",
		goodFrontmatter + "<!--docz:summary:end-->\n",
		goodFrontmatter + "<!--toc:start-->\n- [A](#a)\n<!--toc:end-->\n\n## A\n",
		"---\n",
		"---\nnot: yaml: at: all\n---\n",
		"",
		"\r\n",
		"# no frontmatter\n",
	} {
		f.Add([]byte(seed))
	}

	opts := validate.Options{
		Schema:      schemaOf("toc", "summary", "references"),
		Type:        rfcType(),
		Filename:    "0001-a-title.md",
		Headings:    kinds.HeadingSpec{{Kind: "summary", Level: 2, Text: "summary"}},
		MinHeadings: 2,
	}

	f.Fuzz(func(t *testing.T, content []byte) {
		for _, got := range validate.Document(content, opts) {
			if got.Code == "" {
				t.Fatal("a finding with no code: the code is the contract")
			}

			if got.Detail == "" {
				t.Fatalf("%s has no detail", got.Code)
			}

			if got.Severity != finding.Error && got.Severity != finding.Warning {
				t.Fatalf("%s has severity %d", got.Code, got.Severity)
			}

			// A line a consumer cannot point at is worse than no line: 0
			// means the whole document, and anything past the end is a bug.
			if got.Line < 0 {
				t.Fatalf("%s reports line %d", got.Code, got.Line)
			}
		}
	})
}
