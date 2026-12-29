package html

import (
	"os"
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
