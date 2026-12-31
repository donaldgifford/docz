package config

import (
	"errors"
	"fmt"
	"sort"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// The keys a finding is filed under that more than one check names.
const (
	keyDocsDir = "docs_dir"
	keyTypes   = "types"
)

// issue is one thing Validate found, before it is a finding: the key it
// is about and either an error or a warning's wording.
type issue struct {
	// key is the configuration key the issue is about, dotted, as
	// "types.rfc" or "html.theme".
	key string

	// code is the finding's code.
	code string

	// err is set for an error and nil for a warning.
	err error

	// warning is a warning's wording.
	warning string
}

// Validate checks the configuration and returns everything it found, as
// findings. An error is a finding with that severity, as it is for a
// document; a configuration with none is usable.
//
// Every finding's Kind is the key it is about, dotted ("docs_dir",
// "types.rfc", "changelog", "html.theme"), and its Line is zero, since a
// Config does not know the bytes it was read from; Check fills the lines
// in. Each block reports the first thing wrong in it, so two blocks that
// are each wrong give two findings.
func (c *Config) Validate() []finding.Finding {
	issues := c.issues()
	out := make([]finding.Finding, 0, len(issues))

	for _, is := range issues {
		detail := is.warning
		if is.err != nil {
			detail = is.err.Error()
		}

		out = append(out, finding.Finding{
			Code:     is.code,
			Severity: finding.SeverityOf(is.code),
			Kind:     is.key,
			Detail:   detail,
		})
	}

	return out
}

// FirstError returns the first error among findings as an error whose
// text is the finding's detail, and nil when there is none. It is for a
// caller that only asks whether a configuration is usable.
func FirstError(findings []finding.Finding) error {
	for i := range findings {
		if findings[i].Severity == finding.Error {
			return errors.New(findings[i].Detail)
		}
	}

	return nil
}

// issues is Validate's work: every block's check, in a fixed order.
func (c *Config) issues() []issue {
	var out []issue

	if c.DocsDir == "" {
		out = append(out, issue{
			key: keyDocsDir, code: finding.CodeConfigInvalid,
			err: errors.New("docs_dir must not be empty"),
		})
	}

	out = append(out, c.typeIssues()...)

	for _, block := range []struct {
		key   string
		check func() error
	}{
		{keyTypes, c.validateResolution},
		{"changelog", c.validateChangelog},
		{"api", c.validateAPI},
		{"sync", c.validateSync},
		{"access", c.validateAccess},
	} {
		if err := block.check(); err != nil {
			out = append(out, issue{key: block.key, code: finding.CodeConfigInvalid, err: err})
		}
	}

	for _, w := range c.validateHTML() {
		out = append(out, issue{key: "html.theme", code: finding.CodeConfigThemeUnknown, warning: w})
	}

	return out
}

// typeIssues reports each type that is not built in, as a note, and each
// enabled type with no statuses, as an error, in name order.
func (c *Config) typeIssues() []issue {
	builtin := map[string]bool{}
	for _, t := range DocTypeNames() {
		builtin[t] = true
	}

	names := make([]string, 0, len(c.Types))
	for name := range c.Types {
		names = append(names, name)
	}

	sort.Strings(names)

	var out []issue

	for _, name := range names {
		key := keyTypes + "." + name

		if !builtin[name] {
			out = append(out, issue{
				key: key, code: finding.CodeConfigTypeCustom,
				warning: fmt.Sprintf("config declares non-built-in type %q (typo?)", name),
			})
		}

		if c.Types[name].Enabled && len(c.Types[name].Statuses) == 0 {
			out = append(out, issue{
				key: key, code: finding.CodeConfigInvalid,
				err: fmt.Errorf("type %q has no statuses defined", name),
			})
		}
	}

	return out
}
