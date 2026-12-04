package repo

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/docwrite"
)

// The tests in this file pin DESIGN-0030 part 1 at the repository tier: a
// document checked out with CRLF line endings behaves as the LF document git
// stores, a write leaves it LF, and a run with nothing to change leaves its
// bytes alone.

// crlf returns s with every LF line ending made CRLF.
func crlf(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

// TestInsertRegions_CRLFTwin pins the writer twin: the pass over a CRLF
// document reports what it reports for the LF one and writes the same bytes.
func TestInsertRegions_CRLFTwin(t *testing.T) {
	t.Parallel()

	body := documentUnmarked("DESIGN-0001")

	wantReport, want := regionsRun(t, "design", body)
	gotReport, got := regionsRun(t, "design", crlf(body))

	if got != want {
		t.Errorf("InsertRegions(CRLF twin) wrote %q, want the LF document's %q", got, want)
	}

	if strings.Contains(got, "\r") {
		t.Error("InsertRegions(CRLF twin) left a carriage return in the file")
	}

	if !reflect.DeepEqual(gotReport, wantReport) {
		t.Errorf("InsertRegions(CRLF twin) = %+v, want the LF document's %+v", gotReport, wantReport)
	}
}

// TestInsertRegionsIn_CRLFTwin is the same twin through the single-document
// entry point, which reads the file itself rather than through the scan.
func TestInsertRegionsIn_CRLFTwin(t *testing.T) {
	t.Parallel()

	body := documentUnmarked("DESIGN-0001")

	run := func(t *testing.T, body string) (InsertRegionsReport, string) {
		t.Helper()

		r := regionsFixtureRepo(t)
		path := regionsPutDoc(t, r, "design", "0001-fixture.md", body)

		report, err := r.InsertRegionsIn(t.Context(), []string{path})
		if err != nil {
			t.Fatalf("InsertRegionsIn: %v", err)
		}

		return report, regionsReadFile(t, path)
	}

	wantReport, want := run(t, body)
	gotReport, got := run(t, crlf(body))

	if got != want {
		t.Errorf("InsertRegionsIn(CRLF twin) wrote %q, want the LF document's %q", got, want)
	}

	if !reflect.DeepEqual(gotReport, wantReport) {
		t.Errorf("InsertRegionsIn(CRLF twin) = %+v, want the LF document's %+v", gotReport, wantReport)
	}
}

// TestInsertRegions_CRLFWithNothingToInsertIsNotWritten pins the other half
// of the rule: a file is converted only when docz writes it for another
// reason, so a marked CRLF document is reported unchanged and keeps its
// bytes.
func TestInsertRegions_CRLFWithNothingToInsertIsNotWritten(t *testing.T) {
	t.Parallel()

	_, marked := regionsRun(t, "design", documentUnmarked("DESIGN-0001"))
	body := crlf(marked)

	report, got := regionsRun(t, "design", body)

	if len(report.Changed) != 0 || len(report.Unchanged) != 1 {
		t.Errorf("InsertRegions(marked CRLF document) changed=%v unchanged=%v, want one unchanged",
			report.Changed, report.Unchanged)
	}

	if got != body {
		t.Error("InsertRegions rewrote a CRLF document it had nothing to add to")
	}
}

// TestInsertRegions_LoneCRIsRefused pins what is left of the refusal: a
// carriage return that ends no line is not converted, and a pass that
// spliced marker lines around it would carry it into the middle of one.
func TestInsertRegions_LoneCRIsRefused(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		body string
	}{
		{name: "in an LF document", body: documentUnmarked("DESIGN-0001") + "a lone\rcarriage return\n"},
		{name: "in a CRLF document", body: crlf(documentUnmarked("DESIGN-0001")) + "a lone\rcarriage return\r\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := regionsFixtureRepo(t)
			path := regionsPutDoc(t, r, "design", "0001-fixture.md", tt.body)

			_, err := r.InsertRegions(t.Context(), []string{"design"}, InsertRegionsOptions{})
			if !errors.Is(err, docwrite.ErrUnsupportedLineEndings) {
				t.Fatalf("InsertRegions error = %v, want ErrUnsupportedLineEndings", err)
			}

			if got := regionsReadFile(t, path); got != tt.body {
				t.Error("the refused document was written anyway")
			}
		})
	}
}

// TestValidateDocument_CRLFTwin pins DESIGN-0030 part 1.5: the report for a
// CRLF document carries the LF content, the hash of the LF content, and the
// LF document's findings, and reading it changes nothing on disk.
func TestValidateDocument_CRLFTwin(t *testing.T) {
	t.Parallel()

	body := documentUnmarked("DESIGN-0001")

	validateDoc := func(t *testing.T, body string) (DocumentReport, string) {
		t.Helper()

		r := regionsFixtureRepo(t)
		path := regionsPutDoc(t, r, "design", "0001-fixture.md", body)

		got, err := r.ValidateDocument(t.Context(), path)
		if err != nil {
			t.Fatalf("ValidateDocument: %v", err)
		}

		return got, regionsReadFile(t, path)
	}

	want, _ := validateDoc(t, body)
	got, onDisk := validateDoc(t, crlf(body))

	if string(got.Content) != body {
		t.Errorf("ValidateDocument(CRLF twin).Content = %q, want the LF document %q", got.Content, body)
	}

	sum := sha256.Sum256([]byte(body))
	if wantSum := hex.EncodeToString(sum[:]); got.ContentSHA256 != wantSum {
		t.Errorf("ValidateDocument(CRLF twin).ContentSHA256 = %s, want the LF document's %s",
			got.ContentSHA256, wantSum)
	}

	if !reflect.DeepEqual(got.Findings, want.Findings) {
		t.Errorf("ValidateDocument(CRLF twin).Findings = %v, want the LF document's %v",
			got.Findings, want.Findings)
	}

	if onDisk != crlf(body) {
		t.Error("ValidateDocument changed the CRLF file it read")
	}
}
