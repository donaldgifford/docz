package layout_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/impl"
	"github.com/donaldgifford/docz/v3/pkg/layout"
)

// TestPhasesCountMatchesImplProgress holds the phases count of every IMPL
// in the corpus to impl.Doc.Progress, which is what docz inspect and the
// MCP server's get_impl_progress report for the same document.
func TestPhasesCountMatchesImplProgress(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob(filepath.Join("..", "impl", "testdata", "*.md"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no IMPL corpus: %v", err)
	}

	for _, path := range paths {
		if filepath.Base(path) == "README.md" {
			continue
		}

		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()

			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			doc, err := impl.Parse(src)
			if err != nil {
				t.Skipf("pkg/impl does not read it: %v", err)
			}

			l, err := layout.Build(src, options("impl"))
			if err != nil {
				t.Fatal(err)
			}

			var done, total int

			for _, s := range l.Sections {
				if s.Component == layout.Phases {
					done += s.Count.Done
					total += s.Count.Total
				}
			}

			if wantDone, wantTotal := doc.Progress(); done != wantDone || total != wantTotal {
				t.Errorf("count %d of %d, impl.Doc.Progress %d of %d", done, total, wantDone, wantTotal)
			}
		})
	}
}
