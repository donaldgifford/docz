package document

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
)

func TestParseFrontmatter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		content string
		want    Frontmatter
		wantErr bool
		errIs   error
	}{
		{
			name: "valid frontmatter",
			content: `---
id: RFC-0001
title: "Test RFC"
status: Draft
author: Test Author
created: "2026-02-22"
---

# Body content here
`,
			want: Frontmatter{
				ID:      "RFC-0001",
				Title:   "Test RFC",
				Status:  "Draft",
				Author:  "Test Author",
				Created: "2026-02-22",
			},
		},
		{
			name: "minimal frontmatter",
			content: `---
id: ADR-0001
title: "Minimal"
---

Body
`,
			want: Frontmatter{
				ID:    "ADR-0001",
				Title: "Minimal",
			},
		},
		{
			name:    "no frontmatter",
			content: "# Just a heading\n\nSome content.",
			wantErr: true,
			errIs:   docfile.ErrNoFrontmatter,
		},
		{
			name:    "empty content",
			content: "",
			wantErr: true,
			errIs:   docfile.ErrNoFrontmatter,
		},
		{
			name: "unclosed frontmatter",
			content: `---
id: RFC-0001
title: "Unclosed"
`,
			wantErr: true,
		},
		{
			name: "frontmatter with leading newlines",
			content: `

---
id: RFC-0001
title: "Leading newlines"
---
`,
			want: Frontmatter{
				ID:    "RFC-0001",
				Title: "Leading newlines",
			},
		},
		{
			// IMPL-0006 Phase 9: a docs file authored on Windows uses
			// CRLF line endings; ParseFrontmatter previously rejected
			// the opening `---\r\n`.
			name:    "frontmatter with CRLF line endings",
			content: "---\r\nid: RFC-0001\r\ntitle: \"CRLF\"\r\n---\r\n\r\nBody\r\n",
			want: Frontmatter{
				ID:    "RFC-0001",
				Title: "CRLF",
			},
		},
		{
			// Mixed line endings (LF for header, CRLF for body) must
			// still parse. The opening `---\n` already worked; pin it
			// alongside the CRLF case to lock the contract.
			name:    "frontmatter with mixed line endings",
			content: "---\nid: RFC-0001\ntitle: \"Mixed\"\n---\r\n\r\nBody\r\n",
			want: Frontmatter{
				ID:    "RFC-0001",
				Title: "Mixed",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseFrontmatter([]byte(tt.content))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errIs != nil && !errors.Is(err, tt.errIs) {
					t.Errorf("error = %v, want %v", err, tt.errIs)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != tt.want.ID {
				t.Errorf("ID = %q, want %q", got.ID, tt.want.ID)
			}
			if got.Title != tt.want.Title {
				t.Errorf("Title = %q, want %q", got.Title, tt.want.Title)
			}
			if got.Status != tt.want.Status {
				t.Errorf("Status = %q, want %q", got.Status, tt.want.Status)
			}
			if got.Author != tt.want.Author {
				t.Errorf("Author = %q, want %q", got.Author, tt.want.Author)
			}
			if got.Created != tt.want.Created {
				t.Errorf("Created = %q, want %q", got.Created, tt.want.Created)
			}
		})
	}
}

func TestLoadFrontmatter_Valid(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	content := []byte("---\nid: RFC-0001\ntitle: \"Hello\"\nstatus: Draft\nauthor: T\ncreated: 2026-01-01\n---\n# Body\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	fm, got, err := LoadFrontmatter(path)
	if err != nil {
		t.Fatalf("LoadFrontmatter() error: %v", err)
	}
	if fm.ID != "RFC-0001" || fm.Title != "Hello" {
		t.Errorf("frontmatter = %+v", fm)
	}
	if !bytes.Equal(got, content) {
		t.Errorf("returned bytes do not equal file content")
	}
}

// TestLoadFrontmatter_CRLFReturnsLF pins DESIGN-0030 part 1 at the read
// boundary: a CRLF file gives the frontmatter and the content of its LF
// twin, and the file on disk is left as it was.
func TestLoadFrontmatter_CRLFReturnsLF(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	lf := "---\nid: RFC-0001\ntitle: \"Hello\"\nstatus: Draft\nauthor: T\ncreated: 2026-01-01\n---\n# Body\n"
	crlf := []byte(strings.ReplaceAll(lf, "\n", "\r\n"))
	if err := os.WriteFile(path, crlf, 0o644); err != nil {
		t.Fatal(err)
	}

	fm, got, err := LoadFrontmatter(path)
	if err != nil {
		t.Fatalf("LoadFrontmatter() error: %v", err)
	}
	if fm.ID != "RFC-0001" || fm.Title != "Hello" || fm.Status != "Draft" {
		t.Errorf("frontmatter = %+v", fm)
	}
	if string(got) != lf {
		t.Errorf("LoadFrontmatter(CRLF file) content = %q, want %q", got, lf)
	}

	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(onDisk, crlf) {
		t.Error("LoadFrontmatter changed the file on disk")
	}
}

func TestLoadFrontmatter_NoFrontmatterReturnsSentinel(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	content := []byte("# Just a heading, no frontmatter\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	fm, got, err := LoadFrontmatter(path)
	if !errors.Is(err, docfile.ErrNoFrontmatter) {
		t.Fatalf("err = %v, want docfile.ErrNoFrontmatter wrapped", err)
	}
	if fm != (Frontmatter{}) {
		t.Errorf("expected zero Frontmatter, got %+v", fm)
	}
	if !bytes.Equal(got, content) {
		t.Errorf("bytes should still be returned on no-frontmatter so callers can fall back")
	}
}

func TestLoadFrontmatter_ReadError(t *testing.T) {
	t.Parallel()
	_, _, err := LoadFrontmatter("/definitely/does/not/exist/load-fm-test.md")
	if err == nil {
		t.Fatal("expected error for nonexistent file, got nil")
	}
	if errors.Is(err, docfile.ErrNoFrontmatter) {
		t.Errorf("read error should not be classified as docfile.ErrNoFrontmatter: %v", err)
	}
}

func TestLoadFrontmatter_ParseError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	// Frontmatter opens but never closes.
	content := []byte("---\nid: RFC-0001\nno closing delimiter\n# Body\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, err := LoadFrontmatter(path)
	if err == nil {
		t.Fatal("expected parse error for unterminated frontmatter, got nil")
	}
	if errors.Is(err, docfile.ErrNoFrontmatter) {
		t.Errorf("parse error should not be classified as docfile.ErrNoFrontmatter: %v", err)
	}
}

// TestFrontmatter_TypedStatus_YAMLRoundTrip pins the DESIGN-0004 §F
// revised-§3 contract: typed-string fields whose underlying kind is
// `string` round-trip through go.yaml.in/yaml/v3 with no custom
// UnmarshalYAML. A pre-typed-Status `.docz`-rendered document must
// still parse, and the parsed value must equal the original literal.
//
// Verifying both directions guards against future YAML library swaps
// that handle typed strings less gracefully.
func TestFrontmatter_TypedStatus_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	original := Frontmatter{
		ID:      "RFC-0042",
		Title:   "Phase 10 round-trip",
		Status:  config.Status("Accepted"),
		Author:  "Donald",
		Created: "2026-05-27",
	}

	encoded, err := yaml.Marshal(original)
	if err != nil {
		t.Fatalf("yaml.Marshal failed: %v", err)
	}
	// The on-disk representation must remain a bare scalar, not a
	// !!str-tagged value or struct-shaped node. Older docz versions
	// wrote plain `status: Accepted`; reading downstream tools must
	// keep working byte-for-byte.
	if !bytes.Contains(encoded, []byte("status: Accepted\n")) {
		t.Errorf("expected bare `status: Accepted` scalar, got %q", encoded)
	}

	var round Frontmatter
	if err := yaml.Unmarshal(encoded, &round); err != nil {
		t.Fatalf("yaml.Unmarshal failed: %v", err)
	}
	if round != original {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", round, original)
	}
}

// TestFrontmatter_TypedStatus_LegacyYAMLParses asserts that a
// frontmatter YAML block authored before typed strings existed (plain
// `status: Draft` with no quoting tricks) still unmarshals into the
// typed Status field. This is the back-compat half of the §F contract.
func TestFrontmatter_TypedStatus_LegacyYAMLParses(t *testing.T) {
	t.Parallel()
	legacy := []byte(`id: RFC-0001
title: "Legacy doc"
status: Draft
author: Old Tool
created: "2025-01-01"
`)
	var fm Frontmatter
	if err := yaml.Unmarshal(legacy, &fm); err != nil {
		t.Fatalf("legacy frontmatter failed to parse: %v", err)
	}
	if fm.Status != config.Status("Draft") {
		t.Errorf("Status = %q, want %q", fm.Status, "Draft")
	}
}

// TestFrontmatter_Schema covers the optional `schema:` field added in
// DESIGN-0015 §3: it round-trips through both read paths, an absent line
// leaves it empty rather than erroring, and `omitempty` keeps it off the
// wire for the common case so a re-marshalled document does not grow a
// line it did not have.
func TestFrontmatter_Schema(t *testing.T) {
	t.Parallel()

	t.Run("ParseFrontmatter reads the name", func(t *testing.T) {
		t.Parallel()

		fm, err := ParseFrontmatter([]byte(
			"---\nid: IMPL-0021\ntitle: T\nstatus: Draft\nschema: impl-strict\n---\nbody\n",
		))
		if err != nil {
			t.Fatalf("ParseFrontmatter failed: %v", err)
		}

		if fm.Schema != "impl-strict" {
			t.Errorf("Schema = %q, want %q", fm.Schema, "impl-strict")
		}
	})

	t.Run("an absent line is empty, not an error", func(t *testing.T) {
		t.Parallel()

		fm, err := ParseFrontmatter([]byte("---\nid: RFC-0001\nstatus: Draft\n---\nbody\n"))
		if err != nil {
			t.Fatalf("ParseFrontmatter failed: %v", err)
		}

		if fm.Schema != "" {
			t.Errorf("Schema = %q, want empty", fm.Schema)
		}
	})

	t.Run("LoadFrontmatter reads the name", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "doc.md")
		content := "---\nid: IMPL-0021\ntitle: T\nstatus: Draft\nschema: impl\n---\nbody\n"

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}

		fm, _, err := LoadFrontmatter(path)
		if err != nil {
			t.Fatalf("LoadFrontmatter failed: %v", err)
		}

		if fm.Schema != "impl" {
			t.Errorf("Schema = %q, want %q", fm.Schema, "impl")
		}
	})

	t.Run("marshal omits an empty name and keeps a set one", func(t *testing.T) {
		t.Parallel()

		empty, err := yaml.Marshal(Frontmatter{ID: "RFC-0001", Status: config.Status("Draft")})
		if err != nil {
			t.Fatalf("yaml.Marshal failed: %v", err)
		}

		if bytes.Contains(empty, []byte("schema:")) {
			t.Errorf("empty Schema was written to the wire: %q", empty)
		}

		set, err := yaml.Marshal(Frontmatter{ID: "IMPL-0021", Schema: "impl-strict"})
		if err != nil {
			t.Fatalf("yaml.Marshal failed: %v", err)
		}

		if !bytes.Contains(set, []byte("schema: impl-strict\n")) {
			t.Errorf("expected a bare `schema: impl-strict` scalar, got %q", set)
		}
	})
}
