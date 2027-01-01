// Package catalogue_test holds the code catalogue closed both ways
// (IMPL-0038 Phase 1): a finding can carry no code the catalogue lacks, and
// the catalogue holds no code that nothing tests.
//
// It reads the tracked Go files, so it runs in CI's "Docs and repository
// checks" job with the other tests that read the real tree.
package catalogue_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// repoRoot returns the directory holding go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("no go.mod at %s: %v", root, err)
	}

	return root
}

// goFiles returns the tracked Go files under the given directories, as
// slash paths relative to the root.
func goFiles(t *testing.T, root string, dirs ...string) []string {
	t.Helper()

	args := make([]string, 0, len(dirs)+2)
	args = append(args, "ls-files", "--")

	for _, dir := range dirs {
		args = append(args, dir+"/*.go")
	}

	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = root

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}

	return strings.Fields(string(out))
}

const generatedSuffix = "_gen.go"

var constLine = regexp.MustCompile(`(?m)^\t(Code\w+) = "([^"]+)"$`)

// constant is one generated code constant.
type constant struct {
	dir, pkg, name, code string
}

// generatedConstants reads every codes_gen.go under pkg/.
func generatedConstants(t *testing.T, root string) []constant {
	t.Helper()

	var out []constant

	for _, file := range goFiles(t, root, "pkg") {
		if filepath.Base(file) != "codes"+generatedSuffix {
			continue
		}

		src, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}

		dir := filepath.ToSlash(filepath.Dir(file))

		for _, m := range constLine.FindAllStringSubmatch(string(src), -1) {
			out = append(out, constant{dir: dir, pkg: filepath.Base(dir), name: m[1], code: m[2]})
		}
	}

	if len(out) == 0 {
		t.Fatal("found no generated constants")
	}

	return out
}

// TestConstantsAreTheCatalogue holds the generated constants and the
// catalogue to the same set of codes.
func TestConstantsAreTheCatalogue(t *testing.T) {
	t.Parallel()

	constants := make(map[string]bool)
	for _, c := range generatedConstants(t, repoRoot(t)) {
		if constants[c.code] {
			t.Errorf("%s has two constants", c.code)
		}

		constants[c.code] = true

		if _, ok := finding.LookupCode(c.code); !ok {
			t.Errorf("%s.%s is %q, which the catalogue does not hold", c.pkg, c.name, c.code)
		}
	}

	for _, info := range finding.Codes() {
		if !constants[info.Code] {
			t.Errorf("the catalogue holds %q and no package has a constant for it", info.Code)
		}
	}
}

// TestEveryFindingTakesItsCodeAndSeverityFromTheCatalogue reads every
// finding literal in the library, the CLI, and the server. A code written
// as a string is one the catalogue may not hold, and a severity written
// beside it is one the schema files do not decide, so both are refused: the
// code is a generated constant (or a variable holding one) and the severity
// is finding.SeverityOf.
func TestEveryFindingTakesItsCodeAndSeverityFromTheCatalogue(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)

	names := make(map[string]bool)
	for _, c := range generatedConstants(t, root) {
		names[c.name] = true
	}

	fset := token.NewFileSet()
	literals := 0

	for _, file := range goFiles(t, root, "pkg", "cmd", "internal") {
		if strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, generatedSuffix) {
			continue
		}

		parsed, err := parser.ParseFile(fset, filepath.Join(root, file), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}

		ast.Inspect(parsed, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}

			code, severity := findingFields(lit)
			if code == nil || severity == nil {
				return true
			}

			literals++

			at := fset.Position(lit.Pos())

			switch v := code.(type) {
			case *ast.BasicLit:
				t.Errorf("%s: code %s is a literal; use its generated constant", at, v.Value)
			case *ast.Ident:
				if strings.HasPrefix(v.Name, "Code") && !names[v.Name] {
					t.Errorf("%s: %s is not a generated constant", at, v.Name)
				}
			case *ast.SelectorExpr:
				if !names[v.Sel.Name] {
					t.Errorf("%s: %s is not a generated constant", at, v.Sel.Name)
				}
			}

			if !isSeverityOf(severity) {
				t.Errorf("%s: severity is not finding.SeverityOf(code)", at)
			}

			return true
		})
	}

	// A guard on the reader itself: were it to match nothing, the test
	// would pass over a tree full of literals.
	if literals < 50 {
		t.Fatalf("read %d finding literals; the reader has stopped matching", literals)
	}
}

// findingFields returns the values of a composite literal's Code and
// Severity keys, which together mark it as a finding.
func findingFields(lit *ast.CompositeLit) (code, severity ast.Expr) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}

		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}

		switch key.Name {
		case "Code":
			code = kv.Value
		case "Severity":
			severity = kv.Value
		}
	}

	return code, severity
}

func isSeverityOf(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)

	return ok && sel.Sel.Name == "SeverityOf"
}

// TestEveryCodeIsExpectedByATest holds each catalogue entry to a test that
// names it, by its string or by its constant: a rule nothing tests is a
// rule whose code could stop being emitted with no test failing.
func TestEveryCodeIsExpectedByATest(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)

	tests := make(map[string]string)

	for _, file := range goFiles(t, root, "pkg", "cmd", "internal") {
		// The catalogue's own tests walk every entry and name none.
		if !strings.HasSuffix(file, "_test.go") || strings.HasPrefix(file, "pkg/doczcore/finding/") {
			continue
		}

		src, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}

		tests[file] = string(src)
	}

	for _, c := range generatedConstants(t, root) {
		if !namedByATest(tests, c) {
			t.Errorf("no test names %q (%s.%s)", c.code, c.pkg, c.name)
		}
	}
}

func namedByATest(tests map[string]string, c constant) bool {
	bare := regexp.MustCompile(`(^|[^\w.])` + c.name + `\b`)

	for file, src := range tests {
		if strings.Contains(src, `"`+c.code+`"`) || strings.Contains(src, c.pkg+"."+c.name) {
			return true
		}

		if filepath.ToSlash(filepath.Dir(file)) == c.dir && bare.MatchString(src) {
			return true
		}
	}

	return false
}

// TestThePageHoldsEveryCode holds docs/reference/codes.md to the catalogue:
// a section per code, holding the summary and the fix that docz explain
// prints. The page wraps at 80 columns, so both sides are compared with
// their whitespace folded.
func TestThePageHoldsEveryCode(t *testing.T) {
	t.Parallel()

	page, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "reference", "codes.md"))
	if err != nil {
		t.Fatal(err)
	}

	fold := func(s string) string { return strings.Join(strings.Fields(s), " ") }

	sections := make(map[string]string)

	for _, section := range strings.Split(string(page), "\n### ")[1:] {
		code, body, _ := strings.Cut(section, "\n")
		// A family heading closes the section before it.
		body, _, _ = strings.Cut(body, "\n## ")
		sections[code] = fold(body)
	}

	codes := finding.Codes()
	if len(sections) != len(codes) {
		t.Errorf("the page has %d sections and the catalogue %d codes", len(sections), len(codes))
	}

	for _, info := range codes {
		section, ok := sections[info.Code]
		if !ok {
			t.Errorf("%s has no section in the page", info.Code)

			continue
		}

		for _, part := range []string{
			"Severity: " + info.Severity.String(), fold(info.Summary), fold("**Fix:** " + info.Fix),
		} {
			if !strings.Contains(section, part) {
				t.Errorf("%s: the page's section does not hold %q", info.Code, part)
			}
		}
	}
}
