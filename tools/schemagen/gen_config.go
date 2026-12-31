package main

import (
	"fmt"
	"strconv"
)

// configSchemaID is the $id of the configuration file's JSON Schema, less
// the version that ends it.
const configSchemaID = "https://github.com/donaldgifford/docz/schemas/docz-config/v"

// The JSON Schema words the file is written with.
const (
	jsType        = "type"
	jsObject      = "object"
	jsString      = "string"
	jsAdditional  = "additionalProperties"
	jsDescription = "description"
)

// genConfigSchema writes a JSON Schema for the configuration file: every
// key the config block declares, closed at every level, with the keys a
// file must always write as required. A schema set with no config block,
// or one that names no file, writes none.
func genConfigSchema(schema *Schema, files Files) error {
	cfg := schema.Config
	if cfg == nil || cfg.JSONSchema == "" {
		return nil
	}

	version := 1
	if schema.Core != nil && schema.Core.Version > 0 {
		version = schema.Core.Version
	}

	doc := keysSchema(cfg.Keys)
	doc["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	doc["$id"] = configSchemaID + strconv.Itoa(version)
	doc["title"] = ".docz.yaml"
	doc[jsDescription] = fmt.Sprintf(
		"The configuration file of a docz repository, at schema version %d. "+
			"Generated from the schema files; do not edit.", version)

	return addJSON(files, cfg.JSONSchema, doc)
}

// keysSchema is the closed object schema that holds the given keys.
func keysSchema(keys []Key) map[string]any {
	props := make(map[string]any, len(keys))

	var required []string

	for i := range keys {
		props[keys[i].Name] = keySchema(&keys[i])

		if keys[i].Required == requiredAlways {
			required = append(required, keys[i].Name)
		}
	}

	out := map[string]any{
		jsType:       jsObject,
		"properties": props,
		jsAdditional: false,
	}

	if len(required) > 0 {
		out["required"] = required
	}

	return out
}

// keySchema is one key's schema, by its type.
func keySchema(key *Key) map[string]any {
	var out map[string]any

	switch key.Type {
	case keyBool:
		out = map[string]any{jsType: "boolean"}
	case keyInt:
		out = map[string]any{jsType: "integer"}
	case keyStrings:
		out = map[string]any{jsType: "array", "items": map[string]any{jsType: jsString}}
	case keyStringMap:
		out = map[string]any{jsType: jsObject, jsAdditional: map[string]any{jsType: jsString}}
	case keyObject:
		out = keysSchema(key.Keys)
	case keyMap:
		out = map[string]any{jsType: jsObject, jsAdditional: keysSchema(key.Keys)}
	default:
		out = map[string]any{jsType: jsString}
	}

	if key.Summary != "" {
		out[jsDescription] = key.Summary
	}

	return out
}
