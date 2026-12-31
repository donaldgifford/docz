// Package validate reports what is wrong with a docz document.
//
// It is the general tier plus docz's own: check.Document's region, marker,
// content, and ToC rules, and beside them the frontmatter rules that need
// docz's fields and a type's config (id, status, created, title, schema
// name, filename). Type-specific checks live in the type packages and see
// a document through their own Parse: three tiers composed by the caller,
// never dispatched by a registry (ADR-0002 Decision 4).
//
// Document never fails. A document with no frontmatter is a document with a
// finding, not an error return: a validator that refused to look at a
// broken document would be useless on exactly the documents that need it.
package validate

import (
	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// Options is what a caller tells Document about the document it is
// validating. Every field is optional, and an empty Options still yields a
// useful run: marker well-formedness, frontmatter shape, and the content
// rules of whatever kinds the document happens to carry.
type Options struct {
	// Schema is the set of regions the document must have, resolved by the
	// caller from the name in its frontmatter (DESIGN-0015 §3). The zero
	// Schema requires nothing, which makes the run well-formedness only,
	// what a document whose schema name resolves nowhere gets.
	Schema check.Schema

	// Type carries the statuses, id prefix, and id width to check
	// frontmatter against. A zero TypeConfig skips each check it would
	// have driven rather than inventing a default: docz cannot know what a
	// repo's statuses are.
	Type config.TypeConfig

	// Filename is the document's path, for the filename checks. Empty skips
	// them, which is what docz-api's no-checkout path needs: it has the
	// bytes and no file.
	Filename string

	// Headings enables inference for a document that carries no markers
	// (DESIGN-0015 §6). Empty disables it, and every unmarked section is
	// then region.missing.
	Headings kinds.HeadingSpec

	// MinHeadings is the ToC threshold, matching the repo's toc.min_headings.
	// Zero means the config default is not known, and toc.stale is then
	// checked only for a document whose ToC region already has entries.
	MinHeadings int
}

// Document runs the general checks and docz's frontmatter checks and
// returns the findings in document order, with the ones about the document
// as a whole first.
//
// CRLF line endings are read as LF before any check runs, so a document
// checked out by Git for Windows gets the findings of the one git stores,
// on the same lines (DESIGN-0030 part 1).
//
//nolint:gocritic // Options by value is the published signature (DESIGN-0015 §4).
func Document(content []byte, opts Options) []finding.Finding {
	content = docfile.NormalizeLineEndings(content)

	findings := check.Document(content, check.Options{
		Schema:      opts.Schema,
		Headings:    opts.Headings,
		MinHeadings: opts.MinHeadings,
	})
	findings = append(findings, checkFrontmatter(content, &opts)...)

	finding.Sort(findings)

	return findings
}
