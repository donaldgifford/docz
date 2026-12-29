package layout_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/adr"
	"github.com/donaldgifford/docz/v2/pkg/design"
	"github.com/donaldgifford/docz/v2/pkg/doczcore/kinds"
	"github.com/donaldgifford/docz/v2/pkg/impl"
	"github.com/donaldgifford/docz/v2/pkg/investigation"
	"github.com/donaldgifford/docz/v2/pkg/layout"
	"github.com/donaldgifford/docz/v2/pkg/rfc"
	"github.com/donaldgifford/docz/v2/pkg/runbook"
)

var update = flag.Bool("update", false, "regenerate the golden layouts")

// specs is each built-in's heading spec, by type name.
var specs = map[string]func() kinds.HeadingSpec{
	"rfc":           rfc.Headings,
	"adr":           adr.Headings,
	"design":        design.Headings,
	"impl":          impl.Headings,
	"investigation": investigation.Headings,
	"runbook":       runbook.Headings,
}

// customType is the type the exporter's page fixtures are laid out as: no
// built-in's, and no heading spec, so their layouts come from their
// markers' kinds alone.
const customType = "frameworks"

// corpus is every document the goldens cover, with the type each is laid
// out as: each type package's corpus, each parity fixture's documents, and
// the exporter's page fixtures. It is pkg/export/html's corpus, so the two
// packages' goldens describe the same documents.
func corpus(t *testing.T) map[string]string {
	t.Helper()

	out := make(map[string]string)

	add := func(typ string, parts ...string) {
		matches, err := filepath.Glob(filepath.Join(parts...))
		if err != nil {
			t.Fatal(err)
		}

		for _, m := range matches {
			if filepath.Base(m) == "README.md" {
				continue
			}

			as := typ
			if as == "" {
				as = filepath.Base(filepath.Dir(m))
			}

			if as != "templates" {
				out[m] = as
			}
		}
	}

	for name := range specs {
		add(name, "..", name, "testdata", "*.md")
	}

	add("", "..", "..", "test", "parity", "fixtures", "*", "docs", "*", "*.md")
	add(customType, "..", "export", "html", "testdata", "pages", "*.md")

	if len(out) == 0 {
		t.Fatal("the corpus is empty")
	}

	return out
}

// goldenName is a corpus path's golden file: the type package or fixture
// and the file's base name.
func goldenName(path, typ string) string {
	base := strings.TrimSuffix(filepath.Base(path), ".md") + ".layout.json"

	if strings.Contains(path, filepath.Join("test", "parity")) {
		fixture := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))

		return filepath.Join("testdata", "parity", fixture+"-"+typ+"-"+base)
	}

	if typ == customType {
		return filepath.Join("testdata", "pages", base)
	}

	return filepath.Join("testdata", typ, base)
}

// options is the Options a corpus document of typ is laid out with.
func options(typ string) layout.Options {
	var spec kinds.HeadingSpec
	if f, ok := specs[typ]; ok {
		spec = f()
	}

	return layout.Options{Spec: spec, Type: typ, Site: "docz"}
}

// marshal is a layout as its golden's bytes: indented JSON, or the error.
func marshal(t *testing.T, src []byte, typ string) []byte {
	t.Helper()

	l, err := layout.Build(src, options(typ))
	if err != nil {
		return []byte("error: " + err.Error() + "\n")
	}

	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	if err := enc.Encode(l); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestGoldenLayouts(t *testing.T) {
	t.Parallel()

	for path, typ := range corpus(t) {
		t.Run(goldenName(path, typ), func(t *testing.T) {
			t.Parallel()

			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			golden := goldenName(path, typ)
			got := marshal(t, src, typ)

			if *update {
				if err := os.MkdirAll(filepath.Dir(golden), 0o750); err != nil {
					t.Fatal(err)
				}

				if err := os.WriteFile(golden, got, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run go test ./pkg/layout -update)", err)
			}

			if !bytes.Equal(got, want) {
				t.Errorf("%s differs from its golden (run go test ./pkg/layout -update)", path)
			}

			// A document checked out with CRLF line endings has the layout
			// of the one git stores, on the same lines.
			crlf := bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n"))
			if got := marshal(t, crlf, typ); !bytes.Equal(got, want) {
				t.Errorf("%s with CRLF line endings differs from its golden", path)
			}
		})
	}
}
