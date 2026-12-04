package document_test

import (
	"bytes"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/document"
)

func TestNormalizeLineEndings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "LF only", in: "a\nb\n", want: "a\nb\n"},
		{name: "CRLF only", in: "a\r\nb\r\n", want: "a\nb\n"},
		{name: "mixed", in: "a\r\nb\nc\r\n", want: "a\nb\nc\n"},
		{name: "no final newline", in: "a\r\nb", want: "a\nb"},
		{name: "blank lines", in: "a\r\n\r\nb\r\n", want: "a\n\nb\n"},
		{name: "a lone CR is kept", in: "a\rb\n", want: "a\rb\n"},
		{name: "a lone CR beside a CRLF", in: "a\rb\r\nc", want: "a\rb\nc"},
		{name: "CR as the last byte", in: "a\nb\r", want: "a\nb\r"},
		{name: "CR CR LF is one line ending", in: "a\r\r\nb", want: "a\nb"},
		{name: "a CR run with no LF is kept", in: "a\r\rb\n", want: "a\r\rb\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := []byte(tt.in)
			got := document.NormalizeLineEndings(in)

			if string(got) != tt.want {
				t.Errorf("NormalizeLineEndings(%q) = %q, want %q", tt.in, got, tt.want)
			}

			if string(in) != tt.in {
				t.Errorf("NormalizeLineEndings(%q) modified its input: %q", tt.in, in)
			}
		})
	}
}

// TestNormalizeLineEndings_NilInput pins that nil stays nil: a caller that
// tells a missing file (nil) from an empty one may pass either through.
func TestNormalizeLineEndings_NilInput(t *testing.T) {
	t.Parallel()

	if got := document.NormalizeLineEndings(nil); got != nil {
		t.Errorf("NormalizeLineEndings(nil) = %q, want nil", got)
	}
}

// TestNormalizeLineEndings_LFReturnsInput pins the no-allocation path: an LF
// document comes back as the same slice, so normalising at every entry
// point costs an LF repository one scan and nothing else.
func TestNormalizeLineEndings_LFReturnsInput(t *testing.T) {
	t.Parallel()

	in := []byte("---\nid: RFC-0001\n---\n\n# Title\n")
	got := document.NormalizeLineEndings(in)

	if len(got) != len(in) || &got[0] != &in[0] {
		t.Error("NormalizeLineEndings(LF input) returned a different slice, want the input itself")
	}
}

func FuzzNormalizeLineEndings(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte("a\nb\n"))
	f.Add([]byte("a\r\nb\r\n"))
	f.Add([]byte("a\rb\r\r\n\r"))
	f.Add([]byte("---\r\nid: RFC-0001\r\n---\r\n\r\n# Title\r\n"))

	f.Fuzz(func(t *testing.T, in []byte) {
		orig := bytes.Clone(in)
		got := document.NormalizeLineEndings(in)

		if !bytes.Equal(in, orig) {
			t.Fatalf("input modified: %q, was %q", in, orig)
		}

		if bytes.Contains(got, []byte("\r\n")) {
			t.Fatalf("NormalizeLineEndings(%q) = %q, which still holds a CRLF", orig, got)
		}

		if g, w := bytes.Count(got, []byte("\n")), bytes.Count(orig, []byte("\n")); g != w {
			t.Fatalf("NormalizeLineEndings(%q) has %d LF, want %d", orig, g, w)
		}
	})
}
