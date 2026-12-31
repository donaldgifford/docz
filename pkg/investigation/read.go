package investigation

import (
	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// schemaName is the built-in schema Read checks against when its options
// name none: the marker skeleton docz embeds for the type.
const schemaName = "investigation"

// ReadOptions is what Read needs beyond the document: the schema, the
// type's configuration, the filename, and the ToC threshold. The zero
// value reads against the built-in schema.
type ReadOptions = validate.ReadOptions

// Read parses a document once and returns its model with everything wrong
// with it: the general findings, the frontmatter's, and the ones only the
// typed model can see, which is what validate.Document and Validate report
// between them, in document order.
//
// It is lenient. A document Parse rejects comes back as a zero Doc and the
// findings that say why, so a caller draws what it can and reports the
// rest; no error is returned.
//
//nolint:gocritic // ReadOptions by value, as validate.Options is.
func Read(content []byte, opts ReadOptions) (Doc, []finding.Finding) {
	content = docfile.NormalizeLineEndings(content)

	parsed, err := Parse(content)
	found := validate.Compose(content, schemaName, headings, opts, typeFindings(content, &parsed, err))

	if err != nil {
		return Doc{}, found
	}

	return parsed, found
}
