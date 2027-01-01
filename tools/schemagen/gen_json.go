package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
)

// The JSON model: what the schema files say, in the shape a consumer that
// does not read HCL is given. Each file carries the schema set's version
// as schema_set_version; the version of the files' own shape is in the $id
// of the JSON Schema that governs them.

type jsonCore struct {
	SchemaVersion int          `json:"schema_set_version"`
	Kind          string       `json:"kind"`
	MarkerPrefix  string       `json:"marker_prefix"`
	TocMarker     string       `json:"toc_marker"`
	Types         []string     `json:"types"`
	Frontmatter   []jsonField  `json:"frontmatter"`
	Readers       []jsonReader `json:"readers"`
	Rules         []jsonRule   `json:"rules"`
}

type jsonType struct {
	SchemaVersion int          `json:"schema_set_version"`
	Kind          string       `json:"kind"`
	Name          string       `json:"name"`
	CodePrefix    string       `json:"code_prefix"`
	Statuses      []jsonStatus `json:"statuses"`
	Regions       []jsonRegion `json:"regions"`
	Skeleton      []string     `json:"skeleton"`
	Rules         []jsonRule   `json:"rules"`
}

type jsonField struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Summary  string `json:"summary"`
}

type jsonReader struct {
	Name    string   `json:"name"`
	Options []string `json:"options"`

	// Unread is the code of the reader's unread rule, and empty for a
	// reader that need not read.
	Unread string `json:"unread"`
}

type jsonStatus struct {
	Name     string `json:"name"`
	Finished bool   `json:"finished"`
}

type jsonHeading struct {
	Level  int    `json:"level"`
	Text   string `json:"text,omitempty"`
	Prefix string `json:"prefix,omitempty"`
}

type jsonRegion struct {
	Kind     string       `json:"kind"`
	Heading  jsonHeading  `json:"heading"`
	Reader   string       `json:"reader"`
	Columns  []string     `json:"columns,omitempty"`
	Fields   []string     `json:"fields,omitempty"`
	Required bool         `json:"required"`
	Repeat   bool         `json:"repeat"`
	Regions  []jsonRegion `json:"regions"`
}

type jsonRule struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Since    int    `json:"since"`
	Summary  string `json:"summary"`
	Fix      string `json:"fix"`
}

// The two values of a JSON file's kind.
const (
	jsonKindCore = "core"
	jsonKindType = "type"
)

// genJSON writes the schema model as JSON: core.json and one file per
// type, in the directory the core names. A core that names none writes
// none.
func genJSON(schema *Schema, files Files) error {
	core := schema.Core
	if core == nil || core.JSONDir == "" {
		return nil
	}

	readers, err := Readers()
	if err != nil {
		return err
	}

	out := jsonCore{
		SchemaVersion: core.Version,
		Kind:          jsonKindCore,
		MarkerPrefix:  core.MarkerPrefix,
		TocMarker:     core.TocMarker,
		Types:         make([]string, 0, len(schema.Types)),
		Frontmatter:   make([]jsonField, 0, len(core.Frontmatter)),
		Readers:       make([]jsonReader, 0, len(readers)),
		Rules:         jsonRules(core.Rules),
	}

	for _, f := range core.Frontmatter {
		out.Frontmatter = append(out.Frontmatter, jsonField{Name: f.Name, Required: f.Required, Summary: f.Summary})
	}

	for i := range readers {
		out.Readers = append(out.Readers, jsonReader{
			Name:    readers[i].Name,
			Options: orEmpty(readers[i].Options),
			Unread:  schema.unreadRule(readers[i].Name),
		})
	}

	for i := range schema.Types {
		t := &schema.Types[i]
		out.Types = append(out.Types, t.Name)

		typed := jsonType{
			SchemaVersion: core.Version,
			Kind:          jsonKindType,
			Name:          t.Name,
			CodePrefix:    t.Prefix(),
			Statuses:      make([]jsonStatus, 0, len(t.Statuses)),
			Regions:       jsonRegions(t.Regions),
			Skeleton:      skeletonLines(core, t),
			Rules:         jsonRules(t.Rules),
		}

		for _, s := range t.Statuses {
			typed.Statuses = append(typed.Statuses, jsonStatus(s))
		}

		if err := addJSON(files, path.Join(core.JSONDir, t.Name+".json"), typed); err != nil {
			return err
		}
	}

	return addJSON(files, path.Join(core.JSONDir, "core.json"), out)
}

func jsonRegions(regions []Region) []jsonRegion {
	out := make([]jsonRegion, 0, len(regions))

	for i := range regions {
		r := &regions[i]

		out = append(out, jsonRegion{
			Kind:     r.Kind,
			Heading:  jsonHeading{Level: r.Heading.Level, Text: r.Heading.Text, Prefix: r.Heading.Prefix},
			Reader:   r.ReaderName(),
			Columns:  r.Columns,
			Fields:   r.Fields,
			Required: r.Required,
			Repeat:   r.Repeat,
			Regions:  jsonRegions(r.Regions),
		})
	}

	return out
}

func jsonRules(rules []Rule) []jsonRule {
	out := make([]jsonRule, 0, len(rules))
	for i := range rules {
		r := &rules[i]
		out = append(out, jsonRule{Code: r.Code, Severity: r.Severity, Since: r.Since, Summary: r.Summary, Fix: r.Fix})
	}

	return out
}

// orEmpty returns a list that marshals as [] and never as null.
func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}

	return list
}

// addJSON marshals a value as indented JSON, without escaping the angle
// brackets a marker is written with, and adds it to the set.
func addJSON(files Files, name string, v any) error {
	var b bytes.Buffer

	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("marshal %s: %w", name, err)
	}

	files[name] = b.Bytes()

	return nil
}

// encodeJSON writes one value compactly, angle brackets unescaped, with no
// newline after it.
func encodeJSON(b *bytes.Buffer, v any) error {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(v); err != nil {
		return err
	}

	b.Truncate(b.Len() - 1)

	return nil
}
