package main

import (
	"bytes"
	"errors"
	"fmt"
	"path"
)

// switchFile is the name of the generated switch in its package.
const switchFile = "switch_gen.go"

// genSwitch writes the switch from a type's name to its package: read,
// which runs the named type's Read, typeTier, which runs its Validate, and
// the list of names. The package that receives it declares ReadOptions,
// the options every type's Read takes. A core that names no switch package
// writes none.
func genSwitch(schema *Schema, files Files) error {
	core := schema.Core
	if core == nil || core.SwitchPackage == "" {
		return nil
	}

	if core.Module == "" {
		return errors.New("core: switch_package needs go_module, the module path the type packages are imported by")
	}

	var b bytes.Buffer

	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\nimport (\n", path.Base(core.SwitchPackage))

	for i := range schema.Types {
		fmt.Fprintf(&b, "%q\n", path.Join(core.Module, schema.Types[i].Package))
	}

	fmt.Fprintf(&b, "%q\n)\n\n", path.Join(core.Module, core.Package))

	finding := path.Base(core.Package)

	b.WriteString("// typeNames is every type with a schema file, in name order.\nvar typeNames = []string{\n")

	for i := range schema.Types {
		fmt.Fprintf(&b, "%q,\n", schema.Types[i].Name)
	}

	b.WriteString("}\n\n")

	fmt.Fprintf(&b, `// read runs the named type's Read and returns its findings. It reports
// false for a name that is no type's.
//
//nolint:gocritic // ReadOptions by value, as each Read takes it.
func read(name string, content []byte, opts ReadOptions) ([]%s.Finding, bool) {
	switch name {
`, finding)

	for i := range schema.Types {
		t := &schema.Types[i]
		fmt.Fprintf(&b, "case %q:\n_, found := %s.Read(content, opts)\n\nreturn found, true\n", t.Name, path.Base(t.Package))
	}

	fmt.Fprintf(&b, `default:
		return nil, false
	}
}

// typeTier runs the named type's Validate, the findings only its typed
// model can see. It reports false for a name that is no type's.
func typeTier(name string, content []byte) ([]%s.Finding, bool) {
	switch name {
`, finding)

	for i := range schema.Types {
		t := &schema.Types[i]
		fmt.Fprintf(&b, "case %q:\nreturn %s.Validate(content), true\n", t.Name, path.Base(t.Package))
	}

	b.WriteString("default:\nreturn nil, false\n}\n}\n")

	return addGo(files, path.Join(core.SwitchPackage, switchFile), b.Bytes())
}
