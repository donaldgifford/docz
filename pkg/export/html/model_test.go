package html

import (
	"os"
	"strings"
	"testing"
)

// TestSummaryMatchesTheModel holds the paragraph the page lifts into its
// header, which goldmark finds, to the lines pkg/layout names for it with
// no parser, over the whole corpus: every surface lifts the same one.
func TestSummaryMatchesTheModel(t *testing.T) {
	t.Parallel()

	for path, typ := range corpus(t) {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			opts := RenderOptions{Type: typ}
			if f, ok := specs[typ]; ok {
				opts.Spec = f()
			}

			d := mustPrepare(t, src, &opts)
			if _, err := d.panels(); err != nil {
				t.Fatal(err)
			}

			want := 0
			if s := d.model.Header.Summary; s != nil {
				want = s.Start
			}

			if d.summaryLine != want {
				t.Errorf("the page lifts the paragraph on line %d, the model names line %d", d.summaryLine, want)
			}
		})
	}
}

// TestHeadingIDsMatchTheModel holds every heading id the model names to an
// element of the exported page, over the whole corpus. docz-site sets its
// headings' ids from the model by line (IMPL-0036 Phase 5), so a link to a
// heading copied from an exported page lands on that heading in the reader.
func TestHeadingIDsMatchTheModel(t *testing.T) {
	t.Parallel()

	for path, typ := range corpus(t) {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			opts := RenderOptions{Type: typ}
			if f, ok := specs[typ]; ok {
				opts.Spec = f()
			}

			page, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}

			body := string(page.Body)

			d := mustPrepare(t, src, &opts)
			for i := range d.model.Sections {
				for _, h := range d.model.Sections[i].Headings {
					if !strings.Contains(body, ` id="`+h.ID+`"`) {
						t.Errorf("line %d: the model's heading id %q is on no element of the page", h.Line, h.ID)
					}
				}
			}
		})
	}
}
