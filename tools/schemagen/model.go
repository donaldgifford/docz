package main

// Schema is every schema file in a directory, merged: one core block and one
// type block per document type.
type Schema struct {
	Core  *Core  `hcl:"core,block"`
	Types []Type `hcl:"type,block"`
}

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

	Regions []Region `hcl:"region,block"`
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
