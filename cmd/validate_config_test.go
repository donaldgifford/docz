package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// validateWithConfig writes a .docz.yaml, scaffolds the repository when the
// configuration allows it, and runs `docz validate` as the root command
// wires it: loadAndValidateConfig for validateCmd, then the handler, with
// the output captured.
func validateWithConfig(t *testing.T, cfg string, opts validateOpts, args ...string) (string, error) {
	t.Helper()

	setupINV0003Test(t, cfg)

	// Scaffold with the real command; a configuration with an error in it
	// cannot, and needs no directories to be reported.
	if _, err := runRootErr(t, "init"); err != nil {
		t.Logf("init: %v", err)
	}

	runner = nil

	if err := loadAndValidateConfig(validateCmd, nil); err != nil {
		return "", err
	}

	var out bytes.Buffer

	runner.Out = &out
	err := runner.validate(context.Background(), opts, args)

	return out.String(), err
}

// threeFindingsConfig is IMPL-0038 Phase 3's first success criterion: a
// misspelt key, a plan block, and a theme docz does not have. The notes
// type is custom, which is no finding.
const threeFindingsConfig = `docs_dir: docs
types:
  rfc:
    enabled: true
  plan:
    enabled: false
  notes:
    enabled: false
typez: {}
html:
  theme: papre
access:
  scopes: [public:read]
`

func TestValidate_ConfigFindingsComeFirst(t *testing.T) {
	out, err := validateWithConfig(t, threeFindingsConfig, validateOpts{format: formatText})
	if err != nil {
		t.Fatalf("validate = %v, want nil: three warnings do not fail a plain run", err)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	want := []string{
		".docz.yaml:5 " + finding.CodeConfigTypeRemoved + " ",
		".docz.yaml:9 " + finding.CodeConfigKeyUnknown + " typez is not a key docz reads; did you mean types?",
		".docz.yaml:11 " + finding.CodeConfigThemeUnknown + " ",
	}

	if len(lines) < len(want) {
		t.Fatalf("output has %d lines, want at least %d:\n%s", len(lines), len(want), out)
	}

	for i, w := range want {
		if !strings.HasPrefix(lines[i], w) {
			t.Errorf("line %d = %q, want it to open %q", i+1, lines[i], w)
		}
	}

	if strings.Contains(out, finding.CodeConfigTypeCustom) || strings.Contains(out, "notes") {
		t.Errorf("a custom type was reported:\n%s", out)
	}
}

func TestValidate_StrictFailsOnConfigWarnings(t *testing.T) {
	_, err := validateWithConfig(t, threeFindingsConfig, validateOpts{format: formatText, strict: true})
	if err == nil || !strings.Contains(err.Error(), "3 warnings") {
		t.Errorf("validate --strict = %v, want a failure counting 3 warnings", err)
	}
}

// TestValidate_ReportsEveryConfigError is the second criterion: where every
// other command stops at the first error, validate reports both.
func TestValidate_ReportsEveryConfigError(t *testing.T) {
	cfg := "docs_dir: \"\"\ntypes:\n  rfc:\n    enabled: true\naccess:\n  scopes: [team:write]\n"

	out, err := validateWithConfig(t, cfg, validateOpts{format: formatText})
	if err == nil || !strings.Contains(err.Error(), "2 errors") {
		t.Fatalf("validate = %v, want a failure counting 2 errors", err)
	}

	for _, want := range []string{
		".docz.yaml:1 " + finding.CodeConfigInvalid + " docs_dir must not be empty",
		".docz.yaml:5 " + finding.CodeConfigInvalid + " ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}

	// Every other command still stops on the first, with the wording it had.
	if _, err := runRootErr(t, "list"); err == nil ||
		!strings.Contains(err.Error(), "invalid config: docs_dir must not be empty") {
		t.Errorf("list = %v, want the invalid config error", err)
	}
}

func TestValidate_ConfigThatDoesNotParse(t *testing.T) {
	out, err := validateWithConfig(t, "docs_dir: [docs\n", validateOpts{format: formatText})
	if err == nil {
		t.Fatal("validate = nil, want a failure")
	}

	if want := ".docz.yaml:1 " + finding.CodeConfigUnparseable + " "; !strings.HasPrefix(out, want) {
		t.Errorf("output = %q, want it to open %q", out, want)
	}
}

func TestValidate_MissingBlocks(t *testing.T) {
	out, err := validateWithConfig(t, "index:\n  auto_update: true\n", validateOpts{format: formatText})
	if err == nil || !strings.Contains(err.Error(), "2 errors, 1 warning") {
		t.Fatalf("validate = %v, want 2 errors and 1 warning", err)
	}

	for _, want := range []string{
		finding.CodeConfigBlockMissing + " docs_dir ",
		finding.CodeConfigBlockMissing + " types ",
		finding.CodeConfigAccessUnset + " access.scopes ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestValidate_ConfigInJSON(t *testing.T) {
	out, err := validateWithConfig(t, threeFindingsConfig, validateOpts{format: formatJSON})
	if err != nil {
		t.Fatal(err)
	}

	var report struct {
		Config   []finding.Finding `json:"config"`
		Errors   int               `json:"errors"`
		Warnings int               `json:"warnings"`
	}

	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}

	if len(report.Config) != 3 || report.Warnings < 3 || report.Errors != 0 {
		t.Errorf("config = %d findings, errors %d, warnings %d; want 3, 0, and at least 3",
			len(report.Config), report.Errors, report.Warnings)
	}
}

// TestValidate_OneDocumentHasNoConfigFindings: a document is checked
// alone, so the configuration's findings are not its report's.
func TestValidate_OneDocumentHasNoConfigFindings(t *testing.T) {
	setupINV0003Test(t, threeFindingsConfig)
	runRoot(t, "init")
	runRoot(t, "create", "rfc", "A proposal", "--author", "Test")

	runner = nil

	if err := loadAndValidateConfig(validateCmd, nil); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer

	runner.Out = &out
	if err := runner.validate(context.Background(), validateOpts{format: formatText}, []string{"RFC-0001"}); err != nil {
		t.Logf("validate RFC-0001: %v", err)
	}

	if strings.Contains(out.String(), ".docz.yaml") {
		t.Errorf("a one-document run reported the configuration:\n%s", out.String())
	}
}
