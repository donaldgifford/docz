package main

import (
	"bytes"
	"fmt"
	"path"
	"strings"
)

// keysFile is the name of the file the tree of known keys is written to.
const keysFile = "keys_gen.go"

// genKeys writes the config block's keys as Go data into the package the
// block names: the Key type, its constants, and Keys(). A schema set with
// no config block, or one that names no package, writes none.
func genKeys(schema *Schema, files Files) error {
	cfg := schema.Config
	if cfg == nil || cfg.Package == "" {
		return nil
	}

	var b bytes.Buffer

	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\n", path.Base(cfg.Package))
	b.WriteString(keysDecls)
	b.WriteString("// knownKeys is the tree, in the order the schema file lists it.\nvar knownKeys = []Key{\n")
	writeKeys(&b, cfg.Keys)
	b.WriteString("}\n")

	return addGo(files, path.Join(cfg.Package, keysFile), b.Bytes())
}

// writeKeys writes a list of keys as composite literals, nested ones too.
func writeKeys(b *bytes.Buffer, keys []Key) {
	for i := range keys {
		k := &keys[i]

		fmt.Fprintf(b, "{\nName: %q,\nType: %s,\n", k.Name, keyTypeConst(k.Type))

		switch k.Required {
		case requiredAlways:
			b.WriteString("Required: RequiredAlways,\n")
		case requiredPrivate:
			b.WriteString("Required: RequiredPrivate,\n")
		}

		if k.Summary != "" {
			fmt.Fprintf(b, "Summary: %q,\n", k.Summary)
		}

		if len(k.Keys) > 0 {
			b.WriteString("Keys: []Key{\n")
			writeKeys(b, k.Keys)
			b.WriteString("},\n")
		}

		b.WriteString("},\n")
	}
}

// keyTypeConst is the generated constant for a key type: "string_map" is
// KeyStringMap.
func keyTypeConst(typ string) string {
	var b strings.Builder

	b.WriteString("Key")

	for _, word := range strings.Split(typ, "_") {
		if word != "" {
			b.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}

	return b.String()
}

// keysDecls is the file's fixed half: the type, its constants, and the
// accessor.
const keysDecls = `// Key is one key the configuration file may hold.
type Key struct {
	// Name is the key as the file writes it.
	Name string

	// Type is one of the Key* constants.
	Type string

	// Required is empty for a key a file may leave out, RequiredAlways for
	// one every file must write, and RequiredPrivate for one a private
	// repository's file must.
	Required string

	// Summary is one sentence saying what the key holds.
	Summary string

	// Keys is what an object holds, and what each entry of a map holds.
	Keys []Key
}

// The types a key may have.
const (
	KeyString    = "string"
	KeyBool      = "bool"
	KeyInt       = "int"
	KeyStrings   = "strings"    // a list of strings
	KeyStringMap = "string_map" // a map of strings, any name
	KeyObject    = "object"     // the keys nested in it
	KeyMap       = "map"        // any name, each holding the keys nested in it
)

// The values of a key's Required.
const (
	RequiredAlways  = "always"
	RequiredPrivate = "private"
)

// Keys returns every key the configuration file may hold, as a tree. The
// result is a fresh copy each call.
func Keys() []Key {
	return cloneKeys(knownKeys)
}

func cloneKeys(keys []Key) []Key {
	if keys == nil {
		return nil
	}

	out := make([]Key, len(keys))
	for i := range keys {
		out[i] = keys[i]
		out[i].Keys = cloneKeys(keys[i].Keys)
	}

	return out
}

`
