package document

import "bytes"

// NormalizeLineEndings returns b with every CRLF line ending replaced by LF.
//
// docz reads CRLF and works in LF (DESIGN-0030 part 1): every entry point
// that takes a document's bytes calls this first, so a document checked out
// by Git for Windows gives the same facts as the one git stores, and every
// line number counts the lines an editor shows. Converting removes bytes
// from a line and never a line, so no line number moves.
//
// A run of CRs before an LF goes with it, so the CR CR LF a file converted
// twice ends its lines with is one LF too and the result never holds a CRLF.
// A CR with no LF after its run is left in place. It is not a line ending
// docz or git understands, so the caller rejects it with
// [ErrUnsupportedLineEndings] as before.
//
// The input is never modified. b itself is returned when it holds no CR,
// which is the whole cost for an LF document; otherwise the result is a new
// slice.
func NormalizeLineEndings(b []byte) []byte {
	if bytes.IndexByte(b, '\r') < 0 {
		return b
	}

	out := make([]byte, 0, len(b))

	for i := 0; i < len(b); i++ {
		if b[i] != '\r' {
			out = append(out, b[i])

			continue
		}

		// Find the end of this run of CRs, and drop the run when an LF
		// follows it.
		end := i
		for end < len(b) && b[end] == '\r' {
			end++
		}

		if end == len(b) || b[end] != '\n' {
			out = append(out, b[i:end]...)
		}

		i = end - 1
	}

	return out
}
