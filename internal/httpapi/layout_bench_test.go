package httpapi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/donaldgifford/docz/v3/internal/docfindings"
	"github.com/donaldgifford/docz/v3/internal/store"
	"github.com/donaldgifford/docz/v3/pkg/layout"
)

// largestFixture is the biggest document in the type packages' corpora,
// which is what IMPL-0038 Phase 4 measures the layout endpoint on.
const largestFixture = "../../pkg/design/testdata/docz-design-0014.md"

func benchDoc(b *testing.B) (store.Repo, store.Document) {
	b.Helper()

	raw, err := os.ReadFile(filepath.FromSlash(largestFixture))
	if err != nil {
		b.Fatal(err)
	}

	return store.Repo{Name: "docz"}, store.Document{Type: "design", Path: "docs/design/0014-x.md", RawMd: string(raw)}
}

// BenchmarkLayoutBuildOnly is the endpoint's work before the findings were
// added: the layout model alone.
func BenchmarkLayoutBuildOnly(b *testing.B) {
	repo, doc := benchDoc(b)

	b.ResetTimer()

	for b.Loop() {
		// What buildLayout was, the heading spec derived per request.
		opts := layout.Options{Spec: headingSpec(doc.Type), Type: doc.Type, Site: repo.Name}
		if _, err := layout.Build([]byte(doc.RawMd), opts); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkLayoutWithFindings is the endpoint's work now for a version of
// a document it has served before: the layout, and the document's errors
// from the cache.
func BenchmarkLayoutWithFindings(b *testing.B) {
	repo, doc := benchDoc(b)

	b.ResetTimer()

	for b.Loop() {
		if _, err := buildLayout(&repo, &doc); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkLayoutFirstRequest is the endpoint's work the first time it
// serves a version of a document: the layout and the check itself.
func BenchmarkLayoutFirstRequest(b *testing.B) {
	repo, doc := benchDoc(b)
	cfg := docfindings.ConfigFromSnapshot(repo.ConfigSnapshot)

	b.ResetTimer()

	for b.Loop() {
		opts := layout.Options{Spec: headingSpec(doc.Type), Type: doc.Type, Site: repo.Name}
		if _, err := layout.Build([]byte(doc.RawMd), opts); err != nil {
			b.Fatal(err)
		}

		docfindings.Check(&cfg, doc.Type, doc.Path, []byte(doc.RawMd))
	}
}
