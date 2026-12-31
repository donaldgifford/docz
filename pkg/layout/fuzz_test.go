package layout_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/layout"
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

		if s.Component == layout.Text && (s.Facts != nil || s.Count != nil) {
			t.Fatalf("text section %s has facts or a count", s.ID)
		}

		if s.Facts != nil {
			checkFacts(t, s, reflect.ValueOf(s.Facts))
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

// checkFacts walks a section's facts and fails t for a line or a line
// range outside the section. A line of 0 says "none" where the type's
// comment allows it: a card's heading, the Last Verified table's line.
func checkFacts(t *testing.T, s *layout.Section, v reflect.Value) {
	t.Helper()

	line := func(what string, n int) {
		t.Helper()

		if n < s.Lines.Start || n > s.Lines.End {
			t.Fatalf("section %s (%s, lines %d-%d): %s is line %d", s.ID, s.Component, s.Lines.Start, s.Lines.End, what, n)
		}
	}

	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			checkFacts(t, s, v.Elem())
		}
	case reflect.Slice:
		for i := range v.Len() {
			checkFacts(t, s, v.Index(i))
		}
	case reflect.Struct:
		if ln, ok := v.Interface().(layout.Lines); ok {
			if ln.Start < s.Lines.Start || ln.End > s.Lines.End || ln.Start > ln.End+1 {
				t.Fatalf(
					"section %s (%s, lines %d-%d): a range is lines %d-%d",
					s.ID, s.Component, s.Lines.Start, s.Lines.End, ln.Start, ln.End,
				)
			}

			return
		}

		for i := range v.NumField() {
			f, name := v.Field(i), v.Type().Field(i).Name

			switch name {
			case "Line", "Heading", "NoteLine":
				none := name != "Line" || v.Type() == reflect.TypeFor[layout.LastVerifiedFacts]()
				if n := int(f.Int()); n != 0 || !none {
					line(v.Type().Name()+"."+name, n)
				}
			case "Items":
				for j := range f.Len() {
					line("a checklist item", int(f.Index(j).Int()))
				}
			default:
				checkFacts(t, s, f)
			}
		}
	default:
	}
}
