package config_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/doctemplate"
)

// TestDoczYAMLTemplate_RoundTripsToDefaultConfig is the IMPL-0006 Phase 1
// regression guard: the embedded `.docz.yaml.tmpl` rendered with
// DefaultConfig() and parsed back must equal DefaultConfig(). Catches
// drift between the template, DefaultConfig, and the YAML schema if
// any of the three change without the others.
func TestDoczYAMLTemplate_RoundTripsToDefaultConfig(t *testing.T) {
	t.Parallel()
	want := config.DefaultConfig()

	rendered, err := doctemplate.DefaultConfigYAML()
	if err != nil {
		t.Fatalf("rendering the default config: %v", err)
	}

	var got config.Config
	if err := yaml.Unmarshal([]byte(rendered), &got); err != nil {
		t.Fatalf("unmarshalling rendered yaml: %v\nrendered:\n%s", err, rendered)
	}

	// The template writes an empty list as [] (#196), which decodes
	// to an empty slice where DefaultConfig holds nil; the two marshal the
	// same, and nothing in docz tells them apart, so compare the marshalled
	// forms rather than the structs.
	wantYAML, err := yaml.Marshal(want)
	if err != nil {
		t.Fatalf("marshalling DefaultConfig(): %v", err)
	}
	gotYAML, err := yaml.Marshal(got)
	if err != nil {
		t.Fatalf("marshalling the round-tripped config: %v", err)
	}
	if !reflect.DeepEqual(wantYAML, gotYAML) {
		t.Errorf("rendered template did not round-trip to DefaultConfig()\nwant:\n%s\ngot:\n%s", wantYAML, gotYAML)
	}
}

// TestDoczYAMLTemplate_EmitsEveryTopLevelBlock pins that the generated
// .docz.yaml actually contains each top-level block, which the round-trip
// guard above cannot do on its own.
//
// That guard unmarshals the rendered template into a ZERO Config and
// compares it with DefaultConfig(). A block whose defaults are all zero
// values therefore round-trips whether or not the template emits it —
// exactly the api: case, where Enabled is false, LandingPage is "" and
// both slices are nil. Dropping the block would leave the round-trip
// green and silently stop `docz init` from telling anyone the feature
// exists (DESIGN-0011 Decision 9).
func TestDoczYAMLTemplate_EmitsEveryTopLevelBlock(t *testing.T) {
	t.Parallel()

	rendered, err := doctemplate.DefaultConfigYAML()
	if err != nil {
		t.Fatalf("rendering the default config: %v", err)
	}

	// One entry per yaml key on Config. Adding a field to Config without
	// a template line should fail here.
	for _, key := range []string{
		"docs_dir:", "types:", "index:", "author:",
		"wiki:", "toc:", "changelog:", "api:", "sync:", "access:", "html:",
	} {
		if !strings.Contains(rendered, "\n"+key) && !strings.HasPrefix(rendered, key) {
			t.Errorf("rendered .docz.yaml is missing the %q block:\n%s", key, rendered)
		}
	}

	// The api block's sub-keys, since all four default to zero values and
	// so are invisible to the round-trip comparison.
	for _, key := range []string{
		"  enabled:", "  landing_page:", "  exclude:", "  additional_docs:",
	} {
		if !strings.Contains(rendered, key) {
			t.Errorf("rendered .docz.yaml is missing %q:\n%s", key, rendered)
		}
	}

	// The sync block's keys, for the same reason.
	for _, key := range []string{
		"  confluence:", "    site:", "    space:", "    parent:", "    types:",
		"    api_pages:", "    mermaid:", "      viewer: auto",
	} {
		if !strings.Contains(rendered, key) {
			t.Errorf("rendered .docz.yaml is missing %q:\n%s", key, rendered)
		}
	}
}

// TestDoczYAMLTemplate_RetainsCommentHeader guards the human-readable
// header block at the top of the rendered file. Pure yaml.Marshal would
// drop comments; the template approach preserves them. If a future change
// switches back to marshal, this catches it.
func TestDoczYAMLTemplate_RetainsCommentHeader(t *testing.T) {
	t.Parallel()
	out, err := doctemplate.DefaultConfigYAML()
	if err != nil {
		t.Fatalf("rendering the default config: %v", err)
	}

	for _, want := range []string{
		"# .docz.yaml -- configuration for the docz CLI",
		"# About the `types:` block",
		"# Documentation: https://github.com/donaldgifford/docz",
	} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Errorf("rendered output missing header line %q", want)
		}
	}
}

// TestLoad_PartialOverridesPreserveSiblingDefaults is the IMPL-0006 Phase 2
// regression guard. With `setDefaults` removed, the only thing that keeps a
// user's partial config from clobbering sibling defaults is that
// `Load`/`loadFromFile` decode the file onto a pre-populated
// `DefaultConfig()` (so the yaml decoder leaves untouched fields alone). If
// a future refactor reintroduces a `var cfg Config` zero-init, these checks
// catch it.
func TestLoad_PartialOverridesPreserveSiblingDefaults(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "partial.yaml")
	content := `wiki:
  repo_url: https://example.com/repo
toc:
  enabled: false
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(configPath, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	defaults := config.DefaultConfig()

	if cfg.Wiki.RepoURL != "https://example.com/repo" {
		t.Errorf("Wiki.RepoURL = %q, want override", cfg.Wiki.RepoURL)
	}
	if cfg.Wiki.MkDocsPath != defaults.Wiki.MkDocsPath {
		t.Errorf(
			"Wiki.MkDocsPath = %q, want default %q",
			cfg.Wiki.MkDocsPath, defaults.Wiki.MkDocsPath,
		)
	}
	if !cfg.Wiki.AutoUpdate {
		t.Error("Wiki.AutoUpdate lost when only repo_url set")
	}
	if !reflect.DeepEqual(cfg.Wiki.Plugins, defaults.Wiki.Plugins) {
		t.Errorf("Wiki.Plugins = %v, want default %v", cfg.Wiki.Plugins, defaults.Wiki.Plugins)
	}

	if cfg.TOC.Enabled {
		t.Error("ToC.Enabled override not applied")
	}
	if cfg.TOC.MinHeadings != defaults.TOC.MinHeadings {
		t.Errorf(
			"ToC.MinHeadings = %d, want default %d",
			cfg.TOC.MinHeadings, defaults.TOC.MinHeadings,
		)
	}

	if len(cfg.Types) != len(defaults.Types) {
		t.Errorf("Types count = %d, want %d (defaults preserved)",
			len(cfg.Types), len(defaults.Types))
	}
}

// TestLoad_RepoConfigPartialOverridesPreserveSiblingDefaults covers the
// repo-root config path (not explicit-file), which merges the raw settings
// maps (global + repo) and decodes them onto defaults instead of using
// loadFromFile.
func TestLoad_RepoConfigPartialOverridesPreserveSiblingDefaults(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	content := `author:
  default: "Test Author"
`
	if err := os.WriteFile(filepath.Join(dir, ".docz.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load("", dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	defaults := config.DefaultConfig()

	if cfg.Author.Default != "Test Author" {
		t.Errorf("Author.Default = %q, want override", cfg.Author.Default)
	}
	if !cfg.Author.FromGit {
		t.Error("Author.FromGit lost when only default set")
	}
	if cfg.DocsDir != defaults.DocsDir {
		t.Errorf("DocsDir = %q, want default %q", cfg.DocsDir, defaults.DocsDir)
	}
	if !reflect.DeepEqual(cfg.Wiki, defaults.Wiki) {
		t.Errorf("Wiki section lost defaults: got %#v, want %#v", cfg.Wiki, defaults.Wiki)
	}
}

// TestLoad_MalformedRepoConfigReturnsError is the IMPL-0006 Phase 4
// regression guard: a .docz.yaml that fails to parse must now surface a
// wrapped error with the file path in the message, instead of being
// silently swallowed in mergeConfigFile.
func TestLoad_MalformedRepoConfigReturnsError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	// Tab inside a value plus an unclosed brace -> YAML parse error.
	content := "types: {rfc: {dir: foo\n  not valid: : :"
	if err := os.WriteFile(filepath.Join(dir, ".docz.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	_, loadErr := config.Load("", dir)
	if loadErr == nil {
		t.Fatal("expected parse error from malformed .docz.yaml, got nil")
	}
	msg := loadErr.Error()
	if !bytes.Contains([]byte(msg), []byte("parsing config file")) {
		t.Errorf("error %q missing %q prefix", msg, "parsing config file")
	}
	if !bytes.Contains([]byte(msg), []byte(".docz.yaml")) {
		t.Errorf("error %q missing file path", msg)
	}
}

// TestLoad_MissingRepoConfigSilent is the companion guard: a missing
// .docz.yaml must continue to return defaults without error. This is the
// green-field case (new repo, no config yet) and must keep working.
func TestLoad_MissingRepoConfigSilent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	cfg, loadErr := config.Load("", dir)
	if loadErr != nil {
		t.Fatalf("missing .docz.yaml should not error, got %v", loadErr)
	}
	if cfg.DocsDir != "docs" {
		t.Errorf("DocsDir = %q, want defaults", cfg.DocsDir)
	}
}

// TestLoad_UnreadableRepoConfigReturnsError covers the third Phase 4 case:
// a .docz.yaml that exists but cannot be read (mode 0000) must surface a
// wrapped error rather than be silently swallowed.
//
// Skipped when running as root (CI containers often do) because root
// bypasses permission bits, and on Windows, where a file's mode holds only
// the read-only bit and nothing makes one unreadable to its owner.
func TestLoad_UnreadableRepoConfigReturnsError(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("permission bits don't constrain root; skipping unreadable-file test")
	}
	if runtime.GOOS == "windows" {
		t.Skip("a file mode cannot make a file unreadable on Windows")
	}

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".docz.yaml")

	if err := os.WriteFile(cfgPath, []byte("docs_dir: docs\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	// Make sure the file gets cleaned up even though it has mode 0000.
	t.Cleanup(func() { _ = os.Chmod(cfgPath, 0o644) })

	_, loadErr := config.Load("", dir)
	if loadErr == nil {
		t.Fatal("expected error reading unreadable .docz.yaml, got nil")
	}
	if !bytes.Contains([]byte(loadErr.Error()), []byte(".docz.yaml")) {
		t.Errorf("error %q missing file path", loadErr.Error())
	}
}

// TestLoad_TypeFieldDefaultsBackfilled is the IMPL-0006 Phase 8
// regression guard. The decoder's map-of-struct handling (yaml.v3 today,
// mapstructure before IMPL-0014) allocates a fresh TypeConfig per source
// key, so any field absent from the user's YAML is left at the zero value
// rather than inheriting the default — the F49 bug for the Types map.
// fillTypeFieldDefaults closes that gap
// for string, int, and (nil) slice fields; this test pins the
// PluralLabel + IDPrefix + Statuses backfill so a future refactor
// can't regress it.
//
// Bool fields (Enabled) are intentionally NOT backfilled and are
// covered by a sibling subtest.
func TestLoad_TypeFieldDefaultsBackfilled(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "partial.yaml")
	// User declares rfc with only a custom dir — everything else
	// (id_prefix, id_width, statuses, status_field, plural_label) is
	// omitted and should be filled from DefaultConfig().
	content := `types:
  rfc:
    enabled: true
    dir: rfc-custom
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(configPath, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	tc, ok := cfg.Types["rfc"]
	if !ok {
		t.Fatal("rfc type missing after partial config")
	}
	if tc.Dir != "rfc-custom" {
		t.Errorf("Dir = %q, want override", tc.Dir)
	}
	defaults := config.DefaultConfig()
	dtc := defaults.Types["rfc"]
	if tc.IDPrefix != dtc.IDPrefix {
		t.Errorf("IDPrefix = %q, want default %q", tc.IDPrefix, dtc.IDPrefix)
	}
	if tc.IDWidth != dtc.IDWidth {
		t.Errorf("IDWidth = %d, want default %d", tc.IDWidth, dtc.IDWidth)
	}
	if tc.PluralLabel != dtc.PluralLabel {
		t.Errorf("PluralLabel = %q, want default %q", tc.PluralLabel, dtc.PluralLabel)
	}
	if tc.StatusField != dtc.StatusField {
		t.Errorf("StatusField = %q, want default %q", tc.StatusField, dtc.StatusField)
	}
	if !reflect.DeepEqual(tc.Statuses, dtc.Statuses) {
		t.Errorf("Statuses = %v, want default %v", tc.Statuses, dtc.Statuses)
	}
}

// TestLoad_TypeExplicitEmptyStatusesPreserved guards the nil-vs-empty
// distinction for slice fields: `statuses: []` in YAML must NOT be
// backfilled from defaults, so Validate can still flag the type as
// misconfigured.
func TestLoad_TypeExplicitEmptyStatusesPreserved(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "explicit-empty.yaml")
	content := `types:
  rfc:
    enabled: true
    dir: rfc
    statuses: []
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(configPath, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.Types["rfc"].Statuses; len(got) != 0 {
		t.Errorf("Statuses = %v, want explicit empty preserved", got)
	}
	if _, err := config.ValidateErr(&cfg); err == nil {
		t.Error("Validate should error on explicit empty statuses")
	}
}

// TestLoad_MixedCaseKeysNotMatched pins the documented v1.0.0 decode delta
// (IMPL-0014 Phase 1): viper matched config keys case-insensitively, so
// `Docs_Dir:` used to override docs_dir. The yaml.v3 loader is
// case-sensitive — mixed-case keys are ignored and the default survives.
// Real-world .docz.yaml files use lowercase keys (the embedded template
// only ever emitted lowercase), so this pins the delta, not a regression.
func TestLoad_MixedCaseKeysNotMatched(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	content := "Docs_Dir: elsewhere\n"
	if err := os.WriteFile(filepath.Join(dir, ".docz.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load("", dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DocsDir != "docs" {
		t.Errorf("DocsDir = %q, want default %q — mixed-case keys must not match (case-sensitive decode)",
			cfg.DocsDir, "docs")
	}
}

// TestLoad_UnknownKeysIgnored pins IMPL-0014 Decision 2 (lenient decode,
// viper parity): unknown top-level and nested keys are silently ignored, and
// the known keys around them still apply. A typo'd key falls back to
// defaults exactly as it did before the viper removal.
func TestLoad_UnknownKeysIgnored(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	content := `docs_dir: mydocs
not_a_real_key: true
wiki:
  also_not_real: 42
  repo_url: https://example.com/repo
`
	if err := os.WriteFile(filepath.Join(dir, ".docz.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load("", dir)
	if err != nil {
		t.Fatalf("Load with unknown keys should not error, got %v", err)
	}
	if cfg.DocsDir != "mydocs" {
		t.Errorf("DocsDir = %q, want %q", cfg.DocsDir, "mydocs")
	}
	if cfg.Wiki.RepoURL != "https://example.com/repo" {
		t.Errorf("Wiki.RepoURL = %q, want override to survive the unknown sibling key", cfg.Wiki.RepoURL)
	}
}

// TestLoad_DefaultsParity is the IMPL-0006 Phase 2 reflective parity guard.
// With no config files present, Load() must return a Config deep-equal to
// DefaultConfig(). Catches any future drift where Load loses or mutates
// fields relative to DefaultConfig.
func TestLoad_DefaultsParity(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	got, err := config.Load("", dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := config.DefaultConfig()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() with no config files diverged from DefaultConfig()\nwant: %#v\ngot:  %#v",
			want, got)
	}
}
