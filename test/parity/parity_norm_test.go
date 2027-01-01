package parity

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRootNormalizer(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	n := RootNormalizer(root)

	if n.Name != "root" {
		t.Errorf("Name = %q, want root", n.Name)
	}

	in := "wrote " + filepath.Join(root, "docs", "rfc", "README.md")
	want := "wrote $ROOT/docs/rfc/README.md"

	if got := n.Apply(in); got != want {
		t.Errorf("Apply(%q) = %q, want %q", in, got, want)
	}
}

// On macOS a temporary directory is handed out under /var/folders while a
// process that resolves its working directory reports /private/var/folders.
// Output that mixes the two must still normalise to one token.
func TestRootNormalizer_ResolvedForm(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Skipf("EvalSymlinks: %v", err)
	}

	if resolved == root {
		t.Skip("no symlinked temp dir on this platform")
	}

	n := RootNormalizer(root)

	for _, form := range []string{root, resolved} {
		if got := n.Apply(form + "/docs"); got != "$ROOT/docs" {
			t.Errorf("Apply(%q) = %q, want $ROOT/docs", form+"/docs", got)
		}
	}
}

// TestFixturesCarryNoCurrentDate guards the one way a fixture can make this
// suite lie.
//
// The date normaliser rewrites today's date to $DATE on both sides, so a
// checked-in fixture file whose own content happens to be dated today is
// recorded one way on the day it was authored or captured and read another way
// on every later day. The failure surfaces as a size and digest mismatch on a
// file no case touched, which reads like a regression in whatever command the
// case ran — the investigation fixture carried such a date for exactly this
// reason, and it went unnoticed until the calendar moved.
//
// Fixture dates are data and belong in the past. Nothing here should ever need
// to be today, so this passes every day rather than only most of them.
func TestFixturesCarryNoCurrentDate(t *testing.T) {
	t.Parallel()

	// UTC, matching the zone the driver pins the child to and normalises in.
	today := time.Now().UTC().Format("2006-01-02")

	err := filepath.WalkDir("fixtures", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if strings.Contains(string(body), today) {
			t.Errorf("%s contains today's date (%s); fixture dates must be fixed and in the past", path, today)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walking fixtures: %v", err)
	}
}

func TestDateNormalizer(t *testing.T) {
	t.Parallel()

	n := DateNormalizer("2026-03-04")

	in := "created: 2026-03-04\nother: 2026-03-05\n"
	want := "created: $DATE\nother: 2026-03-05\n"

	if got := n.Apply(in); got != want {
		t.Errorf("Apply() = %q, want %q", got, want)
	}
}

func TestMarkerNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops a canonical pair",
			in:   "## Summary\n<!--docz:summary:start-->\nbody\n<!--docz:summary:end-->\n",
			want: "## Summary\nbody\n",
		},
		{
			name: "drops an indented marker",
			in:   "  <!--docz:tasks:start-->\n- [ ] a\n",
			want: "- [ ] a\n",
		},
		{
			name: "keeps a marker with text beside it",
			in:   "<!--docz:tasks:start--> trailing\n",
			want: "<!--docz:tasks:start--> trailing\n",
		},
		{
			name: "keeps the legacy toc pair",
			in:   "<!--toc:start-->\n- [A](#a)\n<!--toc:end-->\n",
			want: "<!--toc:start-->\n- [A](#a)\n<!--toc:end-->\n",
		},
		{
			name: "keeps a hyphenated kind out of other comments",
			in:   "<!-- markdownlint-disable-file MD025 -->\n<!--docz:file-changes:end-->\n",
			want: "<!-- markdownlint-disable-file MD025 -->\n",
		},
		{
			name: "leaves marker-free input untouched",
			in:   "plain\nbody\n",
			want: "plain\nbody\n",
		},
		// The template layout: sections separated by one blank line, every
		// marker on a line of its own. Dropping a marker between two blanks
		// has to take one of them, or v2 shows a double blank where v1.2.2
		// has one and every section break is a false difference.
		{
			name: "a marker between two blanks takes one with it",
			in:   "text\n\n<!--docz:summary:end-->\n\n## Next\n",
			want: "text\n\n## Next\n",
		},
		{
			name: "stacked closers collapse to one blank",
			in:   "-\n\n<!--docz:out-of-scope:end-->\n<!--docz:scope:end-->\n\n## Next\n",
			want: "-\n\n## Next\n",
		},
		{
			name: "an opener above a heading keeps the blank above it",
			in:   "text\n\n<!--docz:summary:start-->\n## Summary\n",
			want: "text\n\n## Summary\n",
		},
		{
			name: "a blank not next to a marker is untouched",
			in:   "a\n\n\nb\n<!--docz:x:start-->\n",
			want: "a\n\n\nb\n",
		},
	}

	n := MarkerNormalizer()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := n.Apply(tt.in); got != tt.want {
				t.Errorf("Apply(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalize_AppliesInOrder(t *testing.T) {
	t.Parallel()

	first := Normalizer{Name: "a", Apply: func(s string) string { return s + "1" }}
	second := Normalizer{Name: "b", Apply: func(s string) string { return s + "2" }}

	if got := Normalize("x", first, second); got != "x12" {
		t.Errorf("Normalize() = %q, want x12", got)
	}
}

func TestTree(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "b.md"), "bbb\n")
	writeFile(t, filepath.Join(dir, "docs", "a.md"), "a\n")
	writeFile(t, filepath.Join(dir, ".git", "HEAD"), "ref\n")

	files, err := Tree(dir)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}

	paths := make([]string, 0, len(files))
	for _, f := range files {
		paths = append(paths, f.Path)
	}

	want := []string{"b.md", "docs/a.md"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("paths = %v, want %v (.git must be skipped, order sorted)", paths, want)
	}

	if files[0].Size != 4 {
		t.Errorf("b.md size = %d, want 4", files[0].Size)
	}

	if files[0].Sum == "" || len(files[0].Sum) != 12 {
		t.Errorf("Sum = %q, want a 12-character digest", files[0].Sum)
	}
}

func TestChangedAndDeleted(t *testing.T) {
	t.Parallel()

	before := []File{
		{Path: "keep.md", Size: 2, Body: "a\n", Sum: "aaa"},
		{Path: "gone.md", Size: 2, Body: "b\n", Sum: "bbb"},
	}
	after := []File{
		{Path: "keep.md", Size: 2, Body: "a\n", Sum: "aaa"},
		{Path: "new.md", Size: 2, Body: "c\n", Sum: "ccc"},
		{Path: "edited.md", Size: 2, Body: "d\n", Sum: "ddd"},
	}

	got := Changed(before, after)

	if len(got) != 3 {
		t.Fatalf("Changed returned %d entries, want 3", len(got))
	}

	if got[0].Body != "" {
		t.Errorf("unchanged file kept its body: %q", got[0].Body)
	}

	if got[1].Body != "c\n" || got[2].Body != "d\n" {
		t.Errorf("written files lost their bodies: %+v", got[1:])
	}

	gone := Deleted(before, after)
	if len(gone) != 1 || gone[0] != "gone.md" {
		t.Errorf("Deleted = %v, want [gone.md]", gone)
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()

	r := Result{
		Args:     []string{"create", "rfc", "A title"},
		ExitCode: 0,
		Stdout:   "Created $ROOT/docs/rfc/0003-a-title.md\n",
		Files: []File{
			{Path: "docs/rfc/0001-x.md", Size: 10, Sum: "aaaaaaaaaaaa"},
			{Path: "docs/rfc/0003-a-title.md", Size: 3, Sum: "bbbbbbbbbbbb", Body: "hi\n"},
		},
	}

	got := Format(&r, []string{"docs/rfc/old.md"})

	for _, want := range []string{
		"$ docz create rfc A title\n",
		"exit 0\n",
		"=== stdout\nCreated $ROOT/docs/rfc/0003-a-title.md\n",
		"=== stderr\n(empty)\n",
		"docs/rfc/0001-x.md (10 bytes, aaaaaaaaaaaa)\n",
		"docs/rfc/old.md (deleted)\n",
		"=== written docs/rfc/0003-a-title.md\nhi\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Format() missing %q\ngot:\n%s", want, got)
		}
	}

	if strings.Contains(got, "=== written docs/rfc/0001-x.md") {
		t.Error("Format() wrote a body for an unchanged file")
	}
}

func TestFormat_FlagsMissingTrailingNewline(t *testing.T) {
	t.Parallel()

	got := Format(&Result{Args: []string{"config"}, Stdout: "no newline"}, nil)

	if !strings.Contains(got, "\\ no trailing newline\n") {
		t.Errorf("Format() did not flag a missing trailing newline:\n%s", got)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}

	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// A gitlink is a file named .git holding an absolute host path that no
// normaliser would catch, so the name is skipped whether it is a file or a
// directory.
func TestTree_SkipsGitlinkFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".git"), "gitdir: /Users/someone/code/x/.git/modules/y\n")
	writeFile(t, filepath.Join(dir, "keep.md"), "a\n")

	files, err := Tree(dir)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}

	if len(files) != 1 || files[0].Path != "keep.md" {
		t.Errorf("Tree recorded %+v, want only keep.md", files)
	}
}

// A recorded size and digest describe the normalised body, so the number
// beside a body in a golden is one a reviewer can check against what they
// are reading.
func TestNormalizeFiles_RecomputesSizeAndSum(t *testing.T) {
	t.Parallel()

	raw := "## Summary\n\n<!--docz:summary:end-->\n\ntext\n"
	want := "## Summary\n\ntext\n"

	got := NormalizeFiles([]File{{Path: "a.md", Body: raw, Size: 99, Sum: "stale"}},
		MarkerNormalizer())

	if len(got) != 1 {
		t.Fatalf("NormalizeFiles returned %d files, want 1", len(got))
	}

	if got[0].Body != want {
		t.Errorf("Body = %q, want %q", got[0].Body, want)
	}

	if got[0].Size != int64(len(want)) {
		t.Errorf("Size = %d, want %d", got[0].Size, len(want))
	}

	sum := sha256.Sum256([]byte(want))
	if wantSum := hex.EncodeToString(sum[:])[:12]; got[0].Sum != wantSum {
		t.Errorf("Sum = %q, want %q", got[0].Sum, wantSum)
	}
}

// Both snapshots are normalised before Changed compares them, so a file the
// command did not touch is still recognised as unchanged and its body stays
// out of the golden.
func TestNormalizeFiles_KeepsChangedComparable(t *testing.T) {
	t.Parallel()

	norms := []Normalizer{MarkerNormalizer()}
	untouched := File{Path: "a.md", Body: "<!--docz:x:start-->\nsame\n", Size: 25, Sum: "raw"}

	before := NormalizeFiles([]File{untouched}, norms...)
	after := NormalizeFiles([]File{untouched}, norms...)

	changed := Changed(before, after)
	if len(changed) != 1 {
		t.Fatalf("Changed returned %d files, want 1", len(changed))
	}

	if changed[0].Body != "" {
		t.Errorf("an untouched file recorded a body: %q", changed[0].Body)
	}
}

// The plan normaliser is the fourth permitted delta (ADR-0003, IMPL-0018 Open
// Question 8) and the only one that runs on both sides of the comparison, so
// every rule needs a case for what it removes and a case for the near-miss it
// has to leave alone.
func TestPlanNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops the plan block under types",
			in: "types:\n  adr:\n    dir: adr\n" +
				"  plan:\n    dir: plan\n    id_prefix: PLAN\n" +
				"  rfc:\n    dir: rfc\n",
			want: "types:\n  adr:\n    dir: adr\n  rfc:\n    dir: rfc\n",
		},
		{
			name: "a blank line inside the block goes with it",
			// The rendered config separates type blocks with one blank line, so
			// keeping it would leave a double blank where v1.2.2 has one.
			in:   "types:\n  plan:\n    dir: plan\n\n  rfc:\n    dir: rfc\n",
			want: "types:\n  rfc:\n    dir: rfc\n",
		},
		{
			name: "drops the nav title entry",
			in: "  nav_titles:\n    impl: Implementation Plans\n" +
				"    plan: Plans\n    rfc: RFCs\n",
			want: "  nav_titles:\n    impl: Implementation Plans\n    rfc: RFCs\n",
		},
		{
			name: "keeps a label that merely contains the word",
			// impl's plural label is "Implementation Plans". A rule that matched
			// the word rather than the entry would delete a type still shipping.
			in:   "    impl: Implementation Plans\n",
			want: "    impl: Implementation Plans\n",
		},
		{
			name: "drops the non-built-in warning",
			in:   "=== stderr\nWarning: config declares non-built-in type \"plan\" (typo?)\n",
			want: "=== stderr\n(empty)\n",
		},
		{
			name: "keeps a warning about another type",
			in:   "Warning: config declares non-built-in type \"frameworks\" (typo?)\n",
			want: "Warning: config declares non-built-in type \"frameworks\" (typo?)\n",
		},
		{
			name: "drops the id-prefix hint from a field line",
			in:   "**Implements:** <!-- RFC-XXXX / DESIGN-XXXX / PLAN-XXXX -->\n",
			want: "**Implements:** <!-- RFC-XXXX / DESIGN-XXXX -->\n",
		},
		{
			name: "drops the hint from the middle of a list",
			in:   "**Triggered by:** <!-- RFC-XXXX / DESIGN-XXXX / PLAN-XXXX / issue #XXX -->\n",
			want: "**Triggered by:** <!-- RFC-XXXX / DESIGN-XXXX / issue #XXX -->\n",
		},
		{
			name: "drops the slash form",
			in:   "<!-- Link to the RFC/DESIGN/PLAN it implements. -->\n",
			want: "<!-- Link to the RFC/DESIGN it implements. -->\n",
		},
		{
			name: "keeps a heading that contains the word",
			// `## Testing Plan` is the reason the hint rules are substring
			// deletions of the id-prefix spellings and not a word match.
			in:   "## Testing Plan\n\n<!-- Links to related RFCs, ADRs, designs, plans, issues -->\n",
			want: "## Testing Plan\n\n<!-- Links to related RFCs, ADRs, designs, plans, issues -->\n",
		},
		{
			name: "drops the generated config preamble",
			in: "=== written .docz.yaml\n" +
				"# .docz.yaml -- configuration for the docz CLI.\n" +
				"#\n" +
				"#   entirely to keep all six built-in types (rfc, adr, design, impl, plan,\n" +
				"#   investigation).\n" +
				"\n" +
				"docs_dir: docs\n",
			want: "=== written .docz.yaml\ndocs_dir: docs\n",
		},
		{
			name: "keeps a comment that is not the preamble",
			in:   "docs_dir: docs\n# a comment somebody added\n",
			want: "docs_dir: docs\n# a comment somebody added\n",
		},
		{
			name: "leaves plan-free input untouched",
			in:   "=== stdout\ndocs_dir: docs\n\n=== files\ndocs/rfc/README.md (10 bytes, abc123)\n",
			want: "=== stdout\ndocs_dir: docs\n\n=== files\ndocs/rfc/README.md (10 bytes, abc123)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, PlanNormalizer()); got != tt.want {
				t.Errorf("PlanNormalizer()\ngot:  %q\nwant: %q", got, tt.want)
			}
		})
	}
}

// TestPlanNormalizer_NeutralisesRecordedBodies pins the rule that makes the
// two sides comparable at all: a file whose body the golden records loses its
// size and digest, and a file whose body it does not keeps both.
//
// The rule cannot depend on which side carried a trace, because the side that
// no longer carries one has no way to know a trace was there.
func TestPlanNormalizer_NeutralisesRecordedBodies(t *testing.T) {
	t.Parallel()

	in := "=== files\n" +
		"docs/impl/0001-a.md (2959 bytes, 4b2296e7028b)\n" +
		"docs/impl/README.md (1531 bytes, 7d206b655c6d)\n" +
		"\n=== written docs/impl/0001-a.md\n" +
		"**Implements:** <!-- RFC-XXXX / DESIGN-XXXX / PLAN-XXXX -->\n"

	want := "=== files\n" +
		"docs/impl/0001-a.md ($SIZE bytes, $SUM)\n" +
		"docs/impl/README.md (1531 bytes, 7d206b655c6d)\n" +
		"\n=== written docs/impl/0001-a.md\n" +
		"**Implements:** <!-- RFC-XXXX / DESIGN-XXXX -->\n"

	if got := Normalize(in, PlanNormalizer()); got != want {
		t.Errorf("PlanNormalizer()\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// TestPlanNormalizer_Idempotent pins that a second pass is a no-op, since the
// suite applies it to a golden that may already have been through it in a
// previous run's diff output.
func TestPlanNormalizer_Idempotent(t *testing.T) {
	t.Parallel()

	in := "types:\n  plan:\n    dir: plan\n\n  rfc:\n    dir: rfc\n" +
		"=== stderr\nWarning: config declares non-built-in type \"plan\" (typo?)\n"

	once := Normalize(in, PlanNormalizer())
	if twice := Normalize(once, PlanNormalizer()); twice != once {
		t.Errorf("a second pass changed the result\nonce:  %q\ntwice: %q", once, twice)
	}
}

// TestIndexPairNormalizer covers the fifth permitted delta: a v1 `init` golden
// carries the duplicate index marker pair of issue #99 and the v2 binary does
// not, so both sides are collapsed to one pair before comparison.
func TestIndexPairNormalizer(t *testing.T) {
	t.Parallel()

	const (
		begin = "<!-- BEGIN DOCZ AUTO-GENERATED -->"
		end   = "<!-- END DOCZ AUTO-GENERATED -->"
	)

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "collapses a duplicate empty pair",
			in:   "# Investigations\n\n" + begin + "\n" + end + "\n" + begin + "\n" + end + "\n",
			want: "# Investigations\n\n" + begin + "\n" + end + "\n",
		},
		{
			name: "collapses three pairs down to one",
			in:   begin + "\n" + end + "\n" + begin + "\n" + end + "\n" + begin + "\n" + end + "\n",
			want: begin + "\n" + end + "\n",
		},
		{
			name: "leaves a single pair alone",
			in:   "# RFCs\n\n" + begin + "\n" + end + "\n",
			want: "# RFCs\n\n" + begin + "\n" + end + "\n",
		},
		{
			// The whole point of requiring the pair to be empty: a spliced
			// table must still be compared line by line.
			name: "never collapses a pair with a table in it",
			in:   begin + "\n| ID |\n| -- |\n" + end + "\n" + begin + "\n" + end + "\n",
			want: begin + "\n| ID |\n| -- |\n" + end + "\n",
		},
		{
			name: "a blank line between pairs stops the collapse",
			in:   begin + "\n" + end + "\n\n" + begin + "\n" + end + "\n",
			want: begin + "\n" + end + "\n\n" + begin + "\n" + end + "\n",
		},
		{
			name: "input with no markers is untouched",
			in:   "$ docz list\nexit 0\n",
			want: "$ docz list\nexit 0\n",
		},
		{
			name: "a lone begin with no end is untouched",
			in:   begin + "\n" + end + "\n" + begin + "\n",
			want: begin + "\n" + end + "\n" + begin + "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, IndexPairNormalizer()); got != tt.want {
				t.Errorf("IndexPairNormalizer()\ngot:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// TestIndexPairNormalizer_Idempotent pins that a second pass is a no-op, the
// same contract the plan normaliser keeps.
func TestIndexPairNormalizer_Idempotent(t *testing.T) {
	t.Parallel()

	in := "# Investigations\n\n<!-- BEGIN DOCZ AUTO-GENERATED -->\n" +
		"<!-- END DOCZ AUTO-GENERATED -->\n<!-- BEGIN DOCZ AUTO-GENERATED -->\n" +
		"<!-- END DOCZ AUTO-GENERATED -->\n"

	once := Normalize(in, IndexPairNormalizer())
	if twice := Normalize(once, IndexPairNormalizer()); twice != once {
		t.Errorf("a second pass changed the result\nonce:  %q\ntwice: %q", once, twice)
	}
}

func TestRunbookNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops the runbook block under types, with its trailing blank",
			// runbook sorts last of the six, so its block sits between rfc's
			// and the next top-level key; dropping it with the blank after it
			// leaves exactly the one blank line v1.2.2 has there.
			in: "types:\n  rfc:\n    dir: rfc\n\n" +
				"  runbook:\n    enabled: false\n    dir: runbook\n\n" +
				"wiki:\n",
			want: "types:\n  rfc:\n    dir: rfc\n\nwiki:\n",
		},
		{
			name: "drops the nav title entry",
			in:   "  nav_titles:\n    rfc: RFCs\n    runbook: Runbooks\n",
			want: "  nav_titles:\n    rfc: RFCs\n",
		},
		{
			name: "keeps a custom label for the same key",
			// A repository that names its runbooks something else wrote that
			// itself; only the built-in default is the permitted delta.
			in:   "    runbook: Playbooks\n",
			want: "    runbook: Playbooks\n",
		},
		{
			name: "is a no-op on a v1.2.2 golden",
			in:   "types:\n  adr:\n    dir: adr\n  rfc:\n    dir: rfc\n",
			want: "types:\n  adr:\n    dir: adr\n  rfc:\n    dir: rfc\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, RunbookNormalizer()); got != tt.want {
				t.Errorf("RunbookNormalizer()\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestSyncNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops the generated block with its comments and blank",
			in: "api:\n  additional_docs:\n\n# Export targets.\n# Credentials.\n" +
				"sync:\n  confluence:\n    enabled: false\n    mermaid:\n      viewer: auto\n",
			want: "api:\n  additional_docs:\n",
		},
		{
			name: "drops a docz config block followed by another key",
			in:   "api:\n  enabled: false\nsync:\n  confluence:\n    enabled: false\nnext: 1\n",
			want: "api:\n  enabled: false\nnext: 1\n",
		},
		{
			name: "leaves an indented sync key alone",
			in:   "types:\n  sync:\n    dir: sync\n",
			want: "types:\n  sync:\n    dir: sync\n",
		},
		{
			name: "is a no-op on a v1.2.2 golden",
			in:   "api:\n  enabled: false\n",
			want: "api:\n  enabled: false\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, SyncNormalizer()); got != tt.want {
				t.Errorf("SyncNormalizer()\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestApplyLintRewrites(t *testing.T) {
	t.Parallel()

	rewrites := []lintRewrite{
		{Issue: "one line", V2: []string{"new"}, V1: []string{"old"}},
		{Issue: "added line", V2: []string{"added"}},
		{Issue: "wrapped line", V2: []string{"first half", "second half"}, V1: []string{"first half second half"}},
		{Issue: "file end", V2: []string{"last", ""}, V1: []string{"last", "", ""}, AtEOF: true},
	}

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "rewrites a whole line", in: "a\nnew\nb", want: "a\nold\nb"},
		{name: "rewrites adjacent repeats", in: "new\nnew\nnew", want: "old\nold\nold"},
		{name: "leaves a partial line alone", in: "a new line\nnewer", want: "a new line\nnewer"},
		{name: "drops an added line", in: "a\nadded\nb\n", want: "a\nb\n"},
		{name: "joins a wrapped line", in: "x\nfirst half\nsecond half\ny", want: "x\nfirst half second half\ny"},
		{name: "first and last lines", in: "new\nmid\nadded", want: "old\nmid"},
		{name: "adds the blank line at the end", in: "a\nlast\n", want: "a\nlast\n\n"},
		{name: "leaves a v1.2.2 ending alone", in: "a\nlast\n\n", want: "a\nlast\n\n"},
		{name: "leaves the same line mid-file alone", in: "last\nmore\n", want: "last\nmore\n"},
		{name: "v1.2.2 output is unchanged", in: "old\nfirst half second half\n", want: "old\nfirst half second half\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := applyLintRewrites(tt.in, rewrites); got != tt.want {
				t.Errorf("applyLintRewrites(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestLintRewritesNameAnIssue keeps the table a list of permitted deltas:
// every entry says which fix it belongs to.
func TestLintRewritesNameAnIssue(t *testing.T) {
	t.Parallel()

	for i, r := range lintRewrites {
		if !strings.HasPrefix(r.Issue, "#") || len(r.V2) == 0 {
			t.Errorf("lintRewrites[%d] = %+v: want an issue reference and at least one v2 line", i, r)
		}
	}
}

func TestEmptyIndexNormalizer(t *testing.T) {
	t.Parallel()

	const (
		begin = "<!-- BEGIN DOCZ AUTO-GENERATED -->"
		end   = "<!-- END DOCZ AUTO-GENERATED -->"
		table = "## All ADRs\n\n| ID | Title | Status | Date | Author | Link |\n|----|-------|--------|------|--------|------|\n"
		row   = "| ADR-0001 | A | Draft | 2026-03-04 | Me | [0001-a.md](0001-a.md) |\n"
	)

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "collapses an empty table", in: "# ADRs\n\n" + begin + "\n" + table + end + "\n", want: "# ADRs\n\n" + begin + "\n" + end + "\n"},
		{name: "keeps a table with rows", in: begin + "\n" + table + row + end + "\n", want: begin + "\n" + table + row + end + "\n"},
		{name: "keeps an empty pair", in: begin + "\n" + end + "\n", want: begin + "\n" + end + "\n"},
		{name: "keeps a table outside the region", in: table, want: table},
		{name: "unclosed region", in: begin + "\n" + table, want: begin + "\n" + table},
	}

	n := EmptyIndexNormalizer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := n.Apply(tt.in); got != tt.want {
				t.Errorf("Apply(%q) =\n%q\nwant\n%q", tt.in, got, tt.want)
			}
		})
	}
}

// TestAccessNormalizer covers the eighth permitted delta: the `access:` block
// v2 writes (DESIGN-0023) that v1.2.2 never did.
func TestAccessNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops the generated block with its comments and blank",
			in: "sync:\n  confluence:\n    enabled: false\n\n# Who may read this repository.\n# The write action is reserved.\n" +
				"access:\n  scopes:\n    - public:read\n",
			want: "sync:\n  confluence:\n    enabled: false\n",
		},
		{
			name: "drops a docz config block followed by another key",
			in:   "api:\n  enabled: false\naccess:\n  scopes:\n    - public:read\nnext: 1\n",
			want: "api:\n  enabled: false\nnext: 1\n",
		},
		{
			name: "leaves an indented access key alone",
			in:   "types:\n  access:\n    dir: access\n",
			want: "types:\n  access:\n    dir: access\n",
		},
		{
			name: "is a no-op on a v1.2.2 golden",
			in:   "api:\n  enabled: false\n",
			want: "api:\n  enabled: false\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, AccessNormalizer()); got != tt.want {
				t.Errorf("AccessNormalizer()\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// TestHTMLNormalizer covers the ninth permitted delta: the `html:` block
// v2 writes (IMPL-0030) that v1.2.2 never did.
func TestHTMLNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops the generated block with its comments and blank",
			in: "access:\n  scopes:\n    - public:read\n\n# The HTML docz writes.\n# docz-site is themed by its deployment.\n" +
				"html:\n  theme: paper\n",
			want: "access:\n  scopes:\n    - public:read\n",
		},
		{
			name: "drops a docz config block followed by another key",
			in:   "access:\n  scopes: []\nhtml:\n  theme: paper\nnext: 1\n",
			want: "access:\n  scopes: []\nnext: 1\n",
		},
		{
			name: "leaves an indented html key alone",
			in:   "types:\n  html:\n    dir: html\n",
			want: "types:\n  html:\n    dir: html\n",
		},
		{
			name: "is a no-op on a v1.2.2 golden",
			in:   "api:\n  enabled: false\n",
			want: "api:\n  enabled: false\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, HTMLNormalizer()); got != tt.want {
				t.Errorf("HTMLNormalizer()\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// TestSchemaVersionNormalizer covers the tenth permitted delta: the
// `schema_version:` line docz init writes and docz config prints.
func TestSchemaVersionNormalizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "drops the generated line with its comments and blank",
			in:   "html:\n  theme: paper\n\n# The version of docz's rules.\n# Raise it to adopt newer ones.\nschema_version: 1\n",
			want: "html:\n  theme: paper\n",
		},
		{
			name: "drops a docz config line followed by another key",
			in:   "html:\n  theme: paper\nschema_version: 2\nnext: 1\n",
			want: "html:\n  theme: paper\nnext: 1\n",
		},
		{
			name: "leaves an indented key alone",
			in:   "types:\n  rfc:\n    schema_version: 1\n",
			want: "types:\n  rfc:\n    schema_version: 1\n",
		},
		{
			name: "is a no-op on a v1.2.2 golden",
			in:   "api:\n  enabled: false\n",
			want: "api:\n  enabled: false\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(tt.in, SchemaVersionNormalizer()); got != tt.want {
				t.Errorf("SchemaVersionNormalizer()\ngot:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}
