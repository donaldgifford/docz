package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	clischema "github.com/donaldgifford/docz/v3/api/cli"
	docschema "github.com/donaldgifford/docz/v3/api/schema"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
)

// contractDir holds one committed output per governed command, captured
// with -update and re-validated on every run, so a schema change that would
// reject output docz has already shipped fails here too.
var contractDir = filepath.Join("testdata", "cli-contract", "v1")

// contractSchemas compiles every embedded schema, closed as committed, with
// format assertions on.
func contractSchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()

	c := jsonschema.NewCompiler()
	c.AssertFormat()

	for _, name := range clischema.Names {
		raw, err := clischema.Schema(name)
		if err != nil {
			t.Fatal(err)
		}

		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("schema %s: %v", name, err)
		}

		if err := c.AddResource(name+".schema.json", doc); err != nil {
			t.Fatalf("schema %s: %v", name, err)
		}
	}

	out := make(map[string]*jsonschema.Schema, len(clischema.Names))

	for _, name := range clischema.Names {
		sch, err := c.Compile(name + ".schema.json")
		if err != nil {
			t.Fatalf("compiling %s: %v", name, err)
		}

		out[name] = sch
	}

	return out
}

// schemaShape compiles api/schema's closed schema, which governs what
// `docz schema <type> --format json` prints.
func schemaShape(t *testing.T) *jsonschema.Schema {
	t.Helper()

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(docschema.Shape()))
	if err != nil {
		t.Fatal(err)
	}

	c := jsonschema.NewCompiler()
	c.AssertFormat()

	if err := c.AddResource("schema.schema.json", doc); err != nil {
		t.Fatal(err)
	}

	sch, err := c.Compile("schema.schema.json")
	if err != nil {
		t.Fatal(err)
	}

	return sch
}

// contractCheck validates one output against its schema and, under -update,
// records it as the committed fixture.
func contractCheck(t *testing.T, sch *jsonschema.Schema, fixture string, output []byte) {
	t.Helper()

	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(output))
	if err != nil {
		t.Fatalf("%s: output is not JSON: %v\n%s", fixture, err, output)
	}

	if err := sch.Validate(inst); err != nil {
		t.Errorf("%s: output does not match its schema:\n%v\n%s", fixture, err, output)
	}

	// A governed path is forward-slashed on every host (DESIGN-0030 part
	// 2). On Linux and macOS no path holds a backslash to begin with, so
	// this is the Windows job's assertion; the schema cannot make it,
	// because a description is prose.
	for _, bad := range backslashedPaths(inst, "") {
		t.Errorf("%s: %s holds a backslash; a reported path is forward-slashed on every host", fixture, bad)
	}

	if *updateExportGoldens {
		if err := os.MkdirAll(contractDir, docfile.DirMode); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(contractDir, fixture+".json"), output, docfile.FileMode); err != nil {
			t.Fatal(err)
		}
	}
}

// governedPathKeys are the JSON keys whose values are paths docz reports:
// a document, a directory, and the export's output directory.
var governedPathKeys = map[string]bool{"path": true, "dir": true, "out": true}

// backslashedPaths walks decoded JSON and returns "<where> = <value>" for
// every string under a governed path key, or in an array under one, that
// holds a backslash.
func backslashedPaths(v any, where string) []string {
	var out []string

	switch v := v.(type) {
	case map[string]any:
		for key, child := range v {
			at := where + "." + key

			if governedPathKeys[key] {
				out = append(out, backslashedStrings(child, at)...)
			}

			out = append(out, backslashedPaths(child, at)...)
		}
	case []any:
		for i, child := range v {
			out = append(out, backslashedPaths(child, where+"["+strconv.Itoa(i)+"]")...)
		}
	}

	slices.Sort(out)

	return out
}

// backslashedStrings reports v when it is a string holding a backslash, and
// each such string when it is an array of them.
func backslashedStrings(v any, where string) []string {
	switch v := v.(type) {
	case string:
		if strings.Contains(v, `\`) {
			return []string{where + " = " + v}
		}
	case []any:
		var out []string
		for i, child := range v {
			out = append(out, backslashedStrings(child, where+"["+strconv.Itoa(i)+"]")...)
		}

		return out
	}

	return nil
}

// TestBackslashedPaths proves the walk above finds what it is for. Every
// output the contract test sees on Linux and macOS passes it, so without
// this a walk that found nothing at all would look the same as one that
// works.
func TestBackslashedPaths(t *testing.T) {
	doc := `{
		"path": "docs\\rfc\\0001-x.md",
		"title": "a\\b is not a path",
		"update": {"dir": "docs\\rfc", "index": {"path": "docs/rfc/README.md"}},
		"pages": [{"path": "rfc/0001-x.html"}, {"path": "rfc\\0002-y.html"}],
		"out": "build/html"
	}`

	inst, err := jsonschema.UnmarshalJSON(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}

	got := backslashedPaths(inst, "")
	want := []string{
		`.pages[1].path = rfc\0002-y.html`,
		`.path = docs\rfc\0001-x.md`,
		`.update.dir = docs\rfc`,
	}

	if !slices.Equal(got, want) {
		t.Errorf("backslashedPaths() = %q, want %q", got, want)
	}
}

// TestCLIJSONContract runs every governed command through a Runner over the
// parity fixtures and validates its output against the closed schema. An
// added, renamed, or removed field fails here (DESIGN-0024 §3).
func TestCLIJSONContract(t *testing.T) {
	schemas := contractSchemas(t)

	t.Run("inspect", func(t *testing.T) {
		for _, tc := range []struct{ fixture, arg, name string }{
			{"design", "DESIGN-0001", "inspect-design"},
			{"impl", "IMPL-0001", "inspect-impl"},
			{"custom", "FW-0001", "inspect-custom"},
		} {
			r, out, _ := fixtureRunner(t, tc.fixture)
			// The layout's eyebrow names the repository, by its remote.
			r.Git = staticGit{Remote: "https://github.com/acme/fixture"}

			if err := r.inspect(t.Context(), formatJSON, tc.arg); err != nil {
				t.Fatalf("inspect(%s) = %v", tc.arg, err)
			}

			contractCheck(t, schemas["inspect"], tc.name, out.Bytes())
		}

		r, out, root := fixtureRunner(t, "design")
		rel := "docs/design/draft.md"
		vtestWrite(t, filepath.Join(root, rel), "## Overview\n\nText.\n")

		if err := r.inspect(t.Context(), formatJSON, rel); err != nil {
			t.Fatalf("inspect(%s) = %v", rel, err)
		}

		contractCheck(t, schemas["inspect"], "inspect-no-frontmatter", out.Bytes())
	})

	t.Run("validate", func(t *testing.T) {
		// Findings exit non-zero; the output is the subject, so the errors
		// are discarded.
		r, out, _ := fixtureRunner(t, "rfc")
		_ = r.validate(t.Context(), validateOpts{format: formatJSON}, nil)
		contractCheck(t, schemas["validate"], "validate-repository", out.Bytes())

		out.Reset()
		_ = r.validate(t.Context(), validateOpts{format: formatJSON}, []string{"RFC-0001"})
		contractCheck(t, schemas["validate"], "validate-document", out.Bytes())

		// The legacy fixture's configuration has a plan block and names
		// no scope, so its report carries the config array.
		cr, cout, croot := fixtureRunner(t, "legacy")
		cr.ConfigFile = filepath.Join(croot, ".docz.yaml")
		_ = cr.validate(t.Context(), validateOpts{format: formatJSON}, nil)
		contractCheck(t, schemas["validate"], "validate-config", cout.Bytes())

		vr, vout, _ := vtestRunner(t, vtestUnmarked())
		_ = vr.validate(t.Context(), validateOpts{format: formatJSON, fix: true}, nil)
		contractCheck(t, schemas["validate"], "validate-fix", vout.Bytes())
	})

	t.Run("create", func(t *testing.T) {
		r, out, _ := fixtureRunner(t, "design")
		r.Cfg.Wiki.AutoUpdate = true

		if err := r.WikiInit(t.Context(), wikiInitOpts{siteName: "fixture"}); err != nil {
			t.Fatal(err)
		}

		out.Reset()

		if err := r.Create(t.Context(), createOpts{format: formatJSON}, []string{"design", "Contract"}); err != nil {
			t.Fatalf("create = %v", err)
		}

		contractCheck(t, schemas["create"], "create", out.Bytes())
	})

	t.Run("list", func(t *testing.T) {
		r, out, _ := fixtureRunner(t, "custom")
		if err := r.List(t.Context(), listOpts{format: formatJSON}, nil); err != nil {
			t.Fatalf("list = %v", err)
		}

		contractCheck(t, schemas["list"], "list", out.Bytes())
	})

	t.Run("schema", func(t *testing.T) {
		r, out, _ := fixtureRunner(t, "custom")
		if err := r.schema(formatJSON, nil); err != nil {
			t.Fatalf("schema = %v", err)
		}

		contractCheck(t, schemas["schema"], "schema", out.Bytes())

		// With an argument the output is a file of api/schema, which that
		// package's own closed schema governs.
		shape := schemaShape(t)

		for _, arg := range append(docschema.Names(), schemaCore) {
			r, out, _ := fixtureRunner(t, "custom")
			if err := r.schema(formatJSON, []string{arg}); err != nil {
				t.Fatalf("schema %s = %v", arg, err)
			}

			// No fixture: the output is the committed file itself.
			inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(out.Bytes()))
			if err != nil {
				t.Fatalf("schema %s: output is not JSON: %v", arg, err)
			}

			if err := shape.Validate(inst); err != nil {
				t.Errorf("schema %s: output does not match api/schema's shape:\n%v", arg, err)
			}
		}
	})

	// explain prints text, so its contract is the text: one code of the
	// core's and one of a type's, held to the committed output.
	t.Run("explain", func(t *testing.T) {
		for _, code := range []string{"open-questions.unread", "impl.phase.no-tasks"} {
			r, out, _ := fixtureRunner(t, "custom")
			if err := r.explain(code); err != nil {
				t.Fatalf("explain %s = %v", code, err)
			}

			fixture := filepath.Join("testdata", "explain", code+".txt")

			if *updateExportGoldens {
				if err := os.MkdirAll(filepath.Dir(fixture), docfile.DirMode); err != nil {
					t.Fatal(err)
				}

				if err := os.WriteFile(fixture, out.Bytes(), docfile.FileMode); err != nil {
					t.Fatal(err)
				}

				continue
			}

			want, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatalf("%v (run with -update)", err)
			}

			if !bytes.Equal(docfile.NormalizeLineEndings(want), out.Bytes()) {
				t.Errorf("explain %s differs from %s:\n%s", code, fixture, out.String())
			}
		}
	})

	t.Run("export-html", func(t *testing.T) {
		for _, fixture := range []string{"rfc", "adr", "design", "impl", "investigation", "custom"} {
			r, out, _ := fixtureRunner(t, fixture)
			opts := exportHTMLOpts{format: formatJSON, theme: "paper", mermaid: "source"}

			if err := r.exportHTML(t.Context(), &opts, nil); err != nil {
				t.Fatalf("export html (%s) = %v", fixture, err)
			}

			contractCheck(t, schemas["export-html"], "export-html-"+fixture, out.Bytes())
		}

		r, out, _ := fixtureRunner(t, "impl")
		opts := exportHTMLOpts{format: formatJSON, theme: "paper", mermaid: "embed", dryRun: true}

		if err := r.exportHTML(t.Context(), &opts, []string{"IMPL-0001"}); err != nil {
			t.Fatalf("export html --dry-run IMPL-0001 = %v", err)
		}

		contractCheck(t, schemas["export-html"], "export-html-dry-run", out.Bytes())
	})
}

// TestCLIJSONContractFixtures re-validates every committed output, including
// the review record fixtures docz-review's own tests share.
func TestCLIJSONContractFixtures(t *testing.T) {
	schemas := contractSchemas(t)

	entries, err := os.ReadDir(contractDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) == 0 {
		t.Fatal("no committed contract fixtures")
	}

	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".json")

		// A fixture is named <schema>-<case>, and a schema's name may hold a
		// dash itself (export-html), so the longest name it opens with wins.
		schema := ""
		for n := range schemas {
			if (name == n || strings.HasPrefix(name, n+"-")) && len(n) > len(schema) {
				schema = n
			}
		}

		sch, ok := schemas[schema]
		if !ok {
			t.Errorf("%s names no schema", e.Name())

			continue
		}

		raw, err := os.ReadFile(filepath.Join(contractDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}

		inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}

		if err := sch.Validate(inst); err != nil {
			t.Errorf("%s no longer matches %s.schema.json:\n%v", e.Name(), schema, err)
		}
	}
}
