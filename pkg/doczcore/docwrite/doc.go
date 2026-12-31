// Package docwrite is the write side of the docz core, with a
// deliberately narrow surface: creating documents from templates
// (Create), rewriting the frontmatter status value in place
// (SetStatus), and checking off a checkbox task item (CheckTask). It is
// not a general markdown or frontmatter editor — anything beyond these
// three operations is out of scope by design (ADR-0001, amending
// DESIGN-0007's read-only-public stance).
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
// has a reason to write it, and never otherwise. Create renders LF from a
// CRLF template override for the same reason. A carriage return that ends
// no line is not converted: the mutators refuse it with
// docfile.ErrUnsupportedLineEndings, because a line-based splice would carry it
// into the middle of a line.
//
// The package depends on its read-side siblings — document for
// frontmatter parsing and docparse for the task-item shape — and keeps
// the embedded template machinery private behind Create.
package docwrite
