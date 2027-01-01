package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spliceSchema is the valid schema with its layout pointed at an OpenAPI
// document, which the fixture leaves out so a run over an empty root
// needs none.
func spliceSchema(t *testing.T) Schema {
	t.Helper()

	schema, err := Load(filepath.Join("testdata", "valid"))
	if err != nil {
		t.Fatal(err)
	}

	schema.Layout.OpenAPI = "api/openapi.yaml"

	return schema
}

// TestSplice_Golden holds the components the layout is written as, inside
// a document that has other things in it, to a golden, and the lines
// outside the markers to what they were.
func TestSplice_Golden(t *testing.T) {
	t.Parallel()

	schema := spliceSchema(t)
	root := t.TempDir()

	const before = "components:\n  schemas:\n    Kept:\n      type: string\n" +
		"    # schemagen:layout:start\n    Stale:\n      type: object\n" +
		"    # schemagen:layout:end\n    After:\n      type: string\n"

	path := filepath.Join(root, "api", "openapi.yaml")
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(before), fileMode); err != nil {
		t.Fatal(err)
	}

	files := make(Files)
	if err := Splice(&schema, root, files); err != nil {
		t.Fatal(err)
	}

	got := files["api/openapi.yaml"]

	for _, want := range []string{"    Kept:\n", "    After:\n      type: string\n", "    NoteLayout:\n", "    LayoutSectionFacts:\n"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the spliced document lacks %q", want)
		}
	}

	if strings.Contains(string(got), "Stale") {
		t.Error("the spliced document kept what was between the markers")
	}

	golden := filepath.Join("testdata", "golden", "api", "openapi.yaml.golden")

	if *update {
		if err := os.WriteFile(golden, got, fileMode); err != nil {
			t.Fatal(err)
		}

		return
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update)", err)
	}

	if !bytes.Equal(want, got) {
		t.Errorf("the spliced document differs from its golden (run with -update):\n%s", got)
	}

	// A second splice over its own output changes nothing.
	if err := os.WriteFile(path, got, fileMode); err != nil {
		t.Fatal(err)
	}

	again := make(Files)
	if err := Splice(&schema, root, again); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, again["api/openapi.yaml"]) {
		t.Error("a second splice changed the document")
	}
}

// TestSplice_Refuses holds the failures: a document with no markers, one
// that is missing, and a reference to a def nobody declared.
func TestSplice_Refuses(t *testing.T) {
	t.Parallel()

	schema := spliceSchema(t)
	root := t.TempDir()

	if err := Splice(&schema, root, make(Files)); err == nil {
		t.Error("a missing document was spliced")
	}

	path := filepath.Join(root, "api", "openapi.yaml")
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("components: {}\n"), fileMode); err != nil {
		t.Fatal(err)
	}

	if err := Splice(&schema, root, make(Files)); err == nil {
		t.Error("a document with no markers was spliced")
	}

	schema.Layout.Defs[0].Properties[0].Ref = "nowhere"

	if _, err := Generate(&schema); err == nil {
		t.Error("a reference to an undeclared def generated")
	}
}
