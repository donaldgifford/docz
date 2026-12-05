package validate

import "bytes"

// frontmatterLine is where a frontmatter finding points. Naming the line
// the block opens on rather than the key's own line is deliberate: the
// parsed value has no line, and pointing at the block is honest about that
// while still taking a reader to the right place.
const frontmatterLine = 1

// checkFile reports the byte-level findings, the ones that are about the
// file rather than the document in it.
//
// It runs after Document has converted CRLF to LF, so the carriage return it
// finds is one that ends no line: a lone CR, which neither docz nor git reads
// as a line ending. It is an error because docz will not write the file back:
// docwrite.SetStatus rejects it (DESIGN-0030 part 1, amending DESIGN-0005
// Decision 7), so a document with one cannot have its status set, its tasks
// checked, or its ToC spliced. Reporting it as a finding is how an author
// learns that before a write fails.
//
// The code keeps its name, file.crlf, from when it covered CRLF too:
// consumers filter on the code, and a CRLF file no longer gets it.
func checkFile(content []byte) []Finding {
	i := bytes.IndexByte(content, '\r')
	if i < 0 {
		return nil
	}

	return []Finding{{
		Code:     "file.crlf",
		Severity: Error,
		Line:     bytes.Count(content[:i], []byte("\n")) + 1,
		Detail: "file contains a bare carriage return, one that is not part " +
			"of a CRLF line ending; status, task, and ToC updates would be " +
			"refused until it is removed",
	}}
}
