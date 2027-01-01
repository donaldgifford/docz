package ingest

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	doczcfg "github.com/donaldgifford/docz/v3/pkg/docz/config"
)

// TestConfigLoadsFixtureManifest is the one clause of the retired
// internal/doczcontract package that still earns its keep once docz-api and
// docz share a module (ADR-0004 OQ 3, IMPL-0019 Phase 3): the manifest shape
// ingest reads — built-in types plus a custom "frameworks" type with an
// id_prefix and an alias — decodes and validates through CheckConfig. The rest
// of the contract is pinned by pkg/doczcore's own tests.
func TestConfigLoadsFixtureManifest(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("testdata", "manifest.docz.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := CheckConfig(raw, false)
	if err != nil {
		t.Fatalf("CheckConfig: %v", err)
	}
	if err := doczcfg.FirstError(cfg.Validate()); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	if cfg.DocsDir != "docs" {
		t.Errorf("DocsDir = %q, want %q", cfg.DocsDir, "docs")
	}
	if got, want := cfg.TypeDir("frameworks"), filepath.Join("docs", "frameworks"); got != want {
		t.Errorf("TypeDir(frameworks) = %q, want %q", got, want)
	}
	if enabled := cfg.EnabledTypes(); !slices.Contains(enabled, "frameworks") {
		t.Errorf("EnabledTypes() = %v, want it to include %q", enabled, "frameworks")
	}
}
