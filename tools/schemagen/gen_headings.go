package main

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"strings"
)

// headingsFile is the name of the generated headings table in a type's
// package.
const headingsFile = "headings_gen.go"

// genHeadings writes, for each type that asks, the region kinds as
// constants, the headings table inference reads, and Headings, which
// returns a copy of it.
func genHeadings(schema *Schema, files Files) error {
	for i := range schema.Types {
		t := &schema.Types[i]
		if !t.GenerateHeadings {
			continue
		}

		core := schema.Core
		if core == nil || core.Module == "" || core.KindsPackage == "" {
			return fmt.Errorf("type %q: generate_headings needs the core's go_module and kinds_package", t.Name)
		}

		if err := addHeadings(files, core, t); err != nil {
			return err
		}
	}

	return nil
}

func addHeadings(files Files, core *Core, t *Type) error {
	flat := t.Flatten()
	if len(flat) == 0 {
		return fmt.Errorf("type %q: generate_headings with no region", t.Name)
	}

	kindsPkg := path.Base(core.KindsPackage)

	var b bytes.Buffer

	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\nimport %q\n\n", path.Base(t.Package), path.Join(core.Module, core.KindsPackage))

	b.WriteString("// The region kinds the type's schema declares, in the schema's order.\nconst (\n")

	seen := make(map[string]string, len(flat))

	for i := range flat {
		name := kindConst(flat[i].Kind)
		// One kind under two parents, as a runbook's steps are, is one
		// constant and two rows of the table.
		if seen[name] == flat[i].Kind {
			continue
		}

		if other, dup := seen[name]; dup {
			return fmt.Errorf("type %q: kinds %q and %q both give the constant %s", t.Name, other, flat[i].Kind, name)
		}

		seen[name] = flat[i].Kind

		fmt.Fprintf(&b, "%s = %q\n", name, flat[i].Kind)
	}

	b.WriteString(")\n\n")

	fmt.Fprintf(&b, `// headings is the heading table Parse falls back to for a document that
// carries no markers: each region's kind, the level and the folded text or
// prefix of the heading that opens it, and the region it is nested in.
var headings = %s.HeadingSpec{
`, kindsPkg)

	for i := range flat {
		r := &flat[i]

		if r.Heading.Text == "" && r.Heading.Prefix == "" {
			return errors.New("type " + t.Name + ": region " + r.Kind + " has a heading with no text and no prefix")
		}

		fmt.Fprintf(&b, "{Kind: %s, Level: %d", kindConst(r.Kind), r.Heading.Level)

		if r.Heading.Text != "" {
			fmt.Fprintf(&b, ", Text: %q", strings.ToLower(r.Heading.Text))
		}

		if r.Heading.Prefix != "" {
			fmt.Fprintf(&b, ", Prefix: %q", strings.ToLower(r.Heading.Prefix))
		}

		if r.Parent != "" {
			fmt.Fprintf(&b, ", Parent: %s", kindConst(r.Parent))
		}

		b.WriteString("},\n")
	}

	fmt.Fprintf(&b, `}

// Headings returns the heading table this package infers regions from, for
// a consumer that wants to run a check with the same fallback Parse uses.
// It is a copy, so a caller cannot reshape what Parse does.
func Headings() %[1]s.HeadingSpec {
	out := make(%[1]s.HeadingSpec, len(headings))
	copy(out, headings)

	return out
}
`, kindsPkg)

	return addGo(files, path.Join(t.Package, headingsFile), b.Bytes())
}

// kindConst is the constant a region kind is declared as: "open-questions"
// is kindOpenQuestions.
func kindConst(kind string) string {
	var b strings.Builder

	b.WriteString("kind")

	for _, word := range strings.FieldsFunc(kind, func(r rune) bool { return r == '-' || r == '_' }) {
		b.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}

	return b.String()
}

// genSkeletons writes the marker skeleton of each type that asks for one
// into the core's skeleton directory. A skeleton is markers and nothing
// else, so the file carries no generated-by line: a comment in it would be
// read as part of the schema.
func genSkeletons(schema *Schema, files Files) error {
	for i := range schema.Types {
		t := &schema.Types[i]
		if !t.GenerateSkeleton {
			continue
		}

		core := schema.Core
		if core == nil || core.SkeletonDir == "" {
			return fmt.Errorf("type %q: generate_skeleton needs the core's skeleton_dir", t.Name)
		}

		files[path.Join(core.SkeletonDir, t.Name+".md")] = []byte(Skeleton(core, t))
	}

	return nil
}
