package main

import (
	_ "embed"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"

	"github.com/donaldgifford/hclkit/pkg/hclkit"
	"github.com/donaldgifford/hclkit/pkg/hclkit/validate"
)

// readersFile is the closed set of readers, declared in HCL so hclkit's
// reference validator can resolve a region's reader against it.
//
//go:embed readers.hcl
var readersFile []byte

const readersFilename = "readers.hcl"

// readerText is the reader of a region that names none.
const readerText = "text"

// Reader is one way a region's content is read.
type Reader struct {
	Name string `hcl:"name,label"`

	// Options are the region attributes this reader takes.
	Options []string `hcl:"options,optional"`

	// MustRead says a region with content this reader reads nothing from
	// is a finding, so one rule in the schema names the reader as the one
	// it is the unread rule of.
	MustRead bool `hcl:"must_read,optional"`
}

// readerSet is the shape of readers.hcl.
type readerSet struct {
	Readers []Reader `hcl:"reader,block"`
}

// Readers returns the closed set of readers, ordered by name.
func Readers() ([]Reader, error) {
	var set readerSet

	if diags := hclkit.New().LoadBytes(readersFilename, readersFile, &set); diags.HasErrors() {
		var sb strings.Builder
		if _, err := diags.WriteTo(&sb); err != nil {
			return nil, fmt.Errorf("render the diagnostics for %s: %w", readersFilename, err)
		}

		return nil, fmt.Errorf("%s is not valid:\n%s", readersFilename, sb.String())
	}

	sort.Slice(set.Readers, func(i, j int) bool { return set.Readers[i].Name < set.Readers[j].Name })

	return set.Readers, nil
}

// regionOptions are the region attributes that belong to a reader. Any
// other region attribute is the region's own.
var regionOptions = []string{"columns", "fields"}

// readerValidator holds every region's reader to the closed set, and its
// options to the ones that reader takes.
//
// The first half is hclkit's reference validator, given the schema files'
// bodies and the generator's own declarations together: a reader attribute
// anywhere must name a declared reader block. The second half is here
// because it is about two attributes of one block, which a reference
// validator does not see.
type readerValidator struct{}

// Validate implements hclkit.Validator.
func (readerValidator) Validate(bodies []hcl.Body, ctx *hcl.EvalContext) hcl.Diagnostics {
	declared, diags := hclsyntax.ParseConfig(readersFile, readersFilename, hcl.InitialPos)
	if diags.HasErrors() {
		return diags
	}

	readers, err := Readers()
	if err != nil {
		return hcl.Diagnostics{{Severity: hcl.DiagError, Summary: "Reader set is not valid", Detail: err.Error()}}
	}

	options := make(map[string][]string, len(readers))
	for i := range readers {
		options[readers[i].Name] = readers[i].Options
	}

	all := append(slices.Clone(bodies), declared.Body)
	diags = append(diags, validate.NewRefValidator("reader", "reader").Validate(all, ctx)...)
	// A rule's unread attribute names the reader it is the unread rule of.
	diags = append(diags, validate.NewRefValidator("unread", "reader").Validate(all, ctx)...)

	for _, body := range bodies {
		syn, ok := body.(*hclsyntax.Body)
		if !ok {
			continue
		}

		for _, block := range syn.Blocks {
			if block.Type == "type" {
				diags = append(diags, checkRegionOptions(block.Body, options, ctx)...)
			}
		}
	}

	return diags
}

// checkRegionOptions walks a body's region blocks, nested ones too.
func checkRegionOptions(body *hclsyntax.Body, options map[string][]string, ctx *hcl.EvalContext) hcl.Diagnostics {
	var diags hcl.Diagnostics

	for _, block := range body.Blocks {
		if block.Type != "region" {
			continue
		}

		reader := readerText
		if attr, ok := block.Body.Attributes["reader"]; ok {
			if s, ok := stringValue(attr, ctx); ok {
				reader = s
			}
		}

		takes, known := options[reader]

		for _, name := range regionOptions {
			attr, set := block.Body.Attributes[name]

			switch {
			case set && known && !slices.Contains(takes, name):
				diags = append(diags, problem(attr.NameRange, "Option of another reader",
					fmt.Sprintf("The %q reader does not take %q.", reader, name)))
			case !set && slices.Contains(takes, name):
				diags = append(diags, problem(block.DefRange(), "Reader option missing",
					fmt.Sprintf("The %q reader needs %q.", reader, name)))
			}
		}

		diags = append(diags, checkRegionOptions(block.Body, options, ctx)...)
	}

	return diags
}

// checkUnreadRules holds the schema to one unread rule for each reader that
// must read and that a region names, at most one for any reader, and none
// for a reader that need not read. It runs after the decode: a reader with
// no rule is nowhere in the files, so it has no position.
func checkUnreadRules(schema *Schema) error {
	readers, err := Readers()
	if err != nil {
		return err
	}

	rules := make(map[string][]string)
	for _, e := range schema.entries() {
		if e.Unread != "" {
			rules[e.Unread] = append(rules[e.Unread], e.Code)
		}
	}

	used := make(map[string]bool)

	for i := range schema.Types {
		flat := schema.Types[i].Flatten()
		for j := range flat {
			used[flat[j].ReaderName()] = true
		}
	}

	var problems []string

	for i := range readers {
		name, codes := readers[i].Name, rules[readers[i].Name]

		switch {
		case readers[i].MustRead && used[name] && len(codes) == 0:
			problems = append(problems, fmt.Sprintf("reader %q has no unread rule", name))
		case readers[i].MustRead && len(codes) > 1:
			problems = append(problems,
				fmt.Sprintf("reader %q has %d unread rules: %s", name, len(codes), strings.Join(codes, ", ")))
		case !readers[i].MustRead && len(codes) > 0:
			problems = append(problems,
				fmt.Sprintf("reader %q need not read, and %s is its unread rule", name, strings.Join(codes, ", ")))
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("the unread rules do not cover the readers: %s", strings.Join(problems, "; "))
	}

	return nil
}

// unreadRule returns the code of a reader's unread rule, or empty.
func (s *Schema) unreadRule(reader string) string {
	for _, e := range s.entries() {
		if e.Unread == reader {
			return e.Code
		}
	}

	return ""
}
