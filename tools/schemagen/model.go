package main

// Schema is every schema file in a directory, merged: one core block and one
// type block per document type.
type Schema struct {
	Core   *Core   `hcl:"core,block"`
	Config *Config `hcl:"config,block"`
	Types  []Type  `hcl:"type,block"`
	Layout *Layout `hcl:"layout,block"`
}

// Layout is a JSON model described once and written twice: as a JSON
// Schema of its own, and as component schemas inside an OpenAPI document.
type Layout struct {
	// JSONSchema is the file, relative to the root, that receives the JSON
	// Schema. Empty writes none.
	JSONSchema string `hcl:"json_schema,optional"`

	// OpenAPI is a hand-written OpenAPI document, relative to the root,
	// that holds the components between its two marker lines. Empty
	// splices none. OpenAPIRoot is the top-level object's component name
	// and OpenAPIPrefix what a def's name is appended to.
	OpenAPI       string `hcl:"openapi,optional"`
	OpenAPIRoot   string `hcl:"openapi_root,optional"`
	OpenAPIPrefix string `hcl:"openapi_prefix,optional"`

	// ID, Version, and Title are the JSON Schema's $id, $version, and
	// title; Description is the top-level object's.
	ID          string `hcl:"id"`
	Version     string `hcl:"version"`
	Title       string `hcl:"title"`
	Description string `hcl:"description,optional"`

	Properties []LayoutProp `hcl:"property,block"`
	Defs       []LayoutDef  `hcl:"def,block"`
}

// LayoutDef is one named object of the layout, which a property refers to.
type LayoutDef struct {
	Name        string       `hcl:"name,label"`
	Description string       `hcl:"description,optional"`
	Properties  []LayoutProp `hcl:"property,block"`
}

// LayoutProp is one property of an object.
type LayoutProp struct {
	Name string `hcl:"name,label"`

	// Type is the JSON type, and Ref the def the value is. A property
	// with nested properties is a closed object written in place.
	Type string `hcl:"type,optional"`
	Ref  string `hcl:"ref,optional"`

	// Array says the property is a list of what the rest describes.
	Array bool `hcl:"array,optional"`

	Description string   `hcl:"description,optional"`
	Minimum     *int     `hcl:"minimum,optional"`
	Maximum     *int     `hcl:"maximum,optional"`
	Const       *int     `hcl:"const,optional"`
	Enum        []string `hcl:"enum,optional"`

	// Required lists the property in its object's required.
	Required bool `hcl:"required,optional"`

	Properties []LayoutProp `hcl:"property,block"`
}

// Config is the schema of a configuration file: every key it may hold.
type Config struct {
	// Package is the directory, relative to the root, of the Go package
	// that receives the tree of known keys.
	Package string `hcl:"go_package,optional"`

	// JSONSchema is the file, relative to the root, that receives a JSON
	// Schema for the configuration file. Empty writes none.
	JSONSchema string `hcl:"json_schema,optional"`

	Keys []Key `hcl:"key,block"`
}

// Key is one key of a configuration file.
type Key struct {
	Name string `hcl:"name,label"`

	// Type is one of the key types below.
	Type string `hcl:"type"`

	// Required is empty for a key a file may leave out, "always" for one
	// every file must write, and "private" for one a private repository's
	// file must.
	Required string `hcl:"required,optional"`

	// Summary is one sentence saying what the key holds.
	Summary string `hcl:"summary,optional"`

	// Keys are the keys nested in an object, or in each entry of a map.
	Keys []Key `hcl:"key,block"`
}

// The types a key may have.
const (
	keyString    = "string"
	keyBool      = "bool"
	keyInt       = "int"
	keyStrings   = "strings"
	keyStringMap = "string_map"
	keyObject    = "object"
	keyMap       = "map"
)

// The values of a key's required attribute.
const (
	requiredAlways  = "always"
	requiredPrivate = "private"
)

// Core holds the rules that belong to no type, and says where the catalogue
// and the page of codes are written.
type Core struct {
	// Package is the directory, relative to the root, of the Go package
	// that receives the catalogue and the core rules' code constants.
	Package string `hcl:"go_package"`

	// Page is the markdown file, relative to the root, that lists every
	// code. Empty writes none.
	Page string `hcl:"page,optional"`

	// JSONDir is the directory, relative to the root, that receives the
	// schema model as JSON: core.json and one file per type. Empty writes
	// none.
	JSONDir string `hcl:"json_dir,optional"`

	// Module is the Go module path the packages are in, for the import
	// lines of the generated switch.
	Module string `hcl:"go_module,optional"`

	// SwitchPackage is the directory, relative to the root, of the Go
	// package that receives the switch from a type's name to its package.
	// Empty writes none.
	SwitchPackage string `hcl:"switch_package,optional"`

	// KindsPackage is the directory, relative to the root, of the Go
	// package that declares HeadingSpec, which a generated headings table
	// is written in.
	KindsPackage string `hcl:"kinds_package,optional"`

	// SkeletonDir is the directory, relative to the root, that receives
	// the marker skeleton of each type that asks for one, as <type>.md.
	SkeletonDir string `hcl:"skeleton_dir,optional"`

	// CheckPackage is the package the kind catalogue is generated into,
	// and OwnedKinds are the kinds no type declares that are in it all
	// the same: the spans the tool itself writes.
	CheckPackage string   `hcl:"check_package,optional"`
	OwnedKinds   []string `hcl:"owned_kinds,optional"`

	// GoImports are the packages a generated Doc and its switch may name.
	GoImports []GoImport `hcl:"go_import,block"`

	// ReaderGo is the Go reading of each reader a generated switch uses.
	ReaderGo []ReaderGo `hcl:"reader_go,block"`

	// Version is the schema set's version: the highest version any rule's
	// since may name.
	Version int `hcl:"version"`

	// MarkerPrefix is the word every region marker opens with.
	MarkerPrefix string `hcl:"marker_prefix,optional"`

	// TocMarker is the kind of the generated table of contents, whose
	// marker carries no prefix. Empty means a skeleton opens with none.
	TocMarker string `hcl:"toc_marker,optional"`

	// Frontmatter is the keys a document's frontmatter may carry.
	Frontmatter []Field `hcl:"frontmatter,block"`

	Rules []Rule `hcl:"rule,block"`
}

// Field is one frontmatter key.
type Field struct {
	Name string `hcl:"name,label"`

	// Required says the key's absence is a finding.
	Required bool `hcl:"required,optional"`

	// Summary is one sentence saying what the key holds.
	Summary string `hcl:"summary,optional"`

	// GoField is the field of a generated Doc that holds the key's value.
	// Empty gives the Doc no field for it.
	GoField string `hcl:"go_field,optional"`

	// GoType is that field's type. Empty is string.
	GoType string `hcl:"go_type,optional"`
}

// GoImport is a package a generated file may name: the name it is written
// by, and its directory relative to the root.
type GoImport struct {
	Name string `hcl:"name,label"`
	Path string `hcl:"path"`
}

// ReaderGo is how a reader's regions are read in generated Go: the type of
// the field a region fills, and the expression that reads it, written
// over body, the region's bytes, and r, the region.
type ReaderGo struct {
	Reader string `hcl:"reader,label"`
	Type   string `hcl:"type"`
	Read   string `hcl:"read"`
}

// Type is one document type: its statuses, its regions, and its rules.
type Type struct {
	Name string `hcl:"name,label"`

	// Package is the directory, relative to the root, of the type's Go
	// package, which receives its code constants.
	Package string `hcl:"go_package"`

	// CodePrefix is the first segment of every code the type owns. Empty
	// means the type's name.
	CodePrefix string `hcl:"code_prefix,optional"`

	// GenerateHeadings writes the type's kind constants and its headings
	// table into its package, as headings_gen.go.
	GenerateHeadings bool `hcl:"generate_headings,optional"`

	// GenerateSkeleton writes the type's marker skeleton into the core's
	// skeleton directory.
	GenerateSkeleton bool `hcl:"generate_skeleton,optional"`

	// GenerateDoc writes the type's Doc struct, the types it holds, and
	// the switch from a region's kind to the field it fills, as doc_gen.go.
	GenerateDoc bool `hcl:"generate_doc,optional"`

	// DocComment is the Doc struct's comment, less its opening words.
	DocComment string `hcl:"doc_comment,optional"`

	Statuses []Status `hcl:"status,block"`
	Regions  []Region `hcl:"region,block"`
	Rules    []Rule   `hcl:"rule,block"`
}

// Prefix returns the first segment of the type's codes.
func (t *Type) Prefix() string {
	if t.CodePrefix != "" {
		return t.CodePrefix
	}

	return t.Name
}

// Status is one value a document's status may take.
type Status struct {
	Name string `hcl:"name,label"`

	// Finished marks a status at which the document is done, the kind a
	// rule about leftover open questions reads.
	Finished bool `hcl:"finished,optional"`
}

// Region is one marked section of a document. A region nested in another
// has that one as its parent.
type Region struct {
	Kind    string   `hcl:"kind,label"`
	Heading *Heading `hcl:"heading,block"`

	// Reader names how the region's content is read. Empty is text.
	Reader string `hcl:"reader,optional"`

	// Columns are the table reader's option: the header cells the reader
	// needs, as the template writes them.
	Columns []string `hcl:"columns,optional"`

	// Fields are the field reader's option: the bold labels it reads.
	Fields []string `hcl:"fields,optional"`

	// Required says the type's skeleton carries the region, so a document
	// without it has a region.missing finding.
	Required bool `hcl:"required,optional"`

	// Repeat says a document, or the region's parent, may hold more than
	// one.
	Repeat bool `hcl:"repeat,optional"`

	// Field is the Go field the region fills, in the Doc or, for a nested
	// region, in its parent's struct. Empty means the region fills none.
	Field string `hcl:"field,optional"`

	// Doc is the field's comment.
	Doc string `hcl:"doc,optional"`

	// GoType is the field's type when the reader's own is not it.
	GoType string `hcl:"go_type,optional"`

	// Fill names a hand-written function, func(body []byte, r Region)
	// returning the field's type, that reads the region in place of its
	// reader's expression.
	Fill string `hcl:"fill,optional"`

	// Struct names a generated struct type the region's field is, holding
	// the fields of the regions nested in it. StructDoc is its comment.
	Struct    string `hcl:"struct,optional"`
	StructDoc string `hcl:"struct_doc,optional"`

	// Check names the function in the core's check package that holds the
	// region's content to its rule. Empty means the kind has none.
	Check string `hcl:"check,optional"`

	// Also are more fields the region fills beside Field, declared after
	// it: a label read out of the same bytes, or a value derived from
	// one. A region with any names FillDoc.
	Also []AlsoField `hcl:"also,block"`

	// FillDoc names a hand-written function, func(out *Doc, body []byte, r
	// Region), that sets every field the region fills, in place of a
	// reader's expression or Fill. It is how one region fills more than
	// one field.
	FillDoc string `hcl:"fill_doc,optional"`

	// Walked says the package's Parse fills the field itself, reading the
	// region with the ones around it (a phase with its tasks, a procedure
	// with its steps). The field is declared with GoType and the switch
	// has no case for the kind.
	Walked bool `hcl:"walked,optional"`

	Regions []Region `hcl:"region,block"`
}

// AlsoField is a field a region fills beside its own.
type AlsoField struct {
	Name string `hcl:"name,label"`
	Type string `hcl:"type"`
	Doc  string `hcl:"doc,optional"`
}

// Heading is how an unmarked document's region is found: a level, and the
// heading's whole text or its prefix.
type Heading struct {
	Level  int    `hcl:"level"`
	Text   string `hcl:"text,optional"`
	Prefix string `hcl:"prefix,optional"`
}

// Rule is one finding a check can report.
type Rule struct {
	Code string `hcl:"code,label"`

	// Severity is "error" or "warning".
	Severity string `hcl:"severity"`

	// Since is the schema version the rule arrived in.
	Since int `hcl:"since"`

	// Summary is one sentence saying what is wrong.
	Summary string `hcl:"summary"`

	// Fix is what the author does about it.
	Fix string `hcl:"fix"`

	// Unread names the reader this rule is the unread rule of: the finding
	// for a region with content that reader reads nothing from. Empty for
	// every other rule.
	Unread string `hcl:"unread,optional"`
}

// The two severities a rule may name.
const (
	severityError   = "error"
	severityWarning = "warning"
)
