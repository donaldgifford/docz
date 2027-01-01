package html_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/design"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
	"github.com/donaldgifford/docz/v3/pkg/export/html"
	"github.com/donaldgifford/docz/v3/pkg/impl"
)

// BenchmarkRender renders the largest corpus document, DESIGN-0014, and
// the largest IMPL, whose phases take the typed path. IMPL-0036 Phase 3
// moved the layout into pkg/layout and held Render to within a tenth of
// what it cost before.
func BenchmarkRender(b *testing.B) {
	bench := func(typ, name string, spec kinds.HeadingSpec) {
		b.Run(name, func(b *testing.B) {
			src, err := os.ReadFile(filepath.Join("..", "..", typ, "testdata", name+".md"))
			if err != nil {
				b.Fatal(err)
			}

			opts := html.RenderOptions{Spec: spec, Type: typ, Site: "docz", Mermaid: html.MermaidSource}

			b.ReportAllocs()

			for b.Loop() {
				if _, err := html.Render(src, opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	bench("design", "docz-design-0014", design.Headings())
	bench("impl", "api-impl-0004", impl.Headings())
}
