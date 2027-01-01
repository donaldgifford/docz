package config_test

import (
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

func TestValidate_DefaultHasNoFindings(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	if found := cfg.Validate(); len(found) != 0 {
		t.Errorf("Validate() = %v, want none", found)
	}
}

// TestValidate_ReportsEveryBlock is the change from v2, where the first
// error ended the run: two blocks that are each wrong are two findings,
// beside the warnings.
func TestValidate_ReportsEveryBlock(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.DocsDir = ""
	cfg.Access.Scopes = []string{"impl:write"}
	cfg.HTML.Theme = "papre"
	cfg.Types["notes"] = config.TypeConfig{Enabled: true, Statuses: []string{"Draft"}, Dir: "notes", IDPrefix: "NOTE"}

	type want struct {
		code     string
		kind     string
		severity finding.Severity
	}

	wants := []want{
		{finding.CodeConfigInvalid, "docs_dir", finding.Error},
		{finding.CodeConfigTypeCustom, "types.notes", finding.Warning},
		{finding.CodeConfigInvalid, "access", finding.Error},
		{finding.CodeConfigThemeUnknown, "html.theme", finding.Warning},
	}

	found := cfg.Validate()
	if len(found) != len(wants) {
		t.Fatalf("Validate() = %d findings, want %d: %v", len(found), len(wants), found)
	}

	for i, w := range wants {
		got := found[i]
		if got.Code != w.code || got.Kind != w.kind || got.Severity != w.severity || got.Line != 0 {
			t.Errorf("finding %d = %+v, want %+v", i, got, w)
		}
	}

	// The wording is what v2 printed.
	if got, want := found[0].Detail, "docs_dir must not be empty"; got != want {
		t.Errorf("detail = %q, want %q", got, want)
	}

	if got, want := found[1].Detail, `config declares non-built-in type "notes" (typo?)`; got != want {
		t.Errorf("detail = %q, want %q", got, want)
	}

	if err := config.FirstError(found); err == nil || err.Error() != "docs_dir must not be empty" {
		t.Errorf("FirstError = %v, want the docs_dir error", err)
	}

	if err := config.FirstError(found[1:2]); err != nil {
		t.Errorf("FirstError over a warning = %v, want nil", err)
	}
}
