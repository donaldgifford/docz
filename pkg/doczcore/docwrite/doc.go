// Package docwrite is the write side of the general tree, with a
// deliberately narrow surface: rewriting a frontmatter status value in
// place (SetStatus) and setting a checkbox task item's state (CheckTask,
// SetTaskState). It is not a general markdown or frontmatter editor.
// Creating a document from docz's templates is pkg/docz/doccreate
// (ADR-0006).
//
// The two mutators share a byte-preservation contract: they read the
// whole file, splice only the bytes that must change (the status value;
// the checkbox state byte), and write the result back, so the on-disk
// diff is a single line.
//
// Line endings are CRLF in, LF out (DESIGN-0030 part 1). Every entry point
// that takes a document converts CRLF to LF first with
// docfile.NormalizeLineEndings, works in LF, and returns LF, so a file
// checked out by Git for Windows is written back in LF the first time docz
// has a reason to write it, and never otherwise. A carriage return that ends
// no line is not converted: the mutators refuse it with
// docfile.ErrUnsupportedLineEndings, because a line-based splice would carry it
// into the middle of a line.
//
// The package depends on docfile for the line-ending rule and on docparse
// for the task-item shape, and on nothing of docz's own.
package docwrite
