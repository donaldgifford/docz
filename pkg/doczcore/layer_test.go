package doczcore_test

import (
	"os/exec"
	"strings"
	"testing"
)

// modulePath is the v3 module path. Spelled out rather than read from go.mod
// so a test that is about import paths does not depend on parsing one.
const modulePath = "github.com/donaldgifford/docz/v3"

// generalPackages are the packages of the general tree, pkg/doczcore: the
// code that knows nothing of docz's document types, config, or frontmatter
// (ADR-0006). Listed rather than globbed so adding one is a deliberate edit
// to this list, which is where a reviewer will look to ask whether it
// belongs.
var generalPackages = []string{
	"doczcore/docfile", "doczcore/finding", "doczcore/docparse", "doczcore/kinds",
	"doczcore/check", "doczcore/toc", "doczcore/docwrite",
}

// doczPackages are docz's own packages below the type packages, pkg/docz.
// repo is here although it is the repository tier: R2 is scoped by
// directory rather than by layer, and repo is the package most likely to
// reach for pkg/impl by accident. pkg/wiki is deliberately absent: it sits
// beside the type packages, not below them.
var doczPackages = []string{
	"docz/config", "docz/document", "docz/doctemplate", "docz/index",
	"docz/repo", "docz/validate", "docz/doccreate",
}

// corePackages are both trees together: everything the type packages stand
// on, none of which may import one.
var corePackages = append(append([]string{}, generalPackages...), doczPackages...)

// listPackages returns every package under pkg/.
//
// Addressed by module path rather than by the ./pkg/... pattern: a test runs
// with its own package directory as the working directory, where a relative
// pattern resolves to nothing.
func listPackages(t *testing.T) []string {
	t.Helper()

	out, err := exec.CommandContext(t.Context(), "go", "list", modulePath+"/pkg/...").Output()
	if err != nil {
		t.Fatalf("go list %s/pkg/...: %v", modulePath, err)
	}

	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// deps returns the full transitive import list of a package, production
// imports only.
//
// Test imports are excluded, and that is the point rather than a shortcut: a
// core package's test may import doctemplate to pin its behaviour
// against the embedded templates, and several do. What must not happen is a
// core package depending on a type package in the code a consumer compiles.
func deps(t *testing.T, pkg string) []string {
	t.Helper()

	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", pkg).Output()
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}

	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// TestLayerRules_GeneralTreeImportsNothingOfDoczs enforces ADR-0006
// Decision 4: a package under pkg/doczcore depends on the standard library
// and on its siblings, and on nothing else in this module or outside it.
//
// This is what keeps the general tree usable by a tool that is not docz,
// and movable: if it is ever wanted elsewhere, the move is a directory and
// a module path. Test imports are excluded, as everywhere in this file: a
// general package's test may pin itself against docz's embedded templates,
// and kinds' and check's do.
func TestLayerRules_GeneralTreeImportsNothingOfDoczs(t *testing.T) {
	t.Parallel()

	for _, name := range generalPackages {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pkg := modulePath + "/pkg/" + name

			for _, dep := range deps(t, pkg) {
				first, _, _ := strings.Cut(dep, "/")
				if !strings.Contains(first, ".") {
					continue // the standard library
				}

				if !strings.HasPrefix(dep, modulePath+"/pkg/doczcore/") {
					t.Errorf("%s imports %s; the general tree imports only itself and the standard library", pkg, dep)
				}
			}
		})
	}
}

// TestLayerRules_GeneralTreeDetectorWorks guards the rule above from
// passing vacuously: pkg/docz/validate really does import both trees, so
// the walk must find a pkg/docz dependency there.
func TestLayerRules_GeneralTreeDetectorWorks(t *testing.T) {
	t.Parallel()

	found := false

	for _, dep := range deps(t, modulePath+"/pkg/docz/validate") {
		if strings.HasPrefix(dep, modulePath+"/pkg/docz/config") {
			found = true

			break
		}
	}

	if !found {
		t.Fatal("pkg/docz/validate does not appear to import pkg/docz/config; the walk is not seeing imports")
	}
}

// TestLayerRules enforces R2: neither tree below the type packages knows
// which types exist, so no core package may import a type package
// (ADR-0002 R2, DESIGN-0014 §1).
//
// The rule is what makes a grammar a contract over region kinds rather than
// over document types (R7). Break it and a repo's custom type stops getting
// the same readers a built-in does, because the core would know which types
// exist. DESIGN-0014 §6 chose a test over a depguard rule, and this is it.
func TestLayerRules_CoreNeverImportsATypePackage(t *testing.T) {
	t.Parallel()

	// Every package directly under pkg/ that is not doczcore is a type
	// package or a policy package above the core. None may appear in a core
	// package's dependency list.
	forbidden := []string{
		modulePath + "/pkg/impl",
		modulePath + "/pkg/rfc",
		modulePath + "/pkg/adr",
		modulePath + "/pkg/design",
		modulePath + "/pkg/investigation",
		modulePath + "/pkg/runbook",
		modulePath + "/pkg/wiki",
	}

	for _, name := range corePackages {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pkg := modulePath + "/pkg/" + name

			for _, dep := range deps(t, pkg) {
				for _, bad := range forbidden {
					if dep == bad {
						t.Errorf("%s imports %s; the core is type-agnostic (R2)", pkg, bad)
					}
				}

				// An exporter is an integration above the core, like the
				// wiki (DESIGN-0020 §1).
				if strings.HasPrefix(dep, modulePath+"/pkg/export/") {
					t.Errorf("%s imports %s; the core never imports an exporter", pkg, dep)
				}

				// The one pkg/ package outside doczcore the core may
				// import is pkg/theme, by name: config checks html.theme
				// against theme.Names() at load, so a typo is caught in
				// every consumer (IMPL-0030 open question 2). pkg/theme is
				// stdlib-only and imports nothing of docz's.
				if strings.HasPrefix(dep, modulePath+"/pkg/") &&
					!strings.HasPrefix(dep, modulePath+"/pkg/doczcore/") &&
					!strings.HasPrefix(dep, modulePath+"/pkg/docz/") &&
					dep != modulePath+"/pkg/theme" {
					t.Errorf("%s imports %s; the core imports only pkg/theme outside doczcore", pkg, dep)
				}

				// cmd/ is the CLI shell. A core package reaching into it
				// would make the library depend on its own first consumer.
				if strings.HasPrefix(dep, modulePath+"/cmd") {
					t.Errorf("%s imports %s; the core does not depend on the CLI", pkg, dep)
				}
			}
		})
	}
}

// TestLayerRules_NoTelemetryUnderPkg enforces that the public surface stays
// stdlib plus yaml.v3 (ADR-0001 Neutral, ADR-0002 Decision 5).
//
// The library is traceable, not tracing: it takes a context at L3 and reads
// hooks from it, and it never imports a telemetry module, logs, or prints.
// This is not a style preference. A library that picks a tracing SDK picks it
// for every consumer, and docz-api already has its own.
func TestLayerRules_NoTelemetryUnderPkg(t *testing.T) {
	t.Parallel()

	banned := []string{
		"go.opentelemetry.io",
		"github.com/prometheus/",
		"go.uber.org/zap",
		"github.com/sirupsen/logrus",
		"github.com/rs/zerolog",
		"github.com/spf13/cobra",
		"github.com/spf13/viper",
	}

	packages := listPackages(t)
	if len(packages) < len(corePackages) {
		t.Fatalf("go list found %d packages under pkg/, want at least %d",
			len(packages), len(corePackages))
	}

	for _, pkg := range packages {
		t.Run(strings.TrimPrefix(pkg, modulePath+"/"), func(t *testing.T) {
			t.Parallel()

			for _, dep := range deps(t, pkg) {
				for _, bad := range banned {
					if strings.HasPrefix(dep, bad) {
						t.Errorf("%s depends on %s; the public core is stdlib plus yaml.v3", pkg, dep)
					}
				}
			}
		})
	}
}

// The core's own dependency list is short by design, and saying so out loud
// is what turns "stdlib plus yaml.v3" from an intention into a check. A new
// third-party module under pkg/ fails here and has to be argued for.
func TestLayerRules_ThirdPartyDependencies(t *testing.T) {
	t.Parallel()

	for _, pkg := range listPackages(t) {
		for _, dep := range deps(t, pkg) {
			// A stdlib path has no dot in its first segment; anything in this
			// module is ours.
			first, _, _ := strings.Cut(dep, "/")
			if !strings.Contains(first, ".") || strings.HasPrefix(dep, modulePath) {
				continue
			}

			// This is also what keeps hclkit, hashicorp/hcl, and go-cty out
			// of pkg/: the generator under tools/ reads the schema files,
			// and what it writes is plain Go.
			if !thirdPartyAllowed(pkg, dep) {
				t.Errorf("%s depends on %s, which is not in the allow-list", pkg, dep)
			}
		}
	}
}

// thirdPartyAllowed maps each allowed module to the package prefix that may
// import it. yaml.v3 is the core's one dependency and may appear anywhere;
// goldmark is the markdown parser the Confluence renderer needs (DESIGN-0020
// §1) and is allowed under pkg/export/ only, so the core stays where it is
// and the exception sits where the rule lives.
var thirdPartyAllowList = map[string]string{
	"go.yaml.in/yaml/v3":       modulePath + "/pkg/",
	"github.com/yuin/goldmark": modulePath + "/pkg/export/",
}

// thirdPartyAllowed reports whether pkg may depend on dep: dep is an allowed
// module or a subpackage of one, and pkg sits under that module's prefix.
func thirdPartyAllowed(pkg, dep string) bool {
	for module, prefix := range thirdPartyAllowList {
		if dep != module && !strings.HasPrefix(dep, module+"/") {
			continue
		}

		return strings.HasPrefix(pkg+"/", prefix)
	}

	return false
}

func TestThirdPartyAllowed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pkg, dep string
		want     bool
	}{
		{"pkg/docz/config", "go.yaml.in/yaml/v3", true},
		{"pkg/export/confluence", "go.yaml.in/yaml/v3", true},
		{"pkg/export/confluence", "github.com/yuin/goldmark", true},
		{"pkg/export/confluence", "github.com/yuin/goldmark/extension", true},
		{"pkg/docz/repo", "github.com/yuin/goldmark", false},
		{"pkg/wiki", "github.com/yuin/goldmark/ast", false},
		{"pkg/exporter", "github.com/yuin/goldmark", false},
		{"pkg/export/confluence", "github.com/yuin/goldmarkish", false},
		{"pkg/docz/config", "github.com/spf13/cobra", false},
		// The schema files are read by the generator only (IMPL-0038): no
		// package under pkg/ parses HCL, so a consumer never builds it.
		{"pkg/doczcore/finding", "github.com/donaldgifford/hclkit/pkg/hclkit", false},
		{"pkg/docz/validate", "github.com/hashicorp/hcl/v2", false},
		{"pkg/docz/config", "github.com/hashicorp/hcl/v2/gohcl", false},
		{"pkg/rfc", "github.com/zclconf/go-cty/cty", false},
	}

	for _, tt := range tests {
		t.Run(tt.pkg+"->"+tt.dep, func(t *testing.T) {
			t.Parallel()

			if got := thirdPartyAllowed(modulePath+"/"+tt.pkg, tt.dep); got != tt.want {
				t.Errorf("thirdPartyAllowed(%s, %s) = %v, want %v", tt.pkg, tt.dep, got, tt.want)
			}
		})
	}
}

// TestLayerRules_TheDetectorWorks guards the two rules above from passing
// vacuously.
//
// A dependency walk that returned nothing, or a prefix match that never
// matched, would make both tests green forever while the rules rotted. cmd/
// really does depend on Cobra, so finding it there proves the mechanism sees
// what it claims to see — and not finding it under pkg/ then means something.
func TestLayerRules_TheDetectorWorks(t *testing.T) {
	t.Parallel()

	found := false

	for _, dep := range deps(t, modulePath+"/cmd") {
		if strings.HasPrefix(dep, "github.com/spf13/cobra") {
			found = true

			break
		}
	}

	if !found {
		t.Error("the dependency walk cannot see Cobra in cmd/, so the layer rules prove nothing")
	}
}

// TestLayerRules_PkgNeverImportsInternal keeps the product importable
// (DESIGN-0016 §7). internal/ is docz-api's server since IMPL-0019; Go already
// stops a consumer outside the module from importing it, but not a package
// under pkg/ from doing so, and a pkg/ package that did would drag the
// server's dependencies into every consumer and make the public surface
// depend on code with no semver promise. The dependency walk makes it a
// failure here rather than a surprise in a consumer's go.sum.
func TestLayerRules_PkgNeverImportsInternal(t *testing.T) {
	t.Parallel()

	for _, pkg := range listPackages(t) {
		t.Run(strings.TrimPrefix(pkg, modulePath+"/"), func(t *testing.T) {
			t.Parallel()

			for _, dep := range deps(t, pkg) {
				if strings.HasPrefix(dep, modulePath+"/internal/") {
					t.Errorf("%s imports %s; pkg/ never depends on the server's internal/", pkg, dep)
				}
			}
		})
	}
}

// TestLayerRules_LayoutImportsNoRenderer holds pkg/layout above the core
// and below every surface (DESIGN-0032 §2). It reads the core and the type
// packages and decides a document's layout; it draws nothing. So it may
// import no exporter and, by the third-party allow-list above, no markdown
// parser: docz-api and cmd/ import it to hand the layout out as JSON and
// must not pull a renderer in with it. pkg/theme is not in the rule: the
// core's config imports it for its theme names.
func TestLayerRules_LayoutImportsNoRenderer(t *testing.T) {
	t.Parallel()

	pkg := modulePath + "/pkg/layout"

	for _, dep := range deps(t, pkg) {
		if strings.HasPrefix(dep, modulePath+"/pkg/export/") || dep == modulePath+"/pkg/wiki" || strings.HasPrefix(dep, modulePath+"/cmd") {
			t.Errorf("%s imports %s; the layout draws nothing and imports no surface", pkg, dep)
		}

		if strings.HasPrefix(dep, "github.com/yuin/goldmark") {
			t.Errorf("%s imports %s; the layout needs no markdown parser", pkg, dep)
		}
	}
}

// TestLayerRules_WhoImportsATypePackage holds the importers of a type
// package to a short list (IMPL-0038 Phase 4): pkg/doccheck, which is the
// switch from a type's name to its package; pkg/layout, which reads the
// typed models for its facts; pkg/export and cmd/, the surfaces; and
// internal/mcp, which serves a document's typed fields. Anything else that
// wants a document checked by name calls pkg/doccheck, so a seventh type
// is a schema file and not a hunt for switches.
//
// Direct production imports only. A package that reaches a type package
// through pkg/doccheck is doing what the rule asks.
func TestLayerRules_WhoImportsATypePackage(t *testing.T) {
	t.Parallel()

	typePackages := map[string]bool{}
	for _, name := range []string{"rfc", "adr", "design", "impl", "investigation", "runbook"} {
		typePackages[modulePath+"/pkg/"+name] = true
	}

	allowed := func(pkg string) bool {
		for _, prefix := range []string{"/pkg/doccheck", "/pkg/layout", "/pkg/export", "/cmd", "/internal/mcp"} {
			if pkg == modulePath+prefix || strings.HasPrefix(pkg, modulePath+prefix+"/") {
				return true
			}
		}

		return false
	}

	out, err := exec.CommandContext(t.Context(), "go", "list",
		"-f", `{{.ImportPath}} {{join .Imports " "}}`, modulePath+"/...").Output()
	if err != nil {
		t.Fatalf("go list %s/...: %v", modulePath, err)
	}

	importers := 0

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		pkg := fields[0]

		for _, dep := range fields[1:] {
			if !typePackages[dep] {
				continue
			}

			importers++

			if !allowed(pkg) {
				t.Errorf("%s imports %s; call pkg/doccheck with the type's name instead", pkg, dep)
			}
		}
	}

	// The detector sees what it claims to: pkg/doccheck imports all six.
	if importers < len(typePackages) {
		t.Errorf("found %d imports of a type package, want at least %d", importers, len(typePackages))
	}
}
