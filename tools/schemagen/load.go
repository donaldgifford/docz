package main

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"

	"github.com/donaldgifford/hclkit/pkg/hclkit"
)

// Load reads every schema file in dir into one Schema.
//
// The files are appended, not overridden: each declares its own blocks and
// the set is their union. Every problem is reported with its file and line,
// and all of them at once, so a schema with three mistakes takes one run to
// fix.
func Load(dir string) (Schema, error) {
	var schema Schema

	loader := hclkit.New(
		hclkit.WithMergeMode(hclkit.MergeAppend),
		hclkit.WithValidators(ruleValidator{}, readerValidator{}, keyValidator{}),
	)

	if diags := loader.LoadDir(dir, &schema); diags.HasErrors() {
		var sb strings.Builder
		if _, err := diags.WriteTo(&sb); err != nil {
			return Schema{}, fmt.Errorf("render the diagnostics for %s: %w", dir, err)
		}

		return Schema{}, fmt.Errorf("schema in %s is not valid:\n%s", dir, sb.String())
	}

	if schema.Core == nil {
		return Schema{}, fmt.Errorf("schema in %s has no core block", dir)
	}

	if err := checkUnreadRules(&schema); err != nil {
		return Schema{}, fmt.Errorf("schema in %s is not valid: %w", dir, err)
	}

	return schema, nil
}

// ruleValidator checks every rule block before the decode, where a problem
// still has a position.
//
// hclkit's own uniqueness validator reads an attribute, and a rule's code is
// its label, so the uniqueness check is here beside the others: a code used
// twice, a severity that is neither of the two, a version below 1, an empty
// summary or fix, and a rule in a type block whose code does not open with
// that type's prefix.
type ruleValidator struct{}

// Validate implements hclkit.Validator.
func (ruleValidator) Validate(bodies []hcl.Body, ctx *hcl.EvalContext) hcl.Diagnostics {
	var diags hcl.Diagnostics

	check := ruleCheck{seen: make(map[string]hcl.Range), version: setVersion(bodies, ctx), ctx: ctx}

	for _, body := range bodies {
		syn, ok := body.(*hclsyntax.Body)
		if !ok {
			continue
		}

		for _, block := range syn.Blocks {
			switch block.Type {
			case "core":
				diags = append(diags, check.rules(block.Body, "")...)
			case "type":
				diags = append(diags, check.rules(block.Body, typePrefix(block, ctx))...)
			}
		}
	}

	return diags
}

// typePrefix returns the first segment a type block's codes must carry: its
// code_prefix attribute when it has one, else its label.
func typePrefix(block *hclsyntax.Block, ctx *hcl.EvalContext) string {
	if attr, ok := block.Body.Attributes["code_prefix"]; ok {
		if s, ok := stringValue(attr, ctx); ok && s != "" {
			return s
		}
	}

	if len(block.Labels) > 0 {
		return block.Labels[0]
	}

	return ""
}

// ruleCheck is one run of the rule validator: the codes seen so far, and
// the schema set's version, which is zero when the core does not give one
// the validator can read.
type ruleCheck struct {
	seen    map[string]hcl.Range
	version int64
	ctx     *hcl.EvalContext
}

// setVersion reads the core block's version attribute.
func setVersion(bodies []hcl.Body, ctx *hcl.EvalContext) int64 {
	for _, body := range bodies {
		syn, ok := body.(*hclsyntax.Body)
		if !ok {
			continue
		}

		for _, block := range syn.Blocks {
			if block.Type != "core" {
				continue
			}

			if attr, ok := block.Body.Attributes["version"]; ok {
				if n, ok := intValue(attr, ctx); ok {
					return n
				}
			}
		}
	}

	return 0
}

func (c *ruleCheck) rules(body *hclsyntax.Body, prefix string) hcl.Diagnostics {
	var diags hcl.Diagnostics

	seen, ctx := c.seen, c.ctx

	for _, block := range body.Blocks {
		if block.Type != "rule" || len(block.Labels) == 0 {
			continue
		}

		code := block.Labels[0]
		at := block.LabelRanges[0]

		if first, dup := seen[code]; dup {
			diags = append(diags, problem(at, "Duplicate rule code",
				fmt.Sprintf("Code %q was already declared at %s.", code, first)))
		} else {
			seen[code] = at
		}

		if prefix != "" && !strings.HasPrefix(code, prefix+".") {
			diags = append(diags, problem(at, "Rule code outside its type",
				fmt.Sprintf("Code %q is in a type whose codes open with %q.", code, prefix+".")))
		}

		diags = append(diags, checkRuleAttributes(block, c.version, ctx)...)
	}

	return diags
}

func checkRuleAttributes(block *hclsyntax.Block, version int64, ctx *hcl.EvalContext) hcl.Diagnostics {
	var diags hcl.Diagnostics

	if attr, ok := block.Body.Attributes["severity"]; ok {
		if s, ok := stringValue(attr, ctx); ok && s != severityError && s != severityWarning {
			diags = append(diags, problem(attr.Expr.Range(), "Unknown severity",
				fmt.Sprintf("Severity is %q; it must be %q or %q.", s, severityError, severityWarning)))
		}
	}

	if attr, ok := block.Body.Attributes["since"]; ok {
		if n, ok := intValue(attr, ctx); ok {
			switch {
			case n < 1:
				diags = append(diags, problem(attr.Expr.Range(), "Schema version below 1",
					"A rule's since is the schema version it arrived in, and the first version is 1."))
			case version > 0 && n > version:
				diags = append(diags, problem(attr.Expr.Range(), "Schema version not reached",
					fmt.Sprintf("The rule arrives in version %d and the schema set's version is %d.", n, version)))
			}
		}
	}

	for _, name := range []string{"summary", "fix"} {
		attr, ok := block.Body.Attributes[name]
		if !ok {
			continue
		}

		if s, ok := stringValue(attr, ctx); ok && strings.TrimSpace(s) == "" {
			diags = append(diags, problem(attr.Expr.Range(), "Empty "+name,
				"Every rule says what is wrong and what to do about it."))
		}
	}

	return diags
}

// stringValue evaluates an attribute that should hold a string. A value that
// does not evaluate, or is not a string, is left for the decode to report.
func stringValue(attr *hclsyntax.Attribute, ctx *hcl.EvalContext) (string, bool) {
	val, diags := attr.Expr.Value(ctx)
	if diags.HasErrors() || !val.IsKnown() || val.IsNull() || val.Type().FriendlyName() != "string" {
		return "", false
	}

	return val.AsString(), true
}

// intValue evaluates an attribute that should hold a whole number.
func intValue(attr *hclsyntax.Attribute, ctx *hcl.EvalContext) (int64, bool) {
	val, diags := attr.Expr.Value(ctx)
	if diags.HasErrors() || !val.IsKnown() || val.IsNull() || val.Type().FriendlyName() != "number" {
		return 0, false
	}

	n, _ := val.AsBigFloat().Int64()

	return n, true
}

func problem(at hcl.Range, summary, detail string) *hcl.Diagnostic {
	return &hcl.Diagnostic{Severity: hcl.DiagError, Summary: summary, Detail: detail, Subject: &at}
}
