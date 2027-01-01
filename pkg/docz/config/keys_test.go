package config

import (
	"reflect"
	"strings"
	"testing"
)

// TestKeys_AreTheStructs holds the generated tree to Config's yaml tags:
// every top-level key is a field and every field is a key.
func TestKeys_AreTheStructs(t *testing.T) {
	t.Parallel()

	fields := map[string]bool{}

	typ := reflect.TypeFor[Config]()
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("yaml"), ",")
		if name != "" && name != "-" {
			fields[name] = true
		}
	}

	keys := Keys()
	for i := range keys {
		if !fields[keys[i].Name] {
			t.Errorf("key %q is no field of Config", keys[i].Name)
		}

		delete(fields, keys[i].Name)
	}

	for name := range fields {
		t.Errorf("Config's %q is not in Keys()", name)
	}
}

func TestKeys_RequiredAndCopy(t *testing.T) {
	t.Parallel()

	required := map[string]string{}

	var walk func(prefix string, keys []Key)

	walk = func(prefix string, keys []Key) {
		for i := range keys {
			if keys[i].Required != "" {
				required[prefix+keys[i].Name] = keys[i].Required
			}

			walk(prefix+keys[i].Name+".", keys[i].Keys)
		}
	}

	walk("", Keys())

	want := map[string]string{
		"docs_dir":      RequiredAlways,
		"types":         RequiredAlways,
		"access.scopes": RequiredPrivate,
	}
	if !reflect.DeepEqual(required, want) {
		t.Errorf("required keys = %v, want %v", required, want)
	}

	first := Keys()
	first[0].Name = "changed"
	first[1].Keys[0].Name = "changed"

	if again := Keys(); again[0].Name == "changed" || again[1].Keys[0].Name == "changed" {
		t.Error("Keys() returned the package's own slice")
	}
}
