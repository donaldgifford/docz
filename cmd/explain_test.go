package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

func explainRun(t *testing.T, code string) (string, error) {
	t.Helper()

	var out bytes.Buffer

	r := &Runner{Out: &out, RepoRoot: t.TempDir()}
	err := r.explain(code)

	return out.String(), err
}

func TestExplain_PrintsTheCataloguesEntry(t *testing.T) {
	out, err := explainRun(t, " Open-Questions.Unread ")
	if err != nil {
		t.Fatal(err)
	}

	info, _ := finding.LookupCode(finding.CodeOpenQuestionsUnread)

	want := "open-questions.unread\n\nSeverity: error\nSince: 1\n\n" + info.Summary + "\n\nFix: " + info.Fix + "\n"
	if out != want {
		t.Errorf("explain printed:\n%s\nwant:\n%s", out, want)
	}

	out, err = explainRun(t, "inv.conclusion.verdict")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "\nSeverity: warning\nSince: 1\nType: investigation\n\n") {
		t.Errorf("a type's code does not name its type:\n%s", out)
	}
}

// TestExplain_EveryCode holds explain to the catalogue's summary and fix for
// every code. test/catalogue holds the page to the same two strings, so the
// command and docs/reference/codes.md say one thing.
func TestExplain_EveryCode(t *testing.T) {
	for _, info := range finding.Codes() {
		out, err := explainRun(t, info.Code)
		if err != nil {
			t.Fatalf("%s: %v", info.Code, err)
		}

		if !strings.HasPrefix(out, info.Code+"\n\n") ||
			!strings.Contains(out, "\n\n"+info.Summary+"\n\nFix: "+info.Fix+"\n") {
			t.Errorf("%s: explain does not print the summary and the fix:\n%s", info.Code, out)
		}
	}
}

func TestExplain_UnknownCodeNamesTheNearest(t *testing.T) {
	for _, tc := range []struct {
		code string
		want []string
	}{
		// A typo is answered with the code it is a typo of, first.
		{"open-questions.unred", []string{"the nearest are open-questions.unread"}},
		{"region.mising", []string{"the nearest are region.missing"}},
		// A family with a rule that does not exist lists the family.
		{"toc.wrong", []string{"toc.missing", "toc.stale"}},
		// Nothing close names where the codes are listed.
		{"zzzzzzzzzzzz", []string{"docz schema core"}},
	} {
		out, err := explainRun(t, tc.code)
		if !errors.Is(err, errExitCode1) {
			t.Errorf("%s: err = %v, want exit 1", tc.code, err)

			continue
		}

		if out != "" {
			t.Errorf("%s: printed %q before failing", tc.code, out)
		}

		for _, want := range tc.want {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %q does not name %q", tc.code, err, want)
			}
		}
	}
}

func TestEditDistance(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"abc", "", 3},
		{"toc.stale", "toc.stale", 0},
		{"toc.stale", "toc.stael", 2},
		{"kitten", "sitting", 3},
	} {
		if got := editDistance(tc.a, tc.b); got != tc.want {
			t.Errorf("editDistance(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
