package api

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// openObjects are the schema paths allowed to stay open. facts is closed
// in IMPL-0036 Phase 2, with one type per component.
var openObjects = map[string]bool{
	"#/$defs/section/properties/facts": true,
}

func TestLayoutSchema(t *testing.T) {
	t.Parallel()

	var doc map[string]any
	if err := json.Unmarshal(LayoutSchema, &doc); err != nil {
		t.Fatalf("LayoutSchema is not JSON: %v", err)
	}

	if got, want := doc["$id"], "https://github.com/donaldgifford/docz/schemas/layout/v1"; got != want {
		t.Errorf("$id = %v, want %s", got, want)
	}

	if _, ok := doc["$version"].(string); !ok {
		t.Error("no string $version")
	}

	props, _ := doc["properties"].(map[string]any)
	sv, _ := props["schema_version"].(map[string]any)

	if c, _ := sv["const"].(float64); c != 1 {
		t.Errorf("schema_version const = %v, want 1", sv["const"])
	}

	walkClosed(t, "#", doc)
}

// walkClosed fails for any object schema that is not closed.
func walkClosed(t *testing.T, path string, node any) {
	t.Helper()

	switch v := node.(type) {
	case map[string]any:
		if v["type"] == "object" && !openObjects[path] {
			if ap, ok := v["additionalProperties"].(bool); !ok || ap {
				t.Errorf("%s: object without additionalProperties: false", path)
			}
		}

		for k, child := range v {
			walkClosed(t, path+"/"+k, child)
		}
	case []any:
		for i, child := range v {
			walkClosed(t, path+"/"+strconv.Itoa(i), child)
		}
	}
}

// TestLayoutGoldensMatchSchema validates every golden layout pkg/layout
// writes against the closed schema, so a field the Go types gain and the
// schema lacks, or the other way round, fails here.
func TestLayoutGoldensMatchSchema(t *testing.T) {
	t.Parallel()

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(LayoutSchema))
	if err != nil {
		t.Fatal(err)
	}

	c := jsonschema.NewCompiler()
	c.AssertFormat()

	if err := c.AddResource("layout.schema.json", doc); err != nil {
		t.Fatal(err)
	}

	sch, err := c.Compile("layout.schema.json")
	if err != nil {
		t.Fatal(err)
	}

	goldens, err := filepath.Glob(filepath.Join("..", "pkg", "layout", "testdata", "*", "*.layout.json"))
	if err != nil {
		t.Fatal(err)
	}

	if len(goldens) == 0 {
		t.Fatal("no golden layouts under pkg/layout/testdata")
	}

	for _, g := range goldens {
		raw, err := os.ReadFile(g)
		if err != nil {
			t.Fatal(err)
		}

		inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Errorf("%s is not JSON: %v", g, err)

			continue
		}

		if err := sch.Validate(inst); err != nil {
			t.Errorf("%s does not match the schema:\n%v", g, err)
		}
	}
}
