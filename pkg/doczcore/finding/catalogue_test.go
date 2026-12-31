package finding

import (
	"sort"
	"testing"
)

func TestCodes_OrderedAndComplete(t *testing.T) {
	t.Parallel()

	codes := Codes()
	if len(codes) == 0 {
		t.Fatal("the catalogue is empty")
	}

	if !sort.SliceIsSorted(codes, func(i, j int) bool { return codes[i].Code < codes[j].Code }) {
		t.Error("Codes is not ordered by code")
	}

	for i := range codes {
		c := codes[i]
		if c.Severity != Error && c.Severity != Warning {
			t.Errorf("%s: severity %v", c.Code, c.Severity)
		}

		if c.Since < 1 || c.Summary == "" || c.Fix == "" {
			t.Errorf("%s: incomplete entry %+v", c.Code, c)
		}

		got, ok := LookupCode(c.Code)
		if !ok || got != c {
			t.Errorf("LookupCode(%q) = %+v, %v", c.Code, got, ok)
		}

		if SeverityOf(c.Code) != c.Severity {
			t.Errorf("SeverityOf(%q) = %v", c.Code, SeverityOf(c.Code))
		}
	}
}

func TestCodes_ReturnsTheCallersSlice(t *testing.T) {
	t.Parallel()

	first := Codes()
	first[0].Code = "changed"

	if Codes()[0].Code == "changed" {
		t.Error("a caller's edit reached the catalogue")
	}
}

func TestLookupCode_Unknown(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"", "no.such-code", "zzz"} {
		if _, ok := LookupCode(code); ok {
			t.Errorf("LookupCode(%q) found an entry", code)
		}

		if SeverityOf(code) != 0 {
			t.Errorf("SeverityOf(%q) is not zero", code)
		}
	}
}
