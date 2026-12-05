// Package document is the read side of the docz core: it turns the files
// a docz repo holds into values.
//
// That covers docz documents themselves — parsing already-fetched bytes
// (ParseFrontmatter), reading and scanning files on disk
// (LoadFrontmatter, ScanDocuments), and the docz filename convention
// (IsDoczFile) — and the repo's changelog, which docz locates via
// config.ChangelogConfig and parses with ParseChangelog (DESIGN-0010).
//
// The write side — creating documents and mutating frontmatter status in
// place — lives in the sibling docwrite package (DESIGN-0007, revised by
// ADR-0001).
package document

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/config"
)

// Frontmatter holds the YAML frontmatter metadata from a document file.
//
// Status is the typed config.Status wrapper (DESIGN-0004 §F) so a
// mistaken assignment from a generic string field (e.g. Title) is a
// compile error rather than a silent mis-classification at list/index
// time. yaml/v3 unmarshals the string scalar into the typed field
// without a custom UnmarshalYAML.
type Frontmatter struct {
	ID      string        `yaml:"id"`
	Title   string        `yaml:"title"`
	Status  config.Status `yaml:"status"`
	Author  string        `yaml:"author"`
	Created string        `yaml:"created"`

	// Schema names the marker skeleton this document claims to follow
	// (DESIGN-0015 §3). Empty — the common case, and what every built-in
	// template ships — means the document's own type name, so a document
	// validates against the baked-in schema without carrying a line for
	// it. This package only round-trips the field: resolving the name to
	// a skeleton, and judging whether the name is well-formed, belong to
	// the validate layer.
	Schema string `yaml:"schema,omitempty"`
}

// ErrNoFrontmatter is returned when a file has no YAML frontmatter delimiters.
var ErrNoFrontmatter = errors.New("no YAML frontmatter found")

// ErrUnsupportedLineEndings reports a document that holds a carriage return
// which is not part of a CRLF line ending.
//
// docz reads CRLF and works in LF (DESIGN-0030 part 1, amending DESIGN-0005
// Decision 7): every entry point converts CRLF with [NormalizeLineEndings]
// first, every line number in the module counts by LF, and every writer
// returns LF. What is left to refuse is a lone CR, which neither docz nor
// git reads as the end of a line, and which a line-based splice would
// carry into the middle of one.
//
// It lives here, at the facts layer, because the failure is a fact about
// bytes rather than about writing them. docwrite.ErrUnsupportedLineEndings
// is this error, so a caller matching either with errors.Is matches both;
// a type package's Parse can reject CR without importing the write side,
// which rule R2 keeps it away from.
var ErrUnsupportedLineEndings = errors.New("unsupported line endings (want LF)")

// ParseFrontmatter extracts and parses YAML frontmatter from file content.
// Frontmatter must be delimited by "---" lines at the start of the file.
func ParseFrontmatter(content []byte) (Frontmatter, error) {
	var fm Frontmatter

	content = bytes.TrimLeft(content, "\n\r")
	if !bytes.HasPrefix(content, []byte("---")) {
		return fm, ErrNoFrontmatter
	}

	// Find the closing delimiter. The opening `---` must be followed by
	// a newline; accept either LF or CRLF so files authored on Windows
	// parse the same as LF-only files. The closing `\n---` lookup below
	// already tolerates CRLF because the trailing `\r` lands on the
	// preceding line.
	rest := content[3:]
	rest = bytes.TrimLeft(rest, " \t")
	switch {
	case len(rest) >= 2 && rest[0] == '\r' && rest[1] == '\n':
		rest = rest[2:]
	case len(rest) >= 1 && rest[0] == '\n':
		rest = rest[1:]
	default:
		return fm, ErrNoFrontmatter
	}

	yamlBlock, _, found := bytes.Cut(rest, []byte("\n---"))
	if !found {
		return fm, errors.New("unterminated YAML frontmatter: missing closing ---")
	}
	if err := yaml.Unmarshal(yamlBlock, &fm); err != nil {
		return fm, fmt.Errorf("parsing YAML frontmatter: %w", err)
	}

	return fm, nil
}

// LoadFrontmatter reads path and parses its YAML frontmatter. The file's
// bytes are returned alongside the parsed Frontmatter so callers that also
// want the body (e.g. ScanDocuments) get both in one call.
//
// The content is the file's with CRLF line endings converted to LF
// ([NormalizeLineEndings]), so a file checked out by Git for Windows comes
// back as the bytes git stores and every caller below works in LF
// (DESIGN-0030 part 1). An LF file comes back byte for byte.
//
// Contract:
//   - Returns (fm, content, nil) when the file is readable and contains
//     valid frontmatter.
//   - Returns (zero Frontmatter, content, ErrNoFrontmatter) when the
//     file is readable but has no frontmatter delimiters. Callers that
//     can derive metadata another way (filename, first H1) should use
//     errors.Is(err, ErrNoFrontmatter) and fall back; this is not a
//     fatal failure.
//   - All other returns are fatal read or parse errors.
func LoadFrontmatter(path string) (Frontmatter, []byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Frontmatter{}, nil, fmt.Errorf("reading %s: %w", path, err)
	}

	content = NormalizeLineEndings(content)

	fm, err := ParseFrontmatter(content)
	if err != nil {
		return Frontmatter{}, content, err
	}
	return fm, content, nil
}
