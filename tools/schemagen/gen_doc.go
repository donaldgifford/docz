package main

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// docFile is the name of the generated model in a type's package.
const docFile = "doc_gen.go"

// commentWidth is the longest line a generated comment holds, less the
// indentation a field's comment sits at.
const commentWidth = 72

// regionPackage is the name the generated switch calls the package of
// Region by. Its path is the schema's, in a go_import block.
const regionPackage = "docparse"

// genDoc writes, for each type that asks, its Doc struct, the struct types
// its nested regions give it, and fillRegions, the switch from a region's
// kind to the field it fills.
func genDoc(schema *Schema, files Files) error {
	for i := range schema.Types {
		t := &schema.Types[i]
		if !t.GenerateDoc {
			continue
		}

		core := schema.Core
		if core == nil || core.Module == "" || core.KindsPackage == "" {
			return fmt.Errorf("type %q: generate_doc needs the core's go_module and kinds_package", t.Name)
		}

		if !slices.ContainsFunc(core.GoImports, func(g GoImport) bool { return g.Name == regionPackage }) {
			return fmt.Errorf("type %q: generate_doc needs a go_import %q, the package of Region", t.Name, regionPackage)
		}

		if err := addDoc(files, core, t); err != nil {
			return err
		}
	}

	return nil
}

// docField is one field of a generated struct.
type docField struct {
	name, typ, doc string
}

func addDoc(files Files, core *Core, t *Type) error {
	kindsPkg := path.Base(core.KindsPackage)

	var body bytes.Buffer

	// The Doc struct: the frontmatter's fields, Inferred, then a field per
	// top-level region that names one.
	fmt.Fprintf(&body, "%stype Doc struct {\n", comment("Doc is "+t.DocComment))

	first := true

	for _, f := range core.Frontmatter {
		if f.GoField == "" {
			continue
		}

		if first {
			body.WriteString("// Frontmatter, as the document's own block has it.\n")

			first = false
		}

		typ := f.GoType
		if typ == "" {
			typ = "string"
		}

		fmt.Fprintf(&body, "%s %s\n", f.GoField, typ)
	}

	if !first {
		body.WriteString("\n")
	}

	body.WriteString(comment("Inferred is true when the document carried no markers and its "+
		"regions came from its headings instead. A consumer surfaces it; the library never logs.") +
		"Inferred bool\n")

	fields, err := regionFields(core, t.Regions)
	if err != nil {
		return fmt.Errorf("type %q: %w", t.Name, err)
	}

	writeFields(&body, fields)
	body.WriteString("}\n\n")

	if err := writeStructs(&body, core, t.Regions); err != nil {
		return fmt.Errorf("type %q: %w", t.Name, err)
	}

	fmt.Fprintf(&body, `// fillRegions sets each field of out that a region fills: the switch from a
// region's kind to its reader. An unclosed region is skipped, and a kind
// with no field, or one Parse walks itself, has no case.
func fillRegions(out *Doc, doc []byte, regions []%s.Region) {
	for _, r := range regions {
		if !r.Closed {
			continue
		}

		body := %s.RegionBytes(doc, r)

		switch r.Kind {
`, regionPackage, kindsPkg)

	if err := writeCases(&body, core, t.Regions, "out"); err != nil {
		return fmt.Errorf("type %q: %w", t.Name, err)
	}

	body.WriteString("}\n}\n}\n")

	var b bytes.Buffer

	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\nimport (\n", path.Base(t.Package))

	// An import for each declared package the file names.
	imports := append([]GoImport{{Name: kindsPkg, Path: core.KindsPackage}}, core.GoImports...)
	for _, imp := range imports {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(imp.Name) + `\.`).Match(body.Bytes()) {
			fmt.Fprintf(&b, "%q\n", path.Join(core.Module, imp.Path))
		}
	}

	b.WriteString(")\n\n")
	b.Write(body.Bytes())

	return addGo(files, path.Join(t.Package, docFile), b.Bytes())
}

// regionFields is the fields a list of sibling regions gives a struct.
func regionFields(core *Core, regions []Region) ([]docField, error) {
	var out []docField

	for i := range regions {
		r := &regions[i]

		// A region with no field of its own is a container, and what is
		// nested in it fills the same struct.
		if r.Field == "" {
			nested, err := regionFields(core, r.Regions)
			if err != nil {
				return nil, err
			}

			out = append(out, nested...)

			continue
		}

		if err := checkWalked(r); err != nil {
			return nil, err
		}

		typ, err := fieldType(core, r)
		if err != nil {
			return nil, err
		}

		out = append(out, docField{name: r.Field, typ: typ, doc: r.Doc})

		if len(r.Also) > 0 && r.FillDoc == "" {
			return nil, fmt.Errorf("region %q: also fields need fill_doc, the function that sets them", r.Kind)
		}

		for j := range r.Also {
			out = append(out, docField{name: r.Also[j].Name, typ: r.Also[j].Type, doc: r.Also[j].Doc})
		}
	}

	return out, nil
}

// checkWalked holds a walked region to what the generator can write for
// it: a field of a stated type and nothing that fills it.
func checkWalked(r *Region) error {
	if !r.Walked {
		return nil
	}

	if r.GoType == "" {
		return fmt.Errorf("region %q: a walked field needs go_type", r.Kind)
	}

	if r.Fill != "" || r.FillDoc != "" || r.Struct != "" || len(r.Also) > 0 {
		return fmt.Errorf("region %q: walked is for a field Parse fills; it takes no fill, fill_doc, struct, or also", r.Kind)
	}

	for i := range r.Regions {
		if r.Regions[i].Field != "" {
			return fmt.Errorf(
				"region %q: names a field under %q, which Parse walks; the walker fills what is nested",
				r.Regions[i].Kind, r.Kind,
			)
		}
	}

	return nil
}

// fieldType is the Go type of the field a region fills: the struct it
// names, the type it states, or its reader's.
func fieldType(core *Core, r *Region) (string, error) {
	switch {
	case r.Struct != "":
		return r.Struct, nil
	case r.GoType != "":
		return r.GoType, nil
	}

	if r.Fill != "" || r.FillDoc != "" {
		// A reader's type still serves a field a function fills, when the
		// function returns what the reader would.
		for i := range core.ReaderGo {
			if core.ReaderGo[i].Reader == r.ReaderName() {
				return core.ReaderGo[i].Type, nil
			}
		}

		return "", fmt.Errorf("region %q: a filled field needs go_type", r.Kind)
	}

	for i := range core.ReaderGo {
		if core.ReaderGo[i].Reader == r.ReaderName() {
			return core.ReaderGo[i].Type, nil
		}
	}

	return "", fmt.Errorf("region %q: reader %q has no reader_go block, and the region names no fill", r.Kind, r.ReaderName())
}

func writeFields(b *bytes.Buffer, fields []docField) {
	for _, f := range fields {
		b.WriteString("\n")

		if f.doc != "" {
			b.WriteString(comment(f.doc))
		}

		fmt.Fprintf(b, "%s %s\n", f.name, f.typ)
	}
}

// writeStructs writes a struct type for each region that names one, at any
// depth.
func writeStructs(b *bytes.Buffer, core *Core, regions []Region) error {
	for i := range regions {
		r := &regions[i]

		if err := writeStruct(b, core, r); err != nil {
			return err
		}

		if err := writeStructs(b, core, r.Regions); err != nil {
			return err
		}
	}

	return nil
}

// writeStruct writes the struct type a region names, if it names one.
func writeStruct(b *bytes.Buffer, core *Core, r *Region) error {
	if r.Struct == "" {
		return nil
	}

	fields, err := regionFields(core, r.Regions)
	if err != nil {
		return err
	}

	if len(fields) == 0 {
		return fmt.Errorf("region %q: struct %s has no field; no nested region names one", r.Kind, r.Struct)
	}

	fmt.Fprintf(b, "%stype %s struct {", comment(r.StructDoc), r.Struct)

	for j, f := range fields {
		if j > 0 || f.doc != "" {
			b.WriteString("\n")
		}

		b.WriteString(comment(f.doc))
		fmt.Fprintf(b, "%s %s\n", f.name, f.typ)
	}

	b.WriteString("}\n\n")

	return nil
}

// writeCases writes a case per region that fills a field. A region with a
// struct fills none itself: its nested regions fill the struct's fields.
func writeCases(b *bytes.Buffer, core *Core, regions []Region, target string) error {
	for i := range regions {
		r := &regions[i]

		if r.Field == "" {
			if err := writeCases(b, core, r.Regions, target); err != nil {
				return err
			}

			continue
		}

		// Parse fills a walked field itself.
		if r.Walked {
			continue
		}

		field := target + "." + r.Field

		if r.Struct != "" {
			if err := writeCases(b, core, r.Regions, field); err != nil {
				return err
			}

			continue
		}

		stmt, err := caseBody(core, r, target, field)
		if err != nil {
			return err
		}

		fmt.Fprintf(b, "case %s:\n%s\n", kindConst(r.Kind), stmt)
	}

	return nil
}

// caseBody is the statement of one region's case: its fill_doc call, or
// its field set from its fill function or its reader's expression.
func caseBody(core *Core, r *Region, target, field string) (string, error) {
	// A field read whole has no place for a nested region's field: the
	// struct is what gives one somewhere to go.
	for j := range r.Regions {
		if r.Regions[j].Field != "" {
			return "", fmt.Errorf(
				"region %q: names a field under %q, which is read whole; give %q a struct",
				r.Regions[j].Kind, r.Kind, r.Kind,
			)
		}
	}

	if r.FillDoc != "" {
		if target != "out" {
			return "", fmt.Errorf("region %q: fill_doc is for a region that fills the Doc itself", r.Kind)
		}

		return r.FillDoc + "(out, body, r)", nil
	}

	if r.Fill != "" {
		return field + " = " + r.Fill + "(body, r)", nil
	}

	for j := range core.ReaderGo {
		if core.ReaderGo[j].Reader == r.ReaderName() {
			return field + " = " + core.ReaderGo[j].Read, nil
		}
	}

	return "", fmt.Errorf("region %q: nothing reads it", r.Kind)
}

// comment renders text as a Go comment, wrapped. Empty text is no comment.
func comment(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}

	var (
		b    strings.Builder
		line int
	)

	b.WriteString("//")

	for _, word := range strings.Fields(text) {
		if line > 0 && line+1+len(word) > commentWidth {
			b.WriteString("\n//")

			line = 0
		}

		b.WriteString(" " + word)

		line += 1 + len(word)
	}

	return b.String() + "\n"
}
