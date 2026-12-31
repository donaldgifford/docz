package check_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// goodFrontmatter opens every fixture here with a frontmatter block. This
// package never reads it: it is there because the documents the rules run
// over have one, and a rule that tripped on it would be a bug.
const goodFrontmatter = "---\nid: RFC-0001\ntitle: \"A title\"\n" +
	"status: Draft\nauthor: A\ncreated: 2026-09-20\n---\n\n# RFC-0001: A title\n\n"

func schemaOf(kindNames ...string) check.Schema {
	regions := make([]check.SchemaRegion, 0, len(kindNames))
	for _, kind := range kindNames {
		regions = append(regions, check.SchemaRegion{Kind: kind})
	}

	return check.Schema{Regions: regions}
}

// TestDocument is one failing and one passing document for each family of
// general rule. The frontmatter rules are docz's own and are tested where
// they live, in pkg/docz/validate, whose corpus and code-family tests run
// every rule here a second time through the composed Document.
func TestDocument(t *testing.T) {
	t.Parallel()

	summary := "<!--docz:summary:start-->\n## Summary\n\ntext\n<!--docz:summary:end-->\n"

	tests := []struct {
		name     string
		body     string
		opts     check.Options
		wantCode string // "" means the case must report nothing
		wantSev  finding.Severity
	}{
		{
			name:     "file.crlf: a lone carriage return",
			body:     goodFrontmatter + "text\rmore\n",
			wantCode: "file.crlf",
			wantSev:  finding.Error,
		},
		{
			name: "file.crlf: CRLF passes",
			body: strings.ReplaceAll(goodFrontmatter+summary, "\n", "\r\n"),
		},
		{
			name:     "marker.stray-end: an end with no start",
			body:     goodFrontmatter + "<!--docz:summary:end-->\n",
			wantCode: "marker.stray-end",
			wantSev:  finding.Error,
		},
		{
			name:     "marker.unclosed: a start with no end",
			body:     goodFrontmatter + "<!--docz:summary:start-->\n## Summary\n\ntext\n",
			wantCode: "marker.unclosed",
			wantSev:  finding.Error,
		},
		{
			name:     "region.missing: the schema wants a region the document lacks",
			body:     goodFrontmatter + summary,
			opts:     check.Options{Schema: schemaOf("summary", "references")},
			wantCode: "region.missing",
			wantSev:  finding.Error,
		},
		{
			name: "region.missing: every region present passes",
			body: goodFrontmatter + summary,
			opts: check.Options{Schema: schemaOf("summary")},
		},
		{
			name: "region.inferred: an unmarked document read by its headings",
			body: goodFrontmatter + "## Summary\n\ntext\n",
			opts: check.Options{
				Schema:   schemaOf("summary"),
				Headings: kinds.HeadingSpec{{Kind: "summary", Level: 2, Text: "summary"}},
			},
			wantCode: finding.CodeRegionInferred,
			wantSev:  finding.Warning,
		},
		{
			name: "references.no-link: a reference with no link",
			body: goodFrontmatter +
				"<!--docz:references:start-->\n## References\n\n- no link here\n<!--docz:references:end-->\n",
			wantCode: "references.no-link",
			wantSev:  finding.Warning,
		},
		{
			name: "toc.stale: entries that no longer match the headings",
			body: goodFrontmatter +
				"<!--toc:start-->\n- [Gone](#gone)\n<!--toc:end-->\n\n## A\n\n## B\n",
			opts:     check.Options{MinHeadings: 2},
			wantCode: "toc.stale",
			wantSev:  finding.Warning,
		},
		{
			name:     "toc.missing: the schema wants a table of contents",
			body:     goodFrontmatter + "## A\n",
			opts:     check.Options{Schema: schemaOf("toc")},
			wantCode: "toc.missing",
			wantSev:  finding.Warning,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := check.Document([]byte(tt.body), tt.opts)

			if tt.wantCode == "" {
				for _, f := range got {
					t.Errorf("unexpected finding: %s", f)
				}

				return
			}

			i := slices.IndexFunc(got, func(f finding.Finding) bool { return f.Code == tt.wantCode })
			if i < 0 {
				t.Fatalf("want %s, got %v", tt.wantCode, got)
			}

			if got[i].Severity != tt.wantSev {
				t.Errorf("%s severity = %s, want %s", tt.wantCode, got[i].Severity, tt.wantSev)
			}
		})
	}
}

// Frontmatter is not this package's to judge (ADR-0006): a document with
// none, or with a block docz would reject, gets no finding for it here.
func TestDocument_DoesNotReadFrontmatter(t *testing.T) {
	t.Parallel()

	for _, body := range []string{
		"# no frontmatter\n\ntext\n",
		"---\nid: nonsense\nstatus: Unheard Of\n---\n\ntext\n",
		"---\nnot: yaml: at: all\n---\n",
	} {
		for _, f := range check.Document([]byte(body), check.Options{}) {
			t.Errorf("%q reports %s", body, f)
		}
	}
}

// Findings come back in the order a reader walks the document, with the
// ones about the document as a whole first.
func TestDocument_FindingOrder(t *testing.T) {
	t.Parallel()

	body := goodFrontmatter +
		"<!--docz:references:start-->\n## References\n\n- no link here\n- nor here\n" +
		"<!--docz:references:end-->\n"

	got := check.Document([]byte(body), check.Options{Schema: schemaOf("summary")})

	if len(got) < 3 {
		t.Fatalf("expected at least three findings, got %v", got)
	}

	if got[0].Line != 0 || got[0].Code != "region.missing" {
		t.Errorf("first finding = %s, want the document-level region.missing", got[0])
	}

	for i := 1; i < len(got); i++ {
		if got[i].Line < got[i-1].Line {
			t.Errorf("findings out of line order: %s after %s", got[i], got[i-1])
		}
	}
}

// FuzzDocument pins that Document is total: arbitrary bytes are a document
// with findings, never a panic, and every finding has a code, a detail, a
// severity, and a line a consumer can point at.
func FuzzDocument(f *testing.F) {
	for _, seed := range []string{
		goodFrontmatter,
		goodFrontmatter + "<!--docz:summary:start-->\n## Summary\n\ntext\n<!--docz:summary:end-->\n",
		goodFrontmatter + "<!--docz:summary:end-->\n",
		goodFrontmatter + "<!--toc:start-->\n- [A](#a)\n<!--toc:end-->\n\n## A\n",
		"---\n",
		"",
		"\r\n",
	} {
		f.Add([]byte(seed))
	}

	opts := check.Options{
		Schema:      schemaOf("toc", "summary", "references"),
		Headings:    kinds.HeadingSpec{{Kind: "summary", Level: 2, Text: "summary"}},
		MinHeadings: 2,
	}

	f.Fuzz(func(t *testing.T, content []byte) {
		for _, got := range check.Document(content, opts) {
			if got.Code == "" || got.Detail == "" {
				t.Fatalf("a finding with no code or no detail: %+v", got)
			}

			if got.Severity != finding.Error && got.Severity != finding.Warning {
				t.Fatalf("%s has severity %d", got.Code, got.Severity)
			}

			if got.Line < 0 {
				t.Fatalf("%s reports line %d", got.Code, got.Line)
			}
		}
	})
}
