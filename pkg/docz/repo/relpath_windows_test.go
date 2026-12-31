//go:build windows

package repo

import "testing"

// TestRelPath_BackslashedInput is the case only Windows can run: a path
// spelled with literal backslashes, the way the host's own APIs return one,
// comes back forward-slashed (DESIGN-0030 part 2). The portable cases build
// their inputs with filepath.Join and live in TestPathHelpers.
func TestRelPath_BackslashedInput(t *testing.T) {
	t.Parallel()

	r := coreRepo(t, `C:\repo`)

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "a document", path: `C:\repo\docs\rfc\0001-x.md`, want: "docs/rfc/0001-x.md"},
		{name: "mixed separators", path: `C:\repo\docs/rfc\0001-x.md`, want: "docs/rfc/0001-x.md"},
		{name: "a different case of the drive letter", path: `c:\repo\docs\rfc`, want: "docs/rfc"},
		{name: "outside the root", path: `C:\elsewhere\x.md`, want: `C:\elsewhere\x.md`},
		{name: "another drive", path: `D:\repo\docs\rfc\0001-x.md`, want: `D:\repo\docs\rfc\0001-x.md`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := r.RelPath(tt.path); got != tt.want {
				t.Errorf("RelPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
