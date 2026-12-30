package api

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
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

	want := layoutShapes(t, "DocumentLayout", layoutComponent)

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
		a, err := json.Marshal(rewriteRefs(w, func(def string) string {
			return "#/components/schemas/" + layoutComponent(def)
		}))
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

// rewriteRefs rewrites each "#/$defs/x" reference as to(x).
func rewriteRefs(node any, to func(def string) string) any {
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))

		for k, child := range v {
			if ref, ok := child.(string); ok && k == "$ref" {
				out[k] = to(strings.TrimPrefix(ref, "#/$defs/"))

				continue
			}

			out[k] = rewriteRefs(child, to)
		}

		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = rewriteRefs(child, to)
		}

		return out
	default:
		return node
	}
}

// layoutShapes is layout.schema.json as the named shapes a schema that
// carries a copy holds: the top-level object under top, and each $def
// under name(def).
func layoutShapes(t *testing.T, top string, name func(def string) string) map[string]any {
	t.Helper()

	var schema map[string]any
	if err := json.Unmarshal(LayoutSchema, &schema); err != nil {
		t.Fatal(err)
	}

	defs, ok := schema["$defs"].(map[string]any)
	if !ok {
		t.Fatal("layout.schema.json has no $defs")
	}

	root := map[string]any{}

	for k, v := range schema {
		switch k {
		case "$schema", "$id", "$version", "title", "$defs":
		default:
			root[k] = v
		}
	}

	out := map[string]any{top: root}
	for k, v := range defs {
		out[name(k)] = v
	}

	return out
}

// TestInspectLayoutSchemasMatch holds the copy of the layout's shapes in
// cli/inspect.schema.json, which a consumer compiles alone, to
// layout.schema.json: "layout" for the top-level object and "layout_x"
// for each $def.
func TestInspectLayoutSchemasMatch(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("cli", "inspect.schema.json"))
	if err != nil {
		t.Fatal(err)
	}

	var inspect struct {
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
		Defs       map[string]any `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &inspect); err != nil {
		t.Fatal(err)
	}

	name := func(def string) string { return "layout_" + def }
	want := layoutShapes(t, "layout", name)

	got := 0

	for k := range inspect.Defs {
		if k == "layout" || strings.HasPrefix(k, "layout_") {
			got++
		}
	}

	if got != len(want) {
		t.Errorf("inspect.schema.json has %d layout shapes, layout.schema.json %d", got, len(want))
	}

	for k, w := range want {
		a, err := json.Marshal(rewriteRefs(w, func(def string) string { return "#/$defs/" + name(def) }))
		if err != nil {
			t.Fatal(err)
		}

		b, err := json.Marshal(inspect.Defs[k])
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(a, b) {
			t.Errorf("$defs.%s differs from layout.schema.json:\n inspect %s\n layout  %s", k, b, a)
		}
	}

	if p, ok := inspect.Properties["layout"].(map[string]any); !ok || len(p) != 1 || p["$ref"] != "#/$defs/layout" {
		t.Errorf("properties.layout = %v", inspect.Properties["layout"])
	}

	// A docz older than the field writes none, and a document with no
	// frontmatter has no layout.
	if slices.Contains(inspect.Required, "layout") {
		t.Error("layout is required")
	}
}
