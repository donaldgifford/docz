package main

import (
	"bytes"
	"fmt"
	"path"
	"strings"
	"unicode"
)

// codesFile is the name of the constants file in each package.
const codesFile = "codes_gen.go"

// genCodes writes each package's code constants: the core's into the
// core's package, and each type's into its own.
func genCodes(schema *Schema, files Files) error {
	if schema.Core != nil {
		if err := addCodes(files, schema.Core.Package, "", schema.Core.Rules); err != nil {
			return err
		}
	}

	for i := range schema.Types {
		t := &schema.Types[i]
		if err := addCodes(files, t.Package, t.Prefix(), t.Rules); err != nil {
			return err
		}
	}

	return nil
}

// addCodes writes one package's constants, in the order the schema file
// lists its rules. A package with no rule gets no file.
func addCodes(files Files, pkg, prefix string, rules []Rule) error {
	if len(rules) == 0 {
		return nil
	}

	var b bytes.Buffer

	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\n", path.Base(pkg))
	b.WriteString("// The codes this package's rules report, one per rule in the schema files.\nconst (\n")

	seen := make(map[string]string, len(rules))

	for i := range rules {
		name := constName(rules[i].Code, prefix)
		if other, dup := seen[name]; dup {
			return fmt.Errorf("codes %q and %q both give the constant %s", other, rules[i].Code, name)
		}

		seen[name] = rules[i].Code

		if i > 0 {
			b.WriteString("\n")
		}

		fmt.Fprintf(&b, "// %s is %s. %s\n%s = %q\n", name, rules[i].Code, rules[i].Summary, name, rules[i].Code)
	}

	b.WriteString(")\n")

	return addGo(files, path.Join(pkg, codesFile), b.Bytes())
}

// constName is a code's Go name: "Code", then each word of the code with
// its first letter raised. A type's own prefix is left out, since the
// package's name already says it: "impl.phase.no-tasks" in package impl is
// CodePhaseNoTasks, and "region.missing" in the core is CodeRegionMissing.
func constName(code, prefix string) string {
	if prefix != "" {
		code = strings.TrimPrefix(code, prefix+".")
	}

	var b strings.Builder

	b.WriteString("Code")

	for _, word := range strings.FieldsFunc(code, func(r rune) bool { return r == '.' || r == '-' }) {
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}

	return b.String()
}
