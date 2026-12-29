package api

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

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
		// An object that is a $ref is closed by what it refers to.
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

// TestOpenAPILayoutSchemasMatch holds the OpenAPI spec's DocumentLayout
// and Layout* component schemas to layout.schema.json: the top-level
// object and each $def, with "#/$defs/x" read as
// "#/components/schemas/LayoutX". The spec is one file a consumer
// fetches, so it carries the shapes rather than a reference out of it,
// and this is what keeps the copy from drifting.
func TestOpenAPILayoutSchemasMatch(t *testing.T) {
	t.Parallel()

	var spec struct {
		Components struct {
			Schemas map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(Spec, &spec); err != nil {
		t.Fatal(err)
	}

	var schema map[string]any
	if err := json.Unmarshal(LayoutSchema, &schema); err != nil {
		t.Fatal(err)
	}

	defs, ok := schema["$defs"].(map[string]any)
	if !ok {
		t.Fatal("layout.schema.json has no $defs")
	}

	want := map[string]any{"DocumentLayout": map[string]any{}}

	for k, v := range schema {
		switch k {
		case "$schema", "$id", "$version", "title", "$defs":
		default:
			want["DocumentLayout"].(map[string]any)[k] = v
		}
	}

	for k, v := range defs {
		want[layoutComponent(k)] = v
	}

	got := 0

	for name := range spec.Components.Schemas {
		if name == "DocumentLayout" || strings.HasPrefix(name, "Layout") {
			got++
		}
	}

	if got != len(want) {
		t.Errorf("the spec has %d layout schemas, layout.schema.json %d", got, len(want))
	}

	for name, w := range want {
		// Through JSON, so both sides hold the same number and map types.
		a, err := json.Marshal(openAPIRefs(w))
		if err != nil {
			t.Fatal(err)
		}

		b, err := json.Marshal(spec.Components.Schemas[name])
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(a, b) {
			t.Errorf("components.schemas.%s differs from layout.schema.json:\n spec   %s\n schema %s", name, b, a)
		}
	}
}

// layoutComponent is a $def's name as its component: "cards_facts" as
// "LayoutCardsFacts".
func layoutComponent(def string) string {
	out := "Layout"
	for _, w := range strings.Split(def, "_") {
		out += strings.ToUpper(w[:1]) + w[1:]
	}

	return out
}

// openAPIRefs rewrites each "#/$defs/x" reference as the component's.
func openAPIRefs(node any) any {
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))

		for k, child := range v {
			if ref, ok := child.(string); ok && k == "$ref" {
				out[k] = "#/components/schemas/" + layoutComponent(strings.TrimPrefix(ref, "#/$defs/"))

				continue
			}

			out[k] = openAPIRefs(child)
		}

		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = openAPIRefs(child)
		}

		return out
	default:
		return node
	}
}
