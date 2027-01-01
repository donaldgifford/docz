package finding

import "testing"

// testCatalogue holds one rule at version 1 and one at version 2, the
// case the real catalogue cannot show while every rule is at 1.
func testCatalogue(code string) (CodeInfo, bool) {
	switch code {
	case "old.rule":
		return CodeInfo{Code: code, Severity: Error, Since: 1}, true
	case "new.rule":
		return CodeInfo{Code: code, Severity: Error, Since: 2}, true
	case "new.note":
		return CodeInfo{Code: code, Severity: Warning, Since: 2}, true
	}

	return CodeInfo{}, false
}

func TestResolve_LowersARuleNewerThanTheRepository(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		version     int
		wantNew     Severity
		wantLowered int
		wantDetail  string
	}{
		{"a repository at 1 gets a warning", 1, Warning, 1, "no steps (an error at schema version 2)"},
		{"a repository that states none is at 1", 0, Warning, 1, "no steps (an error at schema version 2)"},
		{"a repository at 2 gets an error", 2, Error, 0, "no steps"},
		{"a repository past the catalogue gets an error", 3, Error, 0, "no steps"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			found := []Finding{
				{Code: "old.rule", Severity: Error, Detail: "old"},
				{Code: "new.rule", Severity: Error, Detail: "no steps"},
				{Code: "new.note", Severity: Warning, Detail: "note"},
				{Code: "not.in.the.catalogue", Severity: Error},
			}

			if got := resolve(found, tt.version, testCatalogue); got != tt.wantLowered {
				t.Errorf("lowered = %d, want %d", got, tt.wantLowered)
			}

			if found[0].Severity != Error || found[0].Detail != "old" {
				t.Errorf("a rule at version 1 changed: %+v", found[0])
			}

			if found[1].Severity != tt.wantNew || found[1].Detail != tt.wantDetail {
				t.Errorf("new.rule = %s %q, want %s %q",
					found[1].Severity, found[1].Detail, tt.wantNew, tt.wantDetail)
			}

			if found[2].Detail != "note" || found[3].Severity != Error {
				t.Errorf("a warning or an unknown code changed: %+v %+v", found[2], found[3])
			}

			if got := lowered(found, tt.version, testCatalogue); got != tt.wantLowered {
				t.Errorf("counted %d lowered, want %d", got, tt.wantLowered)
			}

			// A second run has nothing left to lower.
			if again := resolve(found, tt.version, testCatalogue); again != 0 {
				t.Errorf("second run lowered %d", again)
			}
		})
	}
}

func TestResolve_EmptyDetail(t *testing.T) {
	t.Parallel()

	found := []Finding{{Code: "new.rule", Severity: Error}}
	resolve(found, 1, testCatalogue)

	if found[0].Detail != "an error at schema version 2" {
		t.Errorf("detail = %q", found[0].Detail)
	}
}

// Every rule is at version 1 today, so the real catalogue lowers nothing
// at any version: no finding in any repository changes severity.
func TestResolve_RealCatalogueLowersNothing(t *testing.T) {
	t.Parallel()

	codes := Codes()
	found := make([]Finding, 0, len(codes))

	for _, info := range codes {
		if info.Since > SchemaVersion {
			t.Errorf("%s: since %d is past the schema set's version %d", info.Code, info.Since, SchemaVersion)
		}

		found = append(found, Finding{Code: info.Code, Severity: info.Severity})
	}

	if got := Resolve(found, SchemaVersion); got != 0 {
		t.Errorf("Resolve at the current version lowered %d", got)
	}
}

func TestEffectiveVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		stated, want int
		known        bool
	}{
		{0, FirstSchemaVersion, true},
		{-3, FirstSchemaVersion, true},
		{SchemaVersion, SchemaVersion, true},
		{SchemaVersion + 1, SchemaVersion, false},
	}

	for _, tt := range tests {
		got, known := EffectiveVersion(tt.stated)
		if got != tt.want || known != tt.known {
			t.Errorf("EffectiveVersion(%d) = %d, %v; want %d, %v", tt.stated, got, known, tt.want, tt.known)
		}
	}
}
