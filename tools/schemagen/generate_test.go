package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/golden")

// TestGenerate_Golden holds every file a run writes for the small schema
// under testdata/valid to its golden. A file whose name ends in .go is kept
// with a .golden suffix, so the go tool does not read it as source.
func TestGenerate_Golden(t *testing.T) {
	t.Parallel()

	schema, err := Load(filepath.Join("testdata", "valid"))
	if err != nil {
		t.Fatal(err)
	}

	files, err := Generate(&schema)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) == 0 {
		t.Fatal("the run generated nothing")
	}

	for _, path := range files.paths() {
		golden := filepath.Join("testdata", "golden", filepath.FromSlash(path)+".golden")

		if *update {
			if err := os.MkdirAll(filepath.Dir(golden), dirMode); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(golden, files[path], fileMode); err != nil {
				t.Fatal(err)
			}

			continue
		}

		want, err := os.ReadFile(golden)
		if err != nil {
			t.Errorf("%s: %v (run with -update)", path, err)

			continue
		}

		if !bytes.Equal(want, files[path]) {
			t.Errorf("%s differs from its golden (run with -update):\n%s", path, files[path])
		}
	}
}

// TestRun_CheckThenWrite runs the command as the recipes do: a check over an
// empty root is stale, a write fills it, and a second check is clean.
func TestRun_CheckThenWrite(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	args := []string{"-schema", filepath.Join("testdata", "valid"), "-root", root}

	var out bytes.Buffer

	if err := run(append(args, "-check"), &out); err == nil {
		t.Fatal("a check over an empty root passed")
	}

	if err := run(args, &out); err != nil {
		t.Fatal(err)
	}

	out.Reset()

	if err := run(append(args, "-check"), &out); err != nil {
		t.Fatalf("check after a write: %v\n%s", err, out.String())
	}
}

func TestConstName(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ code, prefix, want string }{
		{"region.missing", "", "CodeRegionMissing"},
		{"region.duplicate-singleton", "", "CodeRegionDuplicateSingleton"},
		{"impl.phase.no-tasks", "impl", "CodePhaseNoTasks"},
		{"inv.parse", "inv", "CodeParse"},
		{"implicit.rule", "impl", "CodeImplicitRule"},
	} {
		if got := constName(tc.code, tc.prefix); got != tc.want {
			t.Errorf("constName(%q, %q) = %s, want %s", tc.code, tc.prefix, got, tc.want)
		}
	}
}

// TestGenerate_RefusesTwoCodesWithOneName holds the generator to an error
// for two codes whose constants would collide, which the Go compiler would
// otherwise report against a generated file.
func TestGenerate_RefusesTwoCodesWithOneName(t *testing.T) {
	t.Parallel()

	schema := Schema{Core: &Core{Package: "pkg/finding", Rules: []Rule{
		{Code: "a.b-c", Severity: severityError, Since: 1, Summary: "s", Fix: "f"},
		{Code: "a.b.c", Severity: severityError, Since: 1, Summary: "s", Fix: "f"},
	}}}

	if _, err := Generate(&schema); err == nil {
		t.Fatal("two codes with one constant name generated")
	}
}

func TestWrap(t *testing.T) {
	t.Parallel()

	long := "a" + string(bytes.Repeat([]byte("b"), pageWidth+5))
	text := "one two " + long + " three " + string(bytes.Repeat([]byte("word "), 40))

	for _, line := range bytes.Split([]byte(wrap(text)), []byte("\n")) {
		if len(line) > pageWidth && string(line) != long {
			t.Errorf("line of %d: %s", len(line), line)
		}
	}

	if got := wrap("  a   b  "); got != "a b\n" {
		t.Errorf("wrap = %q", got)
	}
}
