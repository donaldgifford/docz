// Package schema holds docz's document schema as JSON: what each type's
// documents carry, and every rule a check can report.
//
// The files are generated from the HCL under schema/ at the repository
// root by tools/schemagen and are never edited by hand. core.json is what
// belongs to no type (the marker prefix, the frontmatter keys, the readers,
// and the core rules), and there is one file per document type (its
// statuses, its regions, the marker skeleton they imply, and its rules).
// Their shape is governed by schema.schema.json, which is closed.
package schema

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed *.json
var files embed.FS

// The embedded files.
const (
	// ShapeVersion is the major version of the files' own shape, the one
	// schema.schema.json's $id names. It is not the schema set's version.
	ShapeVersion = 1

	coreFile   = "core.json"
	shapeFile  = "schema.schema.json"
	configFile = "docz-config.schema.json"
	jsonSuffix = ".json"
)

// Core returns core.json. The bytes are a fresh copy each call.
func Core() []byte {
	b, err := files.ReadFile(coreFile)
	if err != nil {
		// The file is embedded, so this is a build that lost it.
		panic(fmt.Sprintf("schema: %s is not embedded: %v", coreFile, err))
	}

	return b
}

// Shape returns schema.schema.json, the JSON Schema every other file in
// the package validates against.
func Shape() []byte {
	b, err := files.ReadFile(shapeFile)
	if err != nil {
		panic(fmt.Sprintf("schema: %s is not embedded: %v", shapeFile, err))
	}

	return b
}

// Config returns docz-config.schema.json, a JSON Schema for .docz.yaml:
// every key the file may hold, closed at every level. It is generated from
// schema/config.hcl. The bytes are a fresh copy each call.
func Config() []byte {
	b, err := files.ReadFile(configFile)
	if err != nil {
		panic(fmt.Sprintf("schema: %s is not embedded: %v", configFile, err))
	}

	return b
}

// Version returns the schema set's version, which every file carries.
func Version() int {
	var core struct {
		SchemaVersion int `json:"schema_set_version"`
	}

	if err := json.Unmarshal(Core(), &core); err != nil {
		panic(fmt.Sprintf("schema: %s is not JSON: %v", coreFile, err))
	}

	return core.SchemaVersion
}

// Names returns the document types that have a schema, in the order
// core.json lists them.
func Names() []string {
	var core struct {
		Types []string `json:"types"`
	}

	if err := json.Unmarshal(Core(), &core); err != nil {
		panic(fmt.Sprintf("schema: %s is not JSON: %v", coreFile, err))
	}

	return core.Types
}

// Type returns the named type's schema, such as "impl". The bytes are a
// fresh copy each call.
func Type(name string) ([]byte, error) {
	for _, known := range Names() {
		if known == name {
			return files.ReadFile(name + jsonSuffix)
		}
	}

	return nil, fmt.Errorf("schema: no type %q", name)
}
