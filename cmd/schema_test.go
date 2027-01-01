package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	docschema "github.com/donaldgifford/docz/v3/api/schema"
)

func schemaRun(t *testing.T, format string, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer

	r := &Runner{Out: &out, RepoRoot: t.TempDir()}
	err := r.schema(format, args)

	return out.String(), err
}

func TestSchema_List(t *testing.T) {
	out, err := schemaRun(t, formatJSON)
	if err != nil {
		t.Fatal(err)
	}

	var list schemaList
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}

	if list.SchemaVersion != 1 || list.SchemaSet != docschema.Version() ||
		!reflect.DeepEqual(list.Types, docschema.Names()) {
		t.Errorf("list = %+v", list)
	}

	out, err = schemaRun(t, formatYAML)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(out, "schema_version: 1\nschema_set_version: ") || !strings.Contains(out, "\n  - impl\n") {
		t.Errorf("yaml list:\n%s", out)
	}
}

func TestSchema_Type(t *testing.T) {
	want, err := docschema.Type("investigation")
	if err != nil {
		t.Fatal(err)
	}

	// The name, its alias, and any case all print the one file.
	for _, arg := range []string{"investigation", "inv", "INV"} {
		out, err := schemaRun(t, formatJSON, arg)
		if err != nil {
			t.Fatalf("%s: %v", arg, err)
		}

		if out != string(want) {
			t.Errorf("%s: output is not api/schema/investigation.json", arg)
		}
	}

	out, err := schemaRun(t, formatJSON, schemaCore)
	if err != nil {
		t.Fatal(err)
	}

	if out != string(docschema.Core()) {
		t.Error("core: output is not api/schema/core.json")
	}
}

// TestSchema_YAMLIsTheJSON holds the YAML rendering to the JSON's data and
// to its key order, and to block style.
func TestSchema_YAMLIsTheJSON(t *testing.T) {
	for _, arg := range append(docschema.Names(), schemaCore) {
		asJSON, err := schemaRun(t, formatJSON, arg)
		if err != nil {
			t.Fatal(err)
		}

		asYAML, err := schemaRun(t, formatYAML, arg)
		if err != nil {
			t.Fatal(err)
		}

		var fromJSON, fromYAML any
		if err := json.Unmarshal([]byte(asJSON), &fromJSON); err != nil {
			t.Fatal(err)
		}

		if err := yaml.Unmarshal([]byte(asYAML), &fromYAML); err != nil {
			t.Fatalf("%s: not YAML: %v", arg, err)
		}

		// JSON decodes a number as float64 and YAML as int; compare through
		// JSON once more.
		again, err := json.Marshal(fromYAML)
		if err != nil {
			t.Fatal(err)
		}

		var normal any
		if err := json.Unmarshal(again, &normal); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(fromJSON, normal) {
			t.Errorf("%s: the YAML does not hold the JSON's data", arg)
		}

		if !strings.HasPrefix(asYAML, "schema_set_version: ") || strings.Contains(asYAML, "{") {
			t.Errorf("%s: the YAML is not block style in the JSON's key order:\n%.200s", arg, asYAML)
		}
	}
}

func TestSchema_ExitCodes(t *testing.T) {
	for _, tc := range []struct {
		name, format string
		args         []string
	}{
		{"unknown type", formatYAML, []string{"plan"}},
		{"shape file", formatJSON, []string{"schema.schema"}},
		{"bad format", "xml", nil},
		{"text is not a format here", formatText, []string{"impl"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := schemaRun(t, tc.format, tc.args...)
			if !errors.Is(err, errExitCode2) {
				t.Errorf("err = %v, want exit 2", err)
			}

			if out != "" {
				t.Errorf("printed %q before failing", out)
			}
		})
	}
}
