package schema

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestShape_IsClosed(t *testing.T) {
	t.Parallel()

	var doc map[string]any
	if err := json.Unmarshal(Shape(), &doc); err != nil {
		t.Fatalf("the shape is not JSON: %v", err)
	}

	want := "https://github.com/donaldgifford/docz/schemas/schema/v" + strconv.Itoa(ShapeVersion)
	if doc["$id"] != want {
		t.Errorf("$id = %v, want %s", doc["$id"], want)
	}

	if _, ok := doc["$version"].(string); !ok {
		t.Error("no string $version")
	}

	walkClosed(t, "#", doc)
}

// walkClosed fails for any object schema that is not closed.
func walkClosed(t *testing.T, path string, node any) {
	t.Helper()

	switch v := node.(type) {
	case map[string]any:
		if _, ref := v["$ref"]; v["type"] == "object" && !ref {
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

// TestFiles_MatchTheShape validates every generated file against
// schema.schema.json, so a field the generator gains and the shape lacks,
// or the other way round, fails here.
func TestFiles_MatchTheShape(t *testing.T) {
	t.Parallel()

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(Shape()))
	if err != nil {
		t.Fatal(err)
	}

	c := jsonschema.NewCompiler()
	c.AssertFormat()

	if err := c.AddResource(shapeFile, doc); err != nil {
		t.Fatal(err)
	}

	shape, err := c.Compile(shapeFile)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	checked := 0

	for _, entry := range entries {
		// The two JSON Schemas are not instances of the shape.
		if entry.Name() == shapeFile || entry.Name() == configFile {
			continue
		}

		raw, err := files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}

		inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Errorf("%s is not JSON: %v", entry.Name(), err)

			continue
		}

		if err := shape.Validate(inst); err != nil {
			t.Errorf("%s does not match the shape:\n%v", entry.Name(), err)
		}

		checked++
	}

	// core.json and one file per type, and nothing else.
	if want := len(Names()) + 1; checked != want {
		t.Errorf("validated %d files, want %d", checked, want)
	}
}

func TestNamesAndTypes(t *testing.T) {
	t.Parallel()

	names := Names()

	want := []string{"adr", "design", "impl", "investigation", "rfc", "runbook"}
	if !slices.Equal(names, want) {
		t.Errorf("Names() = %v, want %v", names, want)
	}

	for _, name := range names {
		raw, err := Type(name)
		if err != nil {
			t.Fatal(err)
		}

		var typed struct {
			SchemaVersion int    `json:"schema_set_version"`
			Kind          string `json:"kind"`
			Name          string `json:"name"`
		}

		if err := json.Unmarshal(raw, &typed); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if typed.Name != name || typed.Kind != "type" || typed.SchemaVersion != Version() {
			t.Errorf("%s: %+v, with the set at version %d", name, typed, Version())
		}
	}

	for _, name := range []string{"", "core", "schema.schema", "plan", "../core"} {
		if _, err := Type(name); err == nil {
			t.Errorf("Type(%q) returned a schema", name)
		}
	}
}

// TestConfig_IsAClosedSchema holds the configuration file's schema to a
// compiling JSON Schema with no open object in it.
func TestConfig_IsAClosedSchema(t *testing.T) {
	t.Parallel()

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(Config()))
	if err != nil {
		t.Fatal(err)
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource(configFile, doc); err != nil {
		t.Fatal(err)
	}

	if _, err := c.Compile(configFile); err != nil {
		t.Fatal(err)
	}

	var raw map[string]any
	if err := json.Unmarshal(Config(), &raw); err != nil {
		t.Fatal(err)
	}

	want := "https://github.com/donaldgifford/docz/schemas/docz-config/v" + strconv.Itoa(Version())
	if raw["$id"] != want {
		t.Errorf("$id = %v, want %s", raw["$id"], want)
	}

	closedProperties(t, "#", raw)
}

// closedProperties fails for an object schema that lists properties and
// leaves additionalProperties open.
func closedProperties(t *testing.T, path string, node map[string]any) {
	t.Helper()

	if _, ok := node["properties"]; ok {
		if ap, isBool := node["additionalProperties"].(bool); !isBool || ap {
			t.Errorf("%s: properties without additionalProperties: false", path)
		}
	}

	for k, child := range node {
		if m, ok := child.(map[string]any); ok {
			closedProperties(t, path+"/"+k, m)
		}
	}
}
