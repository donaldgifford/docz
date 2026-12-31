package main

import (
	"bytes"
	"fmt"
	"path"
	"sort"
)

// kindsFile is the name of the kind catalogue in the check package.
const kindsFile = "catalogue_gen.go"

// kindEntry is what the catalogue says of one kind.
type kindEntry struct {
	singleton bool
	check     string
	from      string
}

// genKinds writes the kind catalogue: for every region kind any type
// declares, whether a parent may hold one or many, and the function that
// checks its content. The functions are hand-written, in the package the
// catalogue is written into. A kind two types declare is one entry, so
// the two must say the same of it.
func genKinds(schema *Schema, files Files) error {
	core := schema.Core
	if core == nil || core.CheckPackage == "" {
		return nil
	}

	entries := make(map[string]kindEntry)

	for _, kind := range core.OwnedKinds {
		entries[kind] = kindEntry{singleton: true, from: jsonKindCore}
	}

	for i := range schema.Types {
		t := &schema.Types[i]
		flat := t.Flatten()

		for j := range flat {
			r := &flat[j]
			next := kindEntry{singleton: !r.Repeat, check: r.Check, from: t.Name}

			if prev, ok := entries[r.Kind]; ok && (prev.singleton != next.singleton || prev.check != next.check) {
				return fmt.Errorf(
					"kind %q: %s and %s disagree on repeat or check, and a kind has one entry in the catalogue",
					r.Kind, prev.from, t.Name,
				)
			}

			entries[r.Kind] = next
		}
	}

	kinds := make([]string, 0, len(entries))
	for kind := range entries {
		kinds = append(kinds, kind)
	}

	sort.Strings(kinds)

	var b bytes.Buffer

	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\n", path.Base(core.CheckPackage))
	b.WriteString(`// catalogue is the kind catalogue: every region kind a type's schema
// declares, and the spans the tool writes itself.
//
// A kind absent from it is well-formedness only: its markers are held to
// pair and nothing more. That is deliberate. An unknown kind is allowed, so
// a repository can mark up something the tool has no opinion about and
// still have the markers checked.
var catalogue = map[string]KindRule{
`)

	for _, kind := range kinds {
		e := entries[kind]

		fmt.Fprintf(&b, "%q: {Singleton: %t", kind, e.singleton)

		if e.check != "" {
			fmt.Fprintf(&b, ", Check: %s", e.check)
		}

		b.WriteString("},\n")
	}

	b.WriteString("}\n")

	return addGo(files, path.Join(core.CheckPackage, kindsFile), b.Bytes())
}
