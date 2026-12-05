package docwrite

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/config"
	"github.com/donaldgifford/docz/v2/pkg/doczcore/document"
)

// ErrStatusFieldMissing is returned by SetStatus when a file has valid
// frontmatter delimiters but no usable status: key — either the key is
// absent, or its value uses an unsupported YAML shape (block scalar,
// flow mapping/sequence, anchor, or alias) that the byte-level mutator
// deliberately refuses to rewrite.
var ErrStatusFieldMissing = errors.New("no status field in frontmatter")

// ErrUnsupportedLineEndings is returned by SetStatus and CheckTask when
// a file holds a carriage return that is not part of a CRLF line ending.
// CRLF is read: the mutators convert it to LF first and return the whole
// document in LF (DESIGN-0030 part 1, amending DESIGN-0005 Decision 7). A
// lone CR is not a line ending docz or git understands, and a line-based
// splice would carry it into the middle of a line, so it is refused.
//
// It is document.ErrUnsupportedLineEndings, not a second sentinel for the
// same failure: the refusal is a fact about the bytes, so it belongs at
// the facts layer where a reader can use it too. Matching either with
// errors.Is matches both, and the message is unchanged.
var ErrUnsupportedLineEndings = document.ErrUnsupportedLineEndings

// statusKeyRE matches a frontmatter status line anchored at column 0,
// consuming the `status:` key and the spacing that precedes the value.
// The value itself and any trailing inline comment are parsed by hand in
// parseStatusValue rather than captured here: a single mega-regex cannot
// both recognize the three YAML scalar shapes (bare, "double", 'single')
// and cleanly separate a bare value from a trailing `# comment` without
// over-capturing, and the byte-preservation contract (DESIGN-0005
// §Frontmatter mutation) requires that separation to be exact.
var statusKeyRE = regexp.MustCompile(`^status:[ \t]*`)

// SetStatus rewrites the status: field in path's YAML frontmatter to
// newStatus and returns the old status it replaced. Only the value bytes
// change: the key token, the colon, the spacing, the quoting glyphs, any
// trailing comment, and every other line are preserved byte-for-byte, so
// the resulting diff is a single value substitution (DESIGN-0005
// §Frontmatter mutation).
//
// Errors:
//   - ErrNoFrontmatter if path has no leading --- block.
//   - ErrStatusFieldMissing if the block exists but has no usable
//     status: key.
//   - ErrUnsupportedLineEndings if the file holds a lone CR.
//   - os.ReadFile / os.WriteFile errors, wrapped with path.
//
// A CRLF file is written back in LF: the value changes, and every line
// ending with it. That is the one case where the diff is more than a line
// in the working tree, and under core.autocrlf it is still one line in
// what git stores.
//
// The helper always writes when it locates a status field; the cmd layer
// owns the current-vs-new short-circuit (DESIGN-0005 Decision 8). Calling
// SetStatus with the value a file already holds is a no-op at the byte
// level — it produces identical output.
func SetStatus(path, newStatus string) (oldStatus string, err error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}

	out, oldStatus, err := SetStatusBytes(content, newStatus)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}

	if err := os.WriteFile(path, out, config.FileMode); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}

	return oldStatus, nil
}

// SetStatusBytes is SetStatus without the filesystem: it returns the rewritten
// document and the status it replaced, and never reads or writes a file.
//
// This is the byte core (DESIGN-0014 §2.7). docz-api holds a document it
// fetched over the GitHub API and has nowhere to put a temporary file; the
// path-taking wrapper above is read, core, write. Every byte-preservation
// guarantee in SetStatus's documentation is this function's, since it is the
// one that does the splicing.
//
// CRLF line endings are converted to LF first (document.NormalizeLineEndings),
// so the result is the whole document in LF and equals what the LF document
// would have given, byte for byte.
//
// The input is not modified. Errors are bare sentinels, with no path in them:
// the caller knows where its bytes came from, and the wrapper adds the path it
// read.
func SetStatusBytes(doc []byte, newStatus string) (out []byte, oldStatus string, err error) {
	// CRLF in, LF out. A CR left after that ends no line, and the line scan
	// below would splice around it, so it is refused.
	doc = document.NormalizeLineEndings(doc)
	if bytes.IndexByte(doc, '\r') >= 0 {
		return nil, "", ErrUnsupportedLineEndings
	}

	start, end, oldStatus, err := findStatusValue(doc)
	if err != nil {
		return nil, "", err
	}

	out = make([]byte, 0, len(doc)-(end-start)+len(newStatus))
	out = append(out, doc[:start]...)
	out = append(out, newStatus...)
	out = append(out, doc[end:]...)

	return out, oldStatus, nil
}

// findStatusValue locates the byte range [start, end) of the status value
// inside content's YAML frontmatter and returns the current value. The
// returned offsets cover only the value bytes; surrounding quotes,
// spacing, and comments fall outside the range so the caller can splice a
// replacement in place.
func findStatusValue(content []byte) (start, end int, value string, err error) {
	blockStart, blockEnd, ok := frontmatterBounds(content)
	if !ok {
		return 0, 0, "", document.ErrNoFrontmatter
	}

	block := content[blockStart:blockEnd]
	for lineOff := 0; lineOff < len(block); {
		line, next := nextLine(block, lineOff)
		if loc := statusKeyRE.FindIndex(line); loc != nil {
			prefixLen := loc[1]
			valStart, valEnd, val, perr := parseStatusValue(line, prefixLen)
			if perr != nil {
				return 0, 0, "", perr
			}
			abs := blockStart + lineOff
			return abs + valStart, abs + valEnd, val, nil
		}
		lineOff = next
	}

	return 0, 0, "", ErrStatusFieldMissing
}

// frontmatterBounds returns the byte offsets bracketing the YAML body of
// content's frontmatter: blockStart points just past the opening "---\n"
// and blockEnd points at the newline preceding the closing "---". A
// single leading blank line is tolerated (IMPL-0011 Phase 1: "line 0 or
// 1"). ok is false when no well-formed --- block is present.
func frontmatterBounds(content []byte) (blockStart, blockEnd int, ok bool) {
	offset := 0
	if len(content) > 0 && content[0] == '\n' {
		offset = 1
	}
	if !bytes.HasPrefix(content[offset:], []byte("---\n")) {
		return 0, 0, false
	}
	blockStart = offset + len("---\n")

	// The closing delimiter must be a full "---" line: a "\n---" run
	// followed by a newline or EOF. Requiring the line boundary stops a
	// body line like "---more" from being mistaken for the close.
	sub := content[blockStart:]
	for searchOff := 0; ; {
		rel := bytes.Index(sub[searchOff:], []byte("\n---"))
		if rel < 0 {
			return 0, 0, false
		}
		matchAt := searchOff + rel
		after := matchAt + len("\n---")
		if after == len(sub) || sub[after] == '\n' {
			return blockStart, blockStart + matchAt + 1, true
		}
		searchOff = matchAt + 1
	}
}

// nextLine returns the line of b starting at off (excluding its trailing
// newline) and the offset at which the following line begins. When b has
// no further newline, next equals len(b).
func nextLine(b []byte, off int) (line []byte, next int) {
	rel := bytes.IndexByte(b[off:], '\n')
	if rel < 0 {
		return b[off:], len(b)
	}
	return b[off : off+rel], off + rel + 1
}

// parseStatusValue splits the value out of a status line whose key and
// leading spacing occupy line[:prefixLen]. It returns the byte range of
// the value within the line and the value string, dispatching on the
// first value byte to recognize the three supported scalar shapes.
// Unsupported shapes (block scalars, flow collections, anchors, aliases)
// and unterminated quotes yield ErrStatusFieldMissing.
func parseStatusValue(line []byte, prefixLen int) (valStart, valEnd int, value string, err error) {
	rest := line[prefixLen:]
	if len(rest) == 0 {
		// `status:` with no value — an empty bare scalar.
		return prefixLen, prefixLen, "", nil
	}

	switch rest[0] {
	case '"':
		return quotedValue(rest, prefixLen, '"')
	case '\'':
		return quotedValue(rest, prefixLen, '\'')
	case '|', '>', '{', '[', '&', '*':
		return 0, 0, "", fmt.Errorf(
			"status value uses unsupported YAML shape %q: %w",
			string(rest[0]), ErrStatusFieldMissing,
		)
	default:
		n := bareValueLen(rest)
		return prefixLen, prefixLen + n, string(rest[:n]), nil
	}
}

// quotedValue extracts the value of a quoted scalar whose opening quote is
// rest[0]. prefixLen is the value region's offset within the source line.
// The returned range covers only the bytes between the quotes, leaving the
// glyphs in place for the caller to preserve.
func quotedValue(rest []byte, prefixLen int, quote byte) (valStart, valEnd int, value string, err error) {
	closeRel := bytes.IndexByte(rest[1:], quote)
	if closeRel < 0 {
		return 0, 0, "", fmt.Errorf(
			"unterminated %c-quoted status value: %w", quote, ErrStatusFieldMissing,
		)
	}
	valStart = prefixLen + 1
	valEnd = valStart + closeRel
	return valStart, valEnd, string(rest[1 : 1+closeRel]), nil
}

// bareValueLen returns the length of the bare scalar at the start of rest,
// stopping before an inline comment (a '#' preceded by whitespace) and
// trimming the whitespace that separates the value from that comment or
// the line end. rest is non-empty and rest[0] is not a quote or shape
// indicator.
func bareValueLen(rest []byte) int {
	if rest[0] == '#' {
		return 0
	}
	end := len(rest)
	for i := 1; i < len(rest); i++ {
		if rest[i] == '#' && (rest[i-1] == ' ' || rest[i-1] == '\t') {
			end = i
			break
		}
	}
	for end > 0 && (rest[end-1] == ' ' || rest[end-1] == '\t') {
		end--
	}
	return end
}
