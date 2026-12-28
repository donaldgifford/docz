package store

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestClip(t *testing.T) {
	t.Parallel()

	if got := clip("short"); got != "short" {
		t.Errorf("clip(short) = %q", got)
	}
	for _, lead := range []string{"", "a", "ab"} { // moves the cut across a character
		got := clip(lead + strings.Repeat("界", maxMessage))
		if len(got) > maxMessage || !utf8.ValidString(got) || !strings.HasSuffix(got, "…") {
			t.Errorf("clip(%d bytes before) = %d bytes, valid %v", len(lead), len(got), utf8.ValidString(got))
		}
	}
}
