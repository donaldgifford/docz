package validate

import (
	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/doctemplate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// ReadOptions is what a type package's Read needs beyond the document. It
// is Options without the inference grammar, which the type package
// supplies. The zero value reads against the type's built-in schema, with
// no status, id, or filename check, since those need a repository's
// configuration.
type ReadOptions struct {
	// Schema is the set of regions the document must have. The zero Schema
	// means the built-in one for the type being read, the marker skeleton
	// docz embeds.
	Schema check.Schema

	// Type carries the statuses, id prefix, and id width to check the
	// frontmatter against. A zero TypeConfig skips each check it would
	// have driven.
	Type config.TypeConfig

	// Filename is the document's path, for the filename checks. Empty
	// skips them.
	Filename string

	// MinHeadings is the ToC threshold, the repository's toc.min_headings.
	MinHeadings int

	// SchemaVersion is the schema version the repository is held to, its
	// Config.EffectiveSchemaVersion. An error whose rule arrived later
	// comes back a warning (finding.Resolve). Zero lowers nothing: a
	// caller with no repository gets every rule at its own severity.
	SchemaVersion int
}

// Compose is the shared half of every type package's Read: the general
// and frontmatter findings for content, with the type's own findings
// added, in document order. schema names the built-in skeleton a zero
// ReadOptions.Schema stands for, and headings is the type's inference
// grammar. content is expected in LF, as Read has it after Parse.
//
// A type package calls it; a consumer calls that package's Read, or
// pkg/doccheck when it holds only the type's name.
//
//nolint:gocritic // ReadOptions by value, as Options is.
func Compose(
	content []byte, schema string, headings kinds.HeadingSpec, opts ReadOptions, typed []finding.Finding,
) []finding.Finding {
	required := opts.Schema
	if len(required.Regions) == 0 {
		// An embedded skeleton is there for every built-in type; a name
		// with none reads against the zero Schema, which requires nothing.
		if skeleton, err := doctemplate.EmbeddedSchema(schema); err == nil {
			required = check.SchemaFromMarkers(skeleton)
		}
	}

	found := Document(content, Options{
		Schema:      required,
		Type:        opts.Type,
		Filename:    opts.Filename,
		Headings:    headings,
		MinHeadings: opts.MinHeadings,
	})
	found = append(found, typed...)

	// The generic tier is sorted and the type tier is in rule order; the
	// stable sort is the one docz validate has always applied to the two
	// together.
	finding.Sort(found)

	if opts.SchemaVersion > 0 {
		finding.Resolve(found, opts.SchemaVersion)
	}

	return found
}
