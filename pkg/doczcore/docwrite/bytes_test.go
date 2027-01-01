package docwrite_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docwrite"
)

// The byte cores are what a consumer holding bytes it fetched calls, with no
// filesystem anywhere (DESIGN-0014 §2.7). The path-taking wrappers are read,
// core, write — and the existing golden files already cover those, running
// through the core unchanged. What is left to pin here is the core's own
// contract: the splice, the sentinels, and that the input is not modified.

const statusDoc = `---
id: RFC-0001
title: A document
status: Draft
author: Test
created: 2026-09-20
---

# RFC-0001: A document
`

func TestSetStatusBytes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		doc    string
		status string
		want   string
		old    string
		err    error
	}{
		{
			name:   "bare scalar",
			doc:    "---\nstatus: Draft\n---\n",
			status: "Accepted",
			want:   "---\nstatus: Accepted\n---\n",
			old:    "Draft",
		},
		{
			name:   "double-quoted value keeps its quotes",
			doc:    "---\nstatus: \"Draft\"\n---\n",
			status: "Accepted",
			want:   "---\nstatus: \"Accepted\"\n---\n",
			old:    "Draft",
		},
		{
			name:   "single-quoted value keeps its quotes",
			doc:    "---\nstatus: 'Draft'\n---\n",
			status: "Accepted",
			want:   "---\nstatus: 'Accepted'\n---\n",
			old:    "Draft",
		},
		{
			name:   "a trailing comment survives",
			doc:    "---\nstatus: Draft  # why\n---\n",
			status: "Accepted",
			want:   "---\nstatus: Accepted  # why\n---\n",
			old:    "Draft",
		},
		{
			name:   "unusual spacing survives",
			doc:    "---\nstatus:\t\tDraft\n---\n",
			status: "Accepted",
			want:   "---\nstatus:\t\tAccepted\n---\n",
			old:    "Draft",
		},
		{
			name:   "a status with spaces in it",
			doc:    "---\nstatus: In Review\n---\n",
			status: "Approved",
			want:   "---\nstatus: Approved\n---\n",
			old:    "In Review",
		},
		{
			name:   "an empty value is a value",
			doc:    "---\nstatus:\n---\n",
			status: "Draft",
			want:   "---\nstatus:Draft\n---\n",
			old:    "",
		},
		{
			name:   "the same value writes the same bytes",
			doc:    statusDoc,
			status: "Draft",
			want:   statusDoc,
			old:    "Draft",
		},
		{
			name:   "no frontmatter",
			doc:    "# A document\n\nstatus: Draft\n",
			status: "Accepted",
			err:    docfile.ErrNoFrontmatter,
		},
		{
			name:   "no status key",
			doc:    "---\nid: RFC-0001\n---\n",
			status: "Accepted",
			err:    docwrite.ErrStatusFieldMissing,
		},
		{
			name:   "a block scalar is refused",
			doc:    "---\nstatus: |\n  Draft\n---\n",
			status: "Accepted",
			err:    docwrite.ErrStatusFieldMissing,
		},
		{
			name:   "CRLF comes back as LF",
			doc:    "---\r\nstatus: Draft\r\n---\r\nbody\r\n",
			status: "Accepted",
			want:   "---\nstatus: Accepted\n---\nbody\n",
			old:    "Draft",
		},
		{
			name:   "a lone CR is refused",
			doc:    "---\nstatus: Draft\n---\nbo\rdy\n",
			status: "Accepted",
			err:    docfile.ErrUnsupportedLineEndings,
		},
		{
			name:   "a lone CR in a CRLF document is refused",
			doc:    "---\r\nstatus: Draft\r\n---\r\nbo\rdy\r\n",
			status: "Accepted",
			err:    docfile.ErrUnsupportedLineEndings,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, old, err := docwrite.SetStatusBytes([]byte(tt.doc), tt.status)

			if tt.err != nil {
				if !errors.Is(err, tt.err) {
					t.Fatalf("error = %v, want %v", err, tt.err)
				}

				if got != nil {
					t.Errorf("output = %q on error, want nil", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("SetStatusBytes: %v", err)
			}

			// The CRLF twin gives the LF document's output, byte for byte
			// (DESIGN-0030 part 1).
			twin := strings.ReplaceAll(strings.ReplaceAll(tt.doc, "\r\n", "\n"), "\n", "\r\n")

			gotTwin, oldTwin, err := docwrite.SetStatusBytes([]byte(twin), tt.status)
			if err != nil {
				t.Fatalf("SetStatusBytes(CRLF twin): %v", err)
			}

			if !bytes.Equal(gotTwin, got) || oldTwin != old {
				t.Errorf("SetStatusBytes(CRLF twin) = %q, %q; want the LF document's %q, %q",
					gotTwin, oldTwin, got, old)
			}

			if string(got) != tt.want {
				t.Errorf("output =\n%q\nwant\n%q", got, tt.want)
			}

			if old != tt.old {
				t.Errorf("old = %q, want %q", old, tt.old)
			}
		})
	}
}

// TestSetStatusBytes_DoesNotModifyItsInput is the contract that makes the core
// safe for a consumer that keeps the bytes it fetched.
func TestSetStatusBytes_DoesNotModifyItsInput(t *testing.T) {
	t.Parallel()

	in := []byte(statusDoc)

	if _, _, err := docwrite.SetStatusBytes(in, "Accepted"); err != nil {
		t.Fatalf("SetStatusBytes: %v", err)
	}

	if string(in) != statusDoc {
		t.Errorf("the input was modified:\n%q", in)
	}
}

const taskDoc = `# A plan

- [ ] first
- [x] second
- [ ] third
`

func TestSetTaskStateBytes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		doc     string
		line    int
		checked bool
		want    string
		err     error
	}{
		{
			name:    "check an unchecked task",
			doc:     taskDoc,
			line:    3,
			checked: true,
			want:    "# A plan\n\n- [x] first\n- [x] second\n- [ ] third\n",
		},
		{
			name:    "uncheck a checked task",
			doc:     taskDoc,
			line:    4,
			checked: false,
			want:    "# A plan\n\n- [ ] first\n- [ ] second\n- [ ] third\n",
		},
		{
			name:    "an indented nested task",
			doc:     "- [ ] parent\n  - [x] child\n",
			line:    2,
			checked: false,
			want:    "- [ ] parent\n  - [ ] child\n",
		},
		{
			name:    "a star bullet",
			doc:     "* [ ] starred\n",
			line:    1,
			checked: true,
			want:    "* [x] starred\n",
		},
		{
			name:    "an upper-case X is checked",
			doc:     "- [X] loud\n",
			line:    1,
			checked: false,
			want:    "- [ ] loud\n",
		},
		{
			// Written lower-case whatever it was, because that is what every
			// template and every document in the corpus writes.
			name:    "checking writes a lower-case x",
			doc:     "- [ ] quiet\n",
			line:    1,
			checked: true,
			want:    "- [x] quiet\n",
		},
		{
			name:    "already checked",
			doc:     taskDoc,
			line:    4,
			checked: true,
			err:     docwrite.ErrTaskAlreadyChecked,
		},
		{
			name:    "already unchecked",
			doc:     taskDoc,
			line:    3,
			checked: false,
			err:     docwrite.ErrTaskAlreadyUnchecked,
		},
		{
			name:    "not a task item",
			doc:     taskDoc,
			line:    1,
			checked: true,
			err:     docwrite.ErrNotTaskItem,
		},
		{
			name:    "line zero",
			doc:     taskDoc,
			line:    0,
			checked: true,
			err:     docwrite.ErrLineOutOfRange,
		},
		{
			name:    "past the end",
			doc:     taskDoc,
			line:    99,
			checked: true,
			err:     docwrite.ErrLineOutOfRange,
		},
		{
			name:    "CRLF comes back as LF",
			doc:     "- [ ] first\r\n- [ ] second\r\n",
			line:    2,
			checked: true,
			want:    "- [ ] first\n- [x] second\n",
		},
		{
			name:    "a lone CR is refused",
			doc:     "- [ ] first\rmore\n",
			line:    1,
			checked: true,
			err:     docfile.ErrUnsupportedLineEndings,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := docwrite.SetTaskStateBytes([]byte(tt.doc), tt.line, tt.checked)

			if tt.err != nil {
				if !errors.Is(err, tt.err) {
					t.Fatalf("error = %v, want %v", err, tt.err)
				}

				if got != nil {
					t.Errorf("output = %q on error, want nil", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("SetTaskStateBytes: %v", err)
			}

			// The CRLF twin gives the LF document's output, byte for byte, for
			// the same line number (DESIGN-0030 part 1).
			twin := strings.ReplaceAll(strings.ReplaceAll(tt.doc, "\r\n", "\n"), "\n", "\r\n")

			gotTwin, err := docwrite.SetTaskStateBytes([]byte(twin), tt.line, tt.checked)
			if err != nil {
				t.Fatalf("SetTaskStateBytes(CRLF twin): %v", err)
			}

			if !bytes.Equal(gotTwin, got) {
				t.Errorf("SetTaskStateBytes(CRLF twin) = %q, want the LF document's %q", gotTwin, got)
			}

			if string(got) != tt.want {
				t.Errorf("output =\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}

// TestSetTaskStateBytes_DoesNotModifyItsInput matters more here than for
// status: the splice is a single byte into an existing slice, so the obvious
// implementation would write straight through the caller's bytes.
func TestSetTaskStateBytes_DoesNotModifyItsInput(t *testing.T) {
	t.Parallel()

	in := []byte(taskDoc)

	if _, err := docwrite.SetTaskStateBytes(in, 3, true); err != nil {
		t.Fatalf("SetTaskStateBytes: %v", err)
	}

	if string(in) != taskDoc {
		t.Errorf("the input was modified:\n%q", in)
	}
}

// TestSetTaskState_RoundTrip pins that the two directions are inverses at the
// byte level, which is what makes a consumer able to undo a check without
// remembering what the line looked like.
func TestSetTaskState_RoundTrip(t *testing.T) {
	t.Parallel()

	checked, err := docwrite.SetTaskStateBytes([]byte(taskDoc), 3, true)
	if err != nil {
		t.Fatalf("checking: %v", err)
	}

	back, err := docwrite.SetTaskStateBytes(checked, 3, false)
	if err != nil {
		t.Fatalf("unchecking: %v", err)
	}

	if string(back) != taskDoc {
		t.Errorf("round trip gave\n%q\nwant\n%q", back, taskDoc)
	}
}

// TestCheckTaskIsSetTaskState pins that the older name still means the same
// thing, since IMPL-0011's callers use it.
func TestCheckTaskIsSetTaskState(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "plan.md")

	if err := os.WriteFile(path, []byte(taskDoc), docfile.FileMode); err != nil {
		t.Fatal(err)
	}

	if err := docwrite.CheckTask(path, 3); err != nil {
		t.Fatalf("CheckTask: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	want, err := docwrite.SetTaskStateBytes([]byte(taskDoc), 3, true)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, want) {
		t.Errorf("CheckTask wrote\n%q\nwant\n%q", got, want)
	}
}
