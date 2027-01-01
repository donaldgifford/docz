package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// keyTypes is the closed set of types a configuration key may have.
var keyTypes = []string{keyString, keyBool, keyInt, keyStrings, keyStringMap, keyObject, keyMap}

// keyValidator checks every key block of a config block before the decode:
// its type is one of the set, a key that holds others is an object or a
// map and those two hold at least one, a name is used once beside its
// siblings, and required is one of its two values.
type keyValidator struct{}

// Validate implements hclkit.Validator.
func (keyValidator) Validate(bodies []hcl.Body, ctx *hcl.EvalContext) hcl.Diagnostics {
	var diags hcl.Diagnostics

	for _, body := range bodies {
		syn, ok := body.(*hclsyntax.Body)
		if !ok {
			continue
		}

		for _, block := range syn.Blocks {
			if block.Type == "config" {
				diags = append(diags, checkKeys(block.Body, ctx)...)
			}
		}
	}

	return diags
}

// checkKeys walks a body's key blocks, nested ones too.
func checkKeys(body *hclsyntax.Body, ctx *hcl.EvalContext) hcl.Diagnostics {
	var diags hcl.Diagnostics

	seen := make(map[string]hcl.Range)

	for _, block := range body.Blocks {
		if block.Type != "key" || len(block.Labels) == 0 {
			continue
		}

		name, at := block.Labels[0], block.LabelRanges[0]

		if first, dup := seen[name]; dup {
			diags = append(diags, problem(at, "Duplicate key",
				fmt.Sprintf("Key %q was already declared at %s.", name, first)))
		} else {
			seen[name] = at
		}

		diags = append(diags, checkKey(block, ctx)...)
		diags = append(diags, checkKeys(block.Body, ctx)...)
	}

	return diags
}

// checkKey checks one key block's own attributes against the keys nested in
// it.
func checkKey(block *hclsyntax.Block, ctx *hcl.EvalContext) hcl.Diagnostics {
	var diags hcl.Diagnostics

	name, at := block.Labels[0], block.LabelRanges[0]

	nested := 0

	for _, child := range block.Body.Blocks {
		if child.Type == "key" {
			nested++
		}
	}

	if attr, ok := block.Body.Attributes["type"]; ok {
		if typ, ok := stringValue(attr, ctx); ok {
			holds := typ == keyObject || typ == keyMap

			switch {
			case !slices.Contains(keyTypes, typ):
				diags = append(diags, problem(attr.Expr.Range(), "Unknown key type",
					fmt.Sprintf("Type is %q; it must be one of %s.", typ, strings.Join(keyTypes, ", "))))
			case holds && nested == 0:
				diags = append(diags, problem(at, "Key holds no keys",
					fmt.Sprintf("Key %q is %s %s and declares no key inside it.", name, article(typ), typ)))
			case !holds && nested > 0:
				diags = append(diags, problem(at, "Key cannot hold keys",
					fmt.Sprintf("Key %q is %s %s, and only an object or a map holds keys.", name, article(typ), typ)))
			}
		}
	}

	if attr, ok := block.Body.Attributes["required"]; ok {
		if s, ok := stringValue(attr, ctx); ok && s != requiredAlways && s != requiredPrivate {
			diags = append(diags, problem(attr.Expr.Range(), "Unknown required value",
				fmt.Sprintf("Required is %q; it must be %q or %q.", s, requiredAlways, requiredPrivate)))
		}
	}

	return diags
}

// article is "an" before a vowel and "a" otherwise.
func article(word string) string {
	if word != "" && strings.ContainsRune("aeiou", rune(word[0])) {
		return "an"
	}

	return "a"
}
