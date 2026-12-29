package layout_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/layout"
)

// FuzzBuild holds Build to never panicking, and every layout it returns to
// the rules a surface relies on: sections in order that do not overlap,
// every line range inside the document, every region and heading inside
// its section, and no two sections with one id.
func FuzzBuild(f *testing.F) {
	for path := range corpusPaths(f) {
		src, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}

		f.Add(src)
	}

	f.Add([]byte("---\nid: X-1\ntitle: t\n---\n\n## A\n\ntext\n\n<!--docz:phase:start-->\n### Phase 1: x\n<!--docz:phase:end-->\n"))
	f.Add([]byte("---\nid: X-1\n---\n<!--docz:scope:start-->\n"))
	f.Add([]byte("no frontmatter"))

	f.Fuzz(func(t *testing.T, src []byte) {
		for typ := range specs {
			l, err := layout.Build(src, options(typ))
			if err != nil {
				continue
			}

			check(t, src, &l)
		}
	})
}

// corpusPaths is the corpus for a fuzz target, which has no *testing.T.
func corpusPaths(f *testing.F) map[string]string {
	f.Helper()

	out := make(map[string]string)

	for name := range specs {
		matches, err := filepath.Glob(filepath.Join("..", name, "testdata", "*.md"))
		if err != nil {
			f.Fatal(err)
		}

		for _, m := range matches {
			out[m] = name
		}
	}

	return out
}

// check fails t for a layout that breaks a rule.
func check(t *testing.T, src []byte, l *layout.Layout) {
	t.Helper()

	if l.SchemaVersion != layout.SchemaVersion || l.Sections == nil || l.Problems == nil {
		t.Fatalf("schema_version %d, sections nil %v, problems nil %v", l.SchemaVersion, l.Sections == nil, l.Problems == nil)
	}

	total := strings.Count(string(bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))), "\n") + 1
	inside := func(what string, ln layout.Lines, lo, hi int) {
		t.Helper()

		if ln.Start < lo || ln.End > hi || ln.Start > ln.End+1 {
			t.Fatalf("%s lines %d-%d are outside %d-%d", what, ln.Start, ln.End, lo, hi)
		}
	}

	if s := l.Header.Summary; s != nil {
		inside("summary", *s, 1, total)

		if s.Start > s.End {
			t.Fatalf("summary lines %d-%d are empty", s.Start, s.End)
		}
	}

	known := make(map[string]bool)
	for _, c := range layout.Components() {
		known[c] = true
	}

	ids := make(map[string]bool)
	prev := 0

	for i := range l.Sections {
		s := &l.Sections[i]

		inside("section "+s.ID, s.Lines, prev+1, total)
		prev = max(prev, s.Lines.End)

		if s.ID == "" || ids[s.ID] {
			t.Fatalf("section id %q is empty or taken", s.ID)
		}

		ids[s.ID] = true

		if !known[s.Component] {
			t.Fatalf("section %s has the unknown component %q", s.ID, s.Component)
		}

		if len(s.Regions) == 0 {
			t.Fatalf("section %s has no region", s.ID)
		}

		at := s.Lines.Start - 1

		for _, r := range s.Regions {
			inside("region of "+s.ID, r.Lines, at+1, s.Lines.End)

			if r.Body < r.Lines.Start || r.Body > r.Lines.End+2 {
				t.Fatalf("region of %s: body %d is outside %d-%d", s.ID, r.Body, r.Lines.Start, r.Lines.End)
			}

			at = max(at, r.Lines.End)
		}

		line := s.Lines.Start - 1

		for _, h := range s.Headings {
			if h.Line <= line || h.Line > s.Lines.End || h.Depth < 2 || h.Depth > 6 {
				t.Fatalf("heading %q of %s: line %d, depth %d", h.Text, s.ID, h.Line, h.Depth)
			}

			line = h.Line
		}
	}
}
