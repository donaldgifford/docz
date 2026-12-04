package repo

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/config"
	"github.com/donaldgifford/docz/v2/pkg/doczcore/docwrite"
	"github.com/donaldgifford/docz/v2/pkg/doczcore/toc"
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

// TestValidate_CRLFReadmeHasNotDrifted pins the README half of the read
// rule: an index README checked out with CRLF and otherwise current is not
// index drift, because the comparison is LF to LF.
func TestValidate_CRLFReadmeHasNotDrifted(t *testing.T) {
	t.Parallel()

	r := vtestRepo(t)
	vtestCreate(t, r, "rfc", "0001", "A proposal")
	vtestUpdate(t, r, "rfc")

	readme := r.ReadmePath("rfc")
	lf := regionsReadFile(t, readme)

	if strings.Contains(lf, "\r") {
		t.Fatal("the fixture README already holds a carriage return")
	}

	if err := os.WriteFile(readme, []byte(crlf(lf)), config.FileMode); err != nil {
		t.Fatal(err)
	}

	report, err := r.Validate(t.Context(), []string{"rfc"}, ValidateOptions{})
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}

	if len(report.Index) != 0 {
		t.Errorf("Validate().Index = %+v, want no drift for a current CRLF README", report.Index)
	}

	if got := regionsReadFile(t, readme); got != crlf(lf) {
		t.Error("Validate changed the CRLF README it read")
	}
}

// TestUpdate_CRLFDocument pins the two halves of the write rule through the
// operation `docz update` runs. It is the probe from DESIGN-0030's
// Background: before the fix the stale case left a file with both endings.
func TestUpdate_CRLFDocument(t *testing.T) {
	t.Parallel()

	update := func(t *testing.T, body string) (*toc.UpdateReport, string) {
		t.Helper()

		r := updateTestRepo(t)
		r.Cfg.TOC.Enabled = true
		updateTestDoc(t, r, "adr", "0001-doc.md", body)

		report, err := r.Update(t.Context(), []string{"adr"}, UpdateOptions{})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}

		if len(report.Types) != 1 || report.Types[0].ToC == nil {
			t.Fatalf("Update() = %+v, want one type with a ToC report", report)
		}

		return report.Types[0].ToC, updateTestReadFile(t, filepath.Join(r.TypeDir("adr"), "0001-doc.md"))
	}

	stale := updateTestBody("ADR-0001")

	// The LF run is the oracle: what the document looks like with its ToC.
	_, current := update(t, stale)

	t.Run("a current ToC is unchanged and the file is untouched", func(t *testing.T) {
		t.Parallel()

		body := crlf(current)
		report, got := update(t, body)

		if len(report.Unchanged) != 1 || len(report.Updated) != 0 {
			t.Errorf("Update(current CRLF document) ToC = %+v, want one Unchanged", *report)
		}

		if got != body {
			t.Error("Update rewrote a CRLF document whose ToC was current")
		}
	})

	t.Run("a stale ToC is rewritten and the file is LF", func(t *testing.T) {
		t.Parallel()

		report, got := update(t, crlf(stale))

		if len(report.Updated) != 1 {
			t.Errorf("Update(stale CRLF document) ToC = %+v, want one Updated", *report)
		}

		if strings.Contains(got, "\r") {
			t.Errorf("Update left a carriage return in the file: %q", got)
		}

		if got != current {
			t.Errorf("Update(stale CRLF document) wrote %q, want the LF document's %q", got, current)
		}
	})
}

// TestUpdate_CRLFReadmeIsWrittenLF pins the index half: the table is LF, so a
// CRLF README it is spliced into comes back LF throughout, equal to what the
// LF README gives.
func TestUpdate_CRLFReadmeIsWrittenLF(t *testing.T) {
	t.Parallel()

	update := func(t *testing.T, readme string) string {
		t.Helper()

		r := updateTestRepo(t)
		updateTestDoc(t, r, "adr", "0001-doc.md", updateTestBodyNoToC("ADR-0001"))
		updateTestDoc(t, r, "adr", config.IndexFileName, readme)

		if _, err := r.Update(t.Context(), []string{"adr"}, UpdateOptions{}); err != nil {
			t.Fatalf("Update: %v", err)
		}

		return updateTestReadFile(t, r.ReadmePath("adr"))
	}

	want := update(t, updateTestMarkedReadme())
	got := update(t, crlf(updateTestMarkedReadme()))

	if got != want {
		t.Errorf("Update(CRLF README) wrote %q, want the LF README's %q", got, want)
	}
}
