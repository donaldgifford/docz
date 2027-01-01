package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()

	if cfg.DocsDir != "docs" {
		t.Errorf("DocsDir = %q, want %q", cfg.DocsDir, "docs")
	}

	// runbook is the one built-in that ships disabled (DESIGN-0019): a
	// repository opts in, so the generated config carries it switched off.
	disabledByDefault := map[string]bool{"runbook": true}

	for _, typeName := range DocTypeNames() {
		tc, ok := cfg.Types[typeName]
		if !ok {
			t.Errorf("missing type config for %q", typeName)
			continue
		}
		if want := !disabledByDefault[typeName]; tc.Enabled != want {
			t.Errorf("type %q Enabled = %v, want %v", typeName, tc.Enabled, want)
		}
		if tc.IDWidth != 4 {
			t.Errorf("type %q IDWidth = %d, want 4", typeName, tc.IDWidth)
		}
		if len(tc.Statuses) == 0 {
			t.Errorf("type %q has no statuses", typeName)
		}
		if tc.StatusField != "status" {
			t.Errorf("type %q StatusField = %q, want %q", typeName, tc.StatusField, "status")
		}
	}

	if !cfg.Index.AutoUpdate {
		t.Error("Index.AutoUpdate should be true by default")
	}
	if !cfg.Author.FromGit {
		t.Error("Author.FromGit should be true by default")
	}

	// Wiki defaults.
	if !cfg.Wiki.AutoUpdate {
		t.Error("Wiki.AutoUpdate should be true by default")
	}
	if cfg.Wiki.MkDocsPath != "mkdocs.yml" {
		t.Errorf("Wiki.MkDocsPath = %q, want %q", cfg.Wiki.MkDocsPath, "mkdocs.yml")
	}
	wantExclude := []string{"templates", "examples"}
	if len(cfg.Wiki.Exclude) != len(wantExclude) {
		t.Fatalf("Wiki.Exclude has %d elements, want %d", len(cfg.Wiki.Exclude), len(wantExclude))
	}
	for i, got := range cfg.Wiki.Exclude {
		if got != wantExclude[i] {
			t.Errorf("Wiki.Exclude[%d] = %q, want %q", i, got, wantExclude[i])
		}
	}
	wantTitles := map[string]string{
		"rfc": "RFCs", "adr": "ADRs", "design": "Design",
		"impl":          "Implementation Plans",
		"investigation": "Investigations",
	}
	for k, want := range wantTitles {
		if got := cfg.Wiki.NavTitles[k]; got != want {
			t.Errorf("Wiki.NavTitles[%q] = %q, want %q", k, got, want)
		}
	}

	// Wiki plugins default.
	wantPlugins := []string{"techdocs-core"}
	if len(cfg.Wiki.Plugins) != len(wantPlugins) {
		t.Fatalf("Wiki.Plugins has %d elements, want %d", len(cfg.Wiki.Plugins), len(wantPlugins))
	}
	if cfg.Wiki.Plugins[0] != "techdocs-core" {
		t.Errorf("Wiki.Plugins[0] = %q, want %q", cfg.Wiki.Plugins[0], "techdocs-core")
	}

	// ToC defaults.
	if !cfg.TOC.Enabled {
		t.Error("ToC.Enabled should be true by default")
	}
	if cfg.TOC.MinHeadings != 3 {
		t.Errorf("ToC.MinHeadings = %d, want 3", cfg.TOC.MinHeadings)
	}
}

func TestDocTypeNames(t *testing.T) {
	t.Parallel()
	types := DocTypeNames()
	want := []string{"rfc", "adr", "design", "impl", "investigation", "runbook"}
	if len(types) != len(want) {
		t.Fatalf("DocTypeNames() has %d elements, want %d", len(types), len(want))
	}
	for i, got := range types {
		if got != want[i] {
			t.Errorf("DocTypeNames()[%d] = %q, want %q", i, got, want[i])
		}
	}
}

func TestTypeDir(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()

	tests := []struct {
		docType string
		want    string
	}{
		{"rfc", filepath.Join("docs", "rfc")},
		{"adr", filepath.Join("docs", "adr")},
		{"design", filepath.Join("docs", "design")},
		{"impl", filepath.Join("docs", "impl")},
		{"unknown", filepath.Join("docs", "unknown")},
	}

	for _, tt := range tests {
		t.Run(tt.docType, func(t *testing.T) {
			t.Parallel()
			got := cfg.TypeDir(tt.docType)
			if got != tt.want {
				t.Errorf("TypeDir(%q) = %q, want %q", tt.docType, got, tt.want)
			}
		})
	}
}

func TestLoad_NoConfigFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	cfg, err := Load("", dir)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	// Should return defaults.
	if cfg.DocsDir != "docs" {
		t.Errorf("DocsDir = %q, want %q", cfg.DocsDir, "docs")
	}
	if len(cfg.Types) != 6 {
		t.Errorf("expected 6 types, got %d", len(cfg.Types))
	}
}

func TestLoad_RepoConfig(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	configContent := `docs_dir: documentation
author:
  default: "Test Author"
  from_git: false
`
	if err := os.WriteFile(filepath.Join(dir, ".docz.yaml"), []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load("", dir)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.DocsDir != "documentation" {
		t.Errorf("DocsDir = %q, want %q", cfg.DocsDir, "documentation")
	}
	if cfg.Author.Default != "Test Author" {
		t.Errorf("Author.Default = %q, want %q", cfg.Author.Default, "Test Author")
	}
	if cfg.Author.FromGit {
		t.Error("Author.FromGit should be false")
	}
	// Types should still have defaults.
	if len(cfg.Types) != 6 {
		t.Errorf("expected 6 types, got %d", len(cfg.Types))
	}
}

func TestLoad_ExplicitConfigFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "custom.yaml")
	configContent := `docs_dir: custom-docs
`
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath, "")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.DocsDir != "custom-docs" {
		t.Errorf("DocsDir = %q, want %q", cfg.DocsDir, "custom-docs")
	}
}

func TestLoad_WikiConfig(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "custom.yaml")
	configContent := `wiki:
  auto_update: false
  mkdocs_path: docs/mkdocs.yml
  exclude:
    - drafts
  nav_titles:
    rfc: "Request for Comments"
`
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath, "")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.Wiki.AutoUpdate {
		t.Error("Wiki.AutoUpdate should be false")
	}
	if cfg.Wiki.MkDocsPath != "docs/mkdocs.yml" {
		t.Errorf("Wiki.MkDocsPath = %q, want %q", cfg.Wiki.MkDocsPath, "docs/mkdocs.yml")
	}
	if len(cfg.Wiki.Exclude) != 1 || cfg.Wiki.Exclude[0] != "drafts" {
		t.Errorf("Wiki.Exclude = %v, want [drafts]", cfg.Wiki.Exclude)
	}
	if got := cfg.Wiki.NavTitles["rfc"]; got != "Request for Comments" {
		t.Errorf("Wiki.NavTitles[rfc] = %q, want %q", got, "Request for Comments")
	}
}

// TestLoad_TOCConfig also doubles as the back-compat guard for the
// IMPL-0008 Phase 10 rename (ToCConfig → TOCConfig, field ToC → TOC).
// The YAML key stays lowercase `toc:` so existing .docz.yaml files
// keep working — if this test breaks after a future YAML tag change,
// user configs in the wild will silently stop applying.
func TestLoad_TOCConfig(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "custom.yaml")
	configContent := `toc:
  enabled: false
  min_headings: 5
`
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath, "")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.TOC.Enabled {
		t.Error("ToC.Enabled should be false")
	}
	if cfg.TOC.MinHeadings != 5 {
		t.Errorf("ToC.MinHeadings = %d, want 5", cfg.TOC.MinHeadings)
	}
}

func TestLoad_WikiMarkdownExtensions(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "custom.yaml")
	configContent := `wiki:
  markdown_extensions:
    - admonition
    - tables
    - pymdownx.tasklist
  docs_dir: documentation
  repo_url: https://github.com/example/repo
  site_url: https://example.com/docs
  theme: readthedocs
`
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath, "")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	wantExts := []string{"admonition", "tables", "pymdownx.tasklist"}
	if len(cfg.Wiki.MarkdownExtensions) != len(wantExts) {
		t.Fatalf(
			"Wiki.MarkdownExtensions has %d elements, want %d",
			len(cfg.Wiki.MarkdownExtensions), len(wantExts),
		)
	}
	for i, got := range cfg.Wiki.MarkdownExtensions {
		if got != wantExts[i] {
			t.Errorf("Wiki.MarkdownExtensions[%d] = %q, want %q", i, got, wantExts[i])
		}
	}
	if cfg.Wiki.DocsDir != "documentation" {
		t.Errorf("Wiki.DocsDir = %q, want %q", cfg.Wiki.DocsDir, "documentation")
	}
	if cfg.Wiki.RepoURL != "https://github.com/example/repo" {
		t.Errorf("Wiki.RepoURL = %q, want %q", cfg.Wiki.RepoURL, "https://github.com/example/repo")
	}
	if cfg.Wiki.SiteURL != "https://example.com/docs" {
		t.Errorf("Wiki.SiteURL = %q, want %q", cfg.Wiki.SiteURL, "https://example.com/docs")
	}
	if cfg.Wiki.Theme != "readthedocs" {
		t.Errorf("Wiki.Theme = %q, want %q", cfg.Wiki.Theme, "readthedocs")
	}
}

func TestLoad_WikiPlugins(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "custom.yaml")
	configContent := `wiki:
  plugins:
    - techdocs-core
    - search
    - mermaid
`
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath, "")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	want := []string{"techdocs-core", "search", "mermaid"}
	if len(cfg.Wiki.Plugins) != len(want) {
		t.Fatalf("Wiki.Plugins has %d elements, want %d", len(cfg.Wiki.Plugins), len(want))
	}
	for i, got := range cfg.Wiki.Plugins {
		if got != want[i] {
			t.Errorf("Wiki.Plugins[%d] = %q, want %q", i, got, want[i])
		}
	}
}

func TestResolveTypeAlias(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"impl", "impl"},
		{"implementation", "impl"},
		{"investigation", "investigation"},
		{"inv", "investigation"},
		{"rfc", "rfc"},
		{"adr", "adr"},
		{"design", "design"},
		{"plan", "plan"},
		{"unknown", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			got := ResolveTypeAlias(tt.input)
			if got != tt.want {
				t.Errorf("ResolveTypeAlias(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTypesHelp(t *testing.T) {
	t.Parallel()
	help := TypesHelp()
	for _, typeName := range []string{"rfc", "adr", "design", "impl", "investigation", "runbook"} {
		if !strings.Contains(help, typeName) {
			t.Errorf("TypesHelp() missing type %q", typeName)
		}
	}
	for _, alias := range []string{"implementation", "inv", "rb"} {
		if !strings.Contains(help, alias) {
			t.Errorf("TypesHelp() missing alias %q", alias)
		}
	}

	const suffix = "(disabled by default)"
	for _, line := range strings.Split(help, "\n")[1:] {
		name := strings.Fields(line)[0]
		if got, want := strings.HasSuffix(line, suffix), name == "runbook"; got != want {
			t.Errorf("TypesHelp() line %q: suffix %q present = %v, want %v", line, suffix, got, want)
		}
	}
}

func TestValidate_DefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	warnings, err := ValidateErr(&cfg)
	if err != nil {
		t.Errorf("Validate() error: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
}

func TestValidate_EmptyDocsDir(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.DocsDir = ""
	_, err := ValidateErr(&cfg)
	if err == nil {
		t.Error("expected error for empty docs_dir, got nil")
	}
}

func TestValidate_EmptyStatuses(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	tc := cfg.Types["rfc"]
	tc.Statuses = nil
	cfg.Types["rfc"] = tc

	_, err := ValidateErr(&cfg)
	if err == nil {
		t.Error("expected error for empty statuses, got nil")
	}
}

func TestValidateType(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()

	tests := []struct {
		name        string
		input       string
		wantName    string
		wantUnknown bool
	}{
		{"canonical", "rfc", "rfc", false},
		{"alias_inv", "inv", "investigation", false},
		{"alias_implementation", "implementation", "impl", false},
		{"uppercase", "RFC", "rfc", false},
		{"mixed_case_alias", "InV", "investigation", false},
		{"unknown", "foo", "", true},
		{"empty", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := cfg.ValidateType(tt.input)
			if tt.wantUnknown {
				if err == nil {
					t.Fatalf("ValidateType(%q) = %q, want error", tt.input, got)
				}
				if !errors.Is(err, ErrUnknownType) {
					t.Errorf("error %v does not wrap ErrUnknownType", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateType(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.wantName {
				t.Errorf("ValidateType(%q) = %q, want %q", tt.input, got, tt.wantName)
			}
		})
	}
}

func TestEnabledTypes(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	got := cfg.EnabledTypes()
	want := []string{"rfc", "adr", "design", "impl", "investigation"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EnabledTypes() = %v, want registry-order %v", got, want)
	}

	// Disable a type and confirm it drops out of the registry-order list.
	tc := cfg.Types["design"]
	tc.Enabled = false
	cfg.Types["design"] = tc

	got = cfg.EnabledTypes()
	want = []string{"rfc", "adr", "impl", "investigation"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EnabledTypes() with design disabled = %v, want %v", got, want)
	}

	// Re-enabling it slots it back into registry order rather than appending
	// it, which is what distinguishes a built-in from a custom type here.
	// Every built-in is enabled by default since ADR-0003 dropped plan, so
	// the round trip has to start by switching one off.
	tc.Enabled = true
	cfg.Types["design"] = tc

	got = cfg.EnabledTypes()
	want = []string{"rfc", "adr", "design", "impl", "investigation"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EnabledTypes() with design re-enabled = %v, want %v", got, want)
	}
}

// configWithFrameworks returns a DefaultConfig plus a custom "frameworks"
// type (id_prefix FW, per-type aliases) and a second custom type whose
// alias collides with the built-in "rfc" name — used to prove name beats
// alias/prefix in resolveType.
func configWithFrameworks() Config {
	cfg := DefaultConfig()
	cfg.Types["frameworks"] = TypeConfig{
		Enabled:     true,
		Dir:         "frameworks",
		IDPrefix:    "FW",
		IDWidth:     4,
		Statuses:    []string{"Draft"},
		StatusField: "status",
		PluralLabel: "Frameworks",
		Aliases:     []string{"fw-alias", "Frmwk"},
	}
	cfg.Types["custom"] = TypeConfig{
		Enabled:     true,
		Dir:         "custom",
		IDPrefix:    "CUS",
		IDWidth:     4,
		Statuses:    []string{"Draft"},
		StatusField: "status",
		Aliases:     []string{"rfc"}, // must NOT shadow the built-in rfc
	}
	return cfg
}

// TestResolveType covers the IMPL-0012 Phase 3 precedence: canonical name,
// then alias (registry or per-type), then id_prefix — case-insensitive,
// with name always beating a colliding alias/prefix.
func TestResolveType(t *testing.T) {
	t.Parallel()
	cfg := configWithFrameworks()

	tests := []struct {
		name     string
		input    string
		wantName string
		wantOK   bool
	}{
		{"custom canonical", "frameworks", "frameworks", true},
		{"prefix uppercase", "FW", "frameworks", true},
		{"prefix lowercase", "fw", "frameworks", true},
		{"per-type alias", "fw-alias", "frameworks", true},
		{"per-type alias mixed case", "FRMWK", "frameworks", true},
		{"built-in canonical", "rfc", "rfc", true},
		{"built-in registry alias", "inv", "investigation", true},
		{"built-in uppercase name", "RFC", "rfc", true},
		{"name beats colliding alias", "rfc", "rfc", true},
		{"unknown", "nope", "", false},
		{"empty", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := cfg.resolveType(tt.input)
			if ok != tt.wantOK {
				t.Fatalf("resolveType(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
			}
			if got != tt.wantName {
				t.Errorf("resolveType(%q) = %q, want %q", tt.input, got, tt.wantName)
			}
		})
	}
}

// TestValidateType_CustomByPrefix confirms the cmd-facing ValidateType
// resolves a custom type by its id_prefix and per-type alias (the
// docz create FW / docz create fw-alias path).
func TestValidateType_CustomByPrefix(t *testing.T) {
	t.Parallel()
	cfg := configWithFrameworks()
	for _, input := range []string{"FW", "fw", "frameworks", "fw-alias"} {
		got, err := cfg.ValidateType(input)
		if err != nil {
			t.Fatalf("ValidateType(%q) unexpected error: %v", input, err)
		}
		if got != "frameworks" {
			t.Errorf("ValidateType(%q) = %q, want %q", input, got, "frameworks")
		}
	}
}

func TestValidate_UnknownType(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Types["custom"] = TypeConfig{Enabled: true, Statuses: []string{"Draft"}}

	warnings, err := ValidateErr(&cfg)
	if err != nil {
		t.Errorf("Validate() error: %v", err)
	}
	if len(warnings) == 0 {
		t.Error("expected warning for unknown type, got none")
	}
}

// customType is a small constructor for a well-formed enabled custom type
// in these Phase 4 tests.
func customType(dir, prefix string, aliases ...string) TypeConfig {
	return TypeConfig{
		Enabled:     true,
		Dir:         dir,
		IDPrefix:    prefix,
		IDWidth:     4,
		Statuses:    []string{"Draft"},
		StatusField: "status",
		Aliases:     aliases,
	}
}

// TestEnabledTypes_IncludesCustom proves custom types appear in EnabledTypes
// after the built-ins, sorted alphabetically, and disabled customs are
// excluded (IMPL-0012 Phase 4, Decision 1).
func TestEnabledTypes_IncludesCustom(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Types["frameworks"] = customType("frameworks", "FW")
	cfg.Types["adapters"] = customType("adapters", "AD")
	disabled := customType("x", "XX")
	disabled.Enabled = false
	cfg.Types["disabledcustom"] = disabled

	got := cfg.EnabledTypes()
	want := []string{"rfc", "adr", "design", "impl", "investigation", "adapters", "frameworks"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EnabledTypes() = %v, want %v (built-ins registry-order, then custom sorted)", got, want)
	}
}

// TestValidate_DuplicateIDPrefix rejects two enabled types sharing a prefix.
func TestValidate_DuplicateIDPrefix(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	// "RFC" collides with the built-in rfc type's name/prefix.
	cfg.Types["frameworks"] = customType("frameworks", "RFC")

	_, err := ValidateErr(&cfg)
	if err == nil {
		t.Fatal("Validate() = nil, want a duplicate id_prefix collision error")
	}
	if !strings.Contains(err.Error(), "collides") {
		t.Errorf("error = %v, want a collision message", err)
	}
}

// TestValidate_AliasCollision rejects a per-type alias that shadows another
// type's name, registry alias, or prefix.
func TestValidate_AliasCollision(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		alias string
	}{
		{"alias vs built-in name", "rfc"},
		{"alias vs registry alias", "inv"},
		{"alias vs built-in name+prefix", "adr"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := DefaultConfig()
			cfg.Types["frameworks"] = customType("frameworks", "FW", tt.alias)
			if _, err := ValidateErr(&cfg); err == nil {
				t.Errorf("Validate() = nil, want collision error for alias %q", tt.alias)
			}
		})
	}
}

// TestValidate_AliasCollidesWithOtherCustomPrefix covers a custom-vs-custom
// collision: one type's alias equals another's id_prefix.
func TestValidate_AliasCollidesWithOtherCustomPrefix(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Types["frameworks"] = customType("frameworks", "FW")
	cfg.Types["adapters"] = customType("adapters", "AD", "fw") // "fw" == frameworks prefix

	if _, err := ValidateErr(&cfg); err == nil {
		t.Fatal("Validate() = nil, want collision between adapters alias 'fw' and frameworks prefix 'FW'")
	}
}

// TestValidate_ValidCustomConfigPasses confirms a well-formed custom type
// validates with only the non-built-in typo warning (Decision 8).
func TestValidate_ValidCustomConfigPasses(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Types["frameworks"] = customType("frameworks", "FW", "fw", "framework")

	warnings, err := ValidateErr(&cfg)
	if err != nil {
		t.Fatalf("Validate() error = %v, want nil for a well-formed custom config", err)
	}
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "frameworks") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected the non-built-in type warning for 'frameworks', got %v", warnings)
	}
}

// TestMergeMaps_APIBlock pins how the global and repo configs combine for
// the api block: the block itself deep-merges key by key, so a repo that
// names one field keeps the global's siblings, but a list value is
// replaced wholesale rather than appended to. That is the same rule every
// other list-valued key follows, and it is what makes a repo able to
// *shrink* an inherited exclude list.
//
// Exercised through mergeMaps + decodeSettings rather than Load, because
// Load reads the global config from the user's home directory.
func TestMergeMaps_APIBlock(t *testing.T) {
	t.Parallel()

	global := map[string]any{"api": map[string]any{
		"enabled":         true,
		"landing_page":    "docs/global.md",
		"exclude":         []any{"global-only", "shared"},
		"additional_docs": []any{"GLOBAL.md"},
	}}
	repo := map[string]any{"api": map[string]any{
		"exclude": []any{"repo-only"},
	}}

	settings := mergeMaps(mergeMaps(nil, global), repo)
	cfg := DefaultConfig()
	if err := decodeSettings(settings, &cfg); err != nil {
		t.Fatalf("decodeSettings() = %v, want nil", err)
	}
	normalizeAPI(&cfg)

	if !cfg.API.Enabled {
		t.Error("API.Enabled = false, want true inherited from the global config")
	}
	if want := "docs/global.md"; cfg.API.LandingPage != want {
		t.Errorf("API.LandingPage = %q, want %q inherited from the global config",
			cfg.API.LandingPage, want)
	}
	if want := []string{"repo-only"}; !reflect.DeepEqual(cfg.API.Exclude, want) {
		t.Errorf("API.Exclude = %q, want %q — the repo list replaces the global one",
			cfg.API.Exclude, want)
	}
	if want := []string{"GLOBAL.md"}; !reflect.DeepEqual(cfg.API.AdditionalDocs, want) {
		t.Errorf("API.AdditionalDocs = %q, want %q — an unnamed sibling survives",
			cfg.API.AdditionalDocs, want)
	}
}

// A built-in that ships disabled is in the defaults but not in the effective
// set: present so the generated config shows it, absent so nothing
// scaffolds, lists, or ingests it until a repository opts in.
func TestEnabledTypes_SkipsTheDisabledBuiltIn(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	if _, ok := cfg.Types["runbook"]; !ok {
		t.Fatal(`DefaultConfig().Types has no "runbook" entry`)
	}

	if slices.Contains(cfg.EnabledTypes(), "runbook") {
		t.Errorf("EnabledTypes() = %v, want runbook excluded by default", cfg.EnabledTypes())
	}
}

// A short block is enough to turn runbook on: every field it omits comes
// from the registry, the same as for any built-in. Listing rfc beside it
// matters, because a types: block keeps only what it lists (INV-0003).
func TestParseBytes_ShortRunbookBlockFillsFromRegistry(t *testing.T) {
	t.Parallel()

	cfg, err := ParseBytes([]byte("types:\n  rfc:\n    enabled: true\n  runbook:\n    enabled: true\n"))
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}

	if got, want := cfg.EnabledTypes(), []string{"rfc", "runbook"}; !slices.Equal(got, want) {
		t.Errorf("EnabledTypes() = %v, want %v", got, want)
	}

	tc := cfg.Types["runbook"]
	if tc.Dir != "runbook" || tc.IDPrefix != "RUNBOOK" || tc.IDWidth != 4 {
		t.Errorf("runbook = dir %q, prefix %q, width %d; want registry defaults",
			tc.Dir, tc.IDPrefix, tc.IDWidth)
	}

	if want := []string{"Draft", "Active", "Needs Review", "Deprecated"}; !slices.Equal(tc.Statuses, want) {
		t.Errorf("runbook statuses = %v, want %v", tc.Statuses, want)
	}
}

// DefaultExportTypes is EnabledTypes without the opt-in built-ins
// (ADR-0005): impl is the one, a custom type is never dropped, and a
// disabled type is absent as it is from EnabledTypes.
func TestDefaultExportTypes(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	if got, want := cfg.DefaultExportTypes(), []string{"rfc", "adr", "design", "investigation"}; !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultExportTypes() = %v, want %v", got, want)
	}

	cfg.Types["frameworks"] = TypeConfig{Enabled: true, Dir: "frameworks", IDPrefix: "FW", IDWidth: 4, Statuses: []string{"Draft"}}
	tc := cfg.Types["design"]
	tc.Enabled = false
	cfg.Types["design"] = tc

	if got, want := cfg.DefaultExportTypes(), []string{"rfc", "adr", "investigation", "frameworks"}; !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultExportTypes() with a custom type and design off = %v, want %v", got, want)
	}

	if slices.Contains(cfg.EnabledTypes(), "impl") != true {
		t.Error("impl left EnabledTypes; the flag must narrow only the export set")
	}
}

// Only impl carries the flag today; a second one is a decision for an ADR,
// not a side effect of a registry edit.
func TestDocTypeRegistry_ImplIsTheOnlyExportOptIn(t *testing.T) {
	t.Parallel()

	for _, name := range DocTypeNames() {
		def, _ := LookupDocType(name)
		if def.ExportOptIn != (name == "impl") {
			t.Errorf("%s: ExportOptIn = %v", name, def.ExportOptIn)
		}
	}
}
