// Package doccheck checks a document of any type by the type's name.
//
// Each built-in type has its own package, and a caller that knows the type
// at compile time calls that package's Read for the model and the findings
// together. A caller that holds only a name (docz validate walking a
// repository, a server ingesting one) calls Check, which is the one place
// that goes from a name to a type package. The switch behind it is
// generated from the schema files, so a type with a schema file is a type
// Check knows.
//
// Check returns findings and no model: a function returning any type's
// model would need an interface or an any, and the library has neither.
package doccheck

import (
	"slices"

	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// ReadOptions is what every type package's Read takes: the schema, the
// type's configuration, the filename, and the ToC threshold.
type ReadOptions = validate.ReadOptions

// Options is what Check needs beyond the name and the document.
type Options struct {
	ReadOptions

	// TypeTierOnly leaves out the general and frontmatter findings and
	// returns only the ones the type's own rules report. It is for a
	// caller that has already run the general tier against a schema it
	// resolved itself, as repo.Validate has.
	TypeTierOnly bool
}

// Check returns every finding for a document of the named type: the
// general findings, the frontmatter's, and the type's own, in document
// order. name is the schema the document names, or its type when it names
// none.
//
// A name that is no built-in type's is a custom type. It has no rules of
// its own, so it gets the general and frontmatter findings against the
// schema in opts, and nothing at all under TypeTierOnly.
//
//nolint:gocritic // Options by value, as validate.Options is.
func Check(name string, content []byte, opts Options) []finding.Finding {
	if opts.TypeTierOnly {
		found, _ := typeTier(name, content)

		if opts.SchemaVersion > 0 {
			finding.Resolve(found, opts.SchemaVersion)
		}

		return found
	}

	if found, ok := read(name, content, opts.ReadOptions); ok {
		return found
	}

	return validate.Compose(docfile.NormalizeLineEndings(content), name, nil, opts.ReadOptions, nil)
}

// Types returns the names Check has rules for, in name order. The slice is
// the caller's.
func Types() []string {
	return slices.Clone(typeNames)
}

// Known reports whether name is a type Check has rules for.
func Known(name string) bool {
	return slices.Contains(typeNames, name)
}
