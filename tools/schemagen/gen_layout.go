package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// JSON Schema's keywords, as the layout generator writes them.
const (
	keyType        = "type"
	keyDescription = "description"
	keyRef         = "$ref"
	typeObject     = "object"
	typeArray      = "array"
)

// The lines a generated span of a hand-written file sits between. The
// generator replaces what is between them and nothing else.
const (
	layoutStart = "schemagen:layout:start"
	layoutEnd   = "schemagen:layout:end"
)

// omap is a JSON object with its keys in the order they were set, which is
// the order both outputs are written in.
type omap struct {
	keys []string
	vals map[string]any
}

func newOmap() *omap { return &omap{vals: make(map[string]any)} }

func (m *omap) set(key string, v any) *omap {
	if _, ok := m.vals[key]; !ok {
		m.keys = append(m.keys, key)
	}

	m.vals[key] = v

	return m
}

// node is the value as a YAML node, which the YAML encoder writes as it is
// and the JSON one walks.
func (m *omap) node(ref func(def string) string) *yaml.Node {
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}

	for _, key := range m.keys {
		out.Content = append(out.Content, scalar(key), valueNode(m.vals[key], key, ref))
	}

	return out
}

// scalar is a string node. A word YAML 1.1 reads as a boolean is quoted,
// since the encoder leaves it bare and not every reader of the document is
// a YAML 1.2 one.
func scalar(s string) *yaml.Node {
	out := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}

	switch strings.ToLower(s) {
	case "y", "n", "yes", "no", "on", "off":
		out.Style = yaml.SingleQuotedStyle
	}

	return out
}

func valueNode(v any, key string, ref func(def string) string) *yaml.Node {
	switch v := v.(type) {
	case *omap:
		return v.node(ref)
	case []string:
		out := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, s := range v {
			out.Content = append(out.Content, scalar(s))
		}

		return out
	case string:
		if key == keyRef {
			return scalar(ref(v))
		}

		return scalar(v)
	case int:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: fmt.Sprint(v)}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: fmt.Sprint(v)}
	default:
		panic(fmt.Sprintf("schemagen: no YAML for %T", v))
	}
}

// MarshalJSON writes the object with its keys in order.
func (m *omap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer

	b.WriteByte('{')

	for i, key := range m.keys {
		if i > 0 {
			b.WriteByte(',')
		}

		if err := encodeJSON(&b, key); err != nil {
			return nil, err
		}

		b.WriteByte(':')

		if err := encodeJSON(&b, m.vals[key]); err != nil {
			return nil, err
		}
	}

	b.WriteByte('}')

	return b.Bytes(), nil
}

// genLayout writes the layout model's JSON Schema: the top-level object and
// a definition per def block.
func genLayout(schema *Schema, files Files) error {
	l := schema.Layout
	if l == nil || l.JSONSchema == "" {
		return nil
	}

	if err := checkLayout(l); err != nil {
		return err
	}

	doc := newOmap().
		set("$schema", "https://json-schema.org/draft/2020-12/schema").
		set("$id", l.ID).
		set("$version", l.Version).
		set("title", l.Title)

	root := objectSchema(l.Description, l.Properties)
	for _, key := range root.keys {
		doc.set(key, root.vals[key])
	}

	defs := newOmap()
	for i := range l.Defs {
		defs.set(l.Defs[i].Name, objectSchema(l.Defs[i].Description, l.Defs[i].Properties))
	}

	doc.set("$defs", defs)

	// A reference in the JSON Schema is to a definition of the same file.
	jsonRefs(doc)

	return addJSON(files, l.JSONSchema, doc)
}

// checkLayout holds each reference to a def the layout declares.
func checkLayout(l *Layout) error {
	known := make(map[string]bool, len(l.Defs))

	for i := range l.Defs {
		if known[l.Defs[i].Name] {
			return fmt.Errorf("layout: def %q is declared twice", l.Defs[i].Name)
		}

		known[l.Defs[i].Name] = true
	}

	var walk func(where string, props []LayoutProp) error

	walk = func(where string, props []LayoutProp) error {
		for i := range props {
			p := &props[i]
			at := where + "." + p.Name

			if p.Ref != "" && !known[p.Ref] {
				return fmt.Errorf("layout: %s refers to %q, which no def declares", at, p.Ref)
			}

			if p.Type == "" && p.Ref == "" && len(p.Enum) == 0 && len(p.Properties) == 0 {
				return fmt.Errorf("layout: %s has no type, ref, enum, or property", at)
			}

			if err := walk(at, p.Properties); err != nil {
				return err
			}
		}

		return nil
	}

	if err := walk("layout", l.Properties); err != nil {
		return err
	}

	for i := range l.Defs {
		if err := walk(l.Defs[i].Name, l.Defs[i].Properties); err != nil {
			return err
		}
	}

	return nil
}

// objectSchema is a closed object: its description, the properties marked
// required, and each property's schema, in the order they are declared.
func objectSchema(description string, props []LayoutProp) *omap {
	out := newOmap()

	if description != "" {
		out.set(keyDescription, description)
	}

	out.set(keyType, typeObject).set("additionalProperties", false)

	var required []string

	properties := newOmap()

	for i := range props {
		if props[i].Required {
			required = append(required, props[i].Name)
		}

		properties.set(props[i].Name, propSchema(&props[i]))
	}

	if len(required) > 0 {
		out.set("required", required)
	}

	return out.set("properties", properties)
}

// propSchema is one property's schema. An array's description is the
// array's, and everything else a property says describes its items.
func propSchema(p *LayoutProp) *omap {
	if !p.Array {
		return valueSchema(p, p.Description)
	}

	out := newOmap().set(keyType, typeArray)
	if p.Description != "" {
		out.set(keyDescription, p.Description)
	}

	return out.set("items", valueSchema(p, ""))
}

func valueSchema(p *LayoutProp, description string) *omap {
	if len(p.Properties) > 0 {
		return objectSchema(description, p.Properties)
	}

	out := newOmap()

	if p.Type != "" {
		out.set(keyType, p.Type)
	}

	if p.Ref != "" {
		out.set(keyRef, p.Ref)
	}

	if p.Minimum != nil {
		out.set("minimum", *p.Minimum)
	}

	if p.Maximum != nil {
		out.set("maximum", *p.Maximum)
	}

	if p.Const != nil {
		out.set("const", *p.Const)
	}

	if description != "" {
		out.set(keyDescription, description)
	}

	if len(p.Enum) > 0 {
		out.set("enum", p.Enum)
	}

	return out
}

// jsonRefs rewrites each reference as one to the file's own definitions.
func jsonRefs(m *omap) {
	for _, key := range m.keys {
		switch v := m.vals[key].(type) {
		case *omap:
			jsonRefs(v)
		case string:
			if key == keyRef {
				m.vals[key] = "#/$defs/" + v
			}
		}
	}
}

// componentName is a def's name as an OpenAPI component: the prefix and
// each word capitalised, so "cards_facts" is "LayoutCardsFacts".
func componentName(prefix, def string) string {
	var b strings.Builder

	b.WriteString(prefix)

	for word := range strings.SplitSeq(def, "_") {
		if word != "" {
			b.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}

	return b.String()
}

// layoutComponents is the layout as OpenAPI component schemas: the
// top-level object under the root's name, then a component per def.
func layoutComponents(l *Layout) ([]byte, error) {
	ref := func(def string) string {
		return "#/components/schemas/" + componentName(l.OpenAPIPrefix, def)
	}

	doc := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	doc.Content = append(doc.Content,
		scalar(l.OpenAPIRoot), objectSchema(l.Description, l.Properties).node(ref))

	for i := range l.Defs {
		doc.Content = append(doc.Content,
			scalar(componentName(l.OpenAPIPrefix, l.Defs[i].Name)),
			objectSchema(l.Defs[i].Description, l.Defs[i].Properties).node(ref))
	}

	var b bytes.Buffer

	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)

	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("layout: marshal the components: %w", err)
	}

	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("layout: marshal the components: %w", err)
	}

	return b.Bytes(), nil
}

// Splice adds the outputs that are part of a hand-written file: the file as
// it is under root with its generated span replaced. It is the one step
// that reads a file, and it writes none.
func Splice(schema *Schema, root string, files Files) error {
	l := schema.Layout
	if l == nil || l.OpenAPI == "" {
		return nil
	}

	if l.OpenAPIRoot == "" || l.OpenAPIPrefix == "" {
		return errors.New("layout: openapi needs openapi_root and openapi_prefix")
	}

	if err := checkLayout(l); err != nil {
		return err
	}

	existing, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(l.OpenAPI)))
	if err != nil {
		return fmt.Errorf("layout: read %s: %w", l.OpenAPI, err)
	}

	components, err := layoutComponents(l)
	if err != nil {
		return err
	}

	spliced, err := spliceBetween(existing, components)
	if err != nil {
		return fmt.Errorf("layout: %s: %w", l.OpenAPI, err)
	}

	files[l.OpenAPI] = spliced

	return nil
}

// spliceBetween replaces the lines between the start and end markers with
// content, indented as the start marker is.
func spliceBetween(existing, content []byte) ([]byte, error) {
	lines := strings.SplitAfter(string(existing), "\n")
	start, end := -1, -1

	for i, line := range lines {
		switch {
		case strings.Contains(line, layoutStart) && start < 0:
			start = i
		case strings.Contains(line, layoutEnd) && start >= 0 && end < 0:
			end = i
		}
	}

	if start < 0 || end < 0 {
		return nil, fmt.Errorf("no %q line followed by a %q line", layoutStart, layoutEnd)
	}

	indent := lines[start][:len(lines[start])-len(strings.TrimLeft(lines[start], " "))]

	var b strings.Builder

	b.WriteString(strings.Join(lines[:start+1], ""))

	for line := range strings.SplitAfterSeq(string(content), "\n") {
		if strings.TrimSpace(line) != "" {
			b.WriteString(indent)
		}

		b.WriteString(line)
	}

	b.WriteString(strings.Join(lines[end:], ""))

	return []byte(b.String()), nil
}
