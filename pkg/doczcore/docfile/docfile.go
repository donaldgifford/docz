// Package docfile holds what every reader and writer of a document's bytes
// shares before any markdown is read: the line-ending rule, the two errors
// about a file's shape, and the modes a file is written with.
//
// It imports nothing but the standard library, so the general tree
// (docparse, kinds, check, toc, docwrite) and docz's own packages can both
// stand on it (ADR-0006).
package docfile

import (
	"errors"
	"os"
)

// File and directory permissions used when a document is written to disk.
const (
	FileMode os.FileMode = 0o644
	DirMode  os.FileMode = 0o750
)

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
// It is one error for readers and writers alike, because the failure is a
// fact about bytes rather than about reading or writing them.
var ErrUnsupportedLineEndings = errors.New("unsupported line endings (want LF)")
