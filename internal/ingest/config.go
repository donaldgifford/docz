package ingest

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/donaldgifford/docz/v3/internal/queue"
	doczcfg "github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// ConfigError is what CheckConfig returns for a .docz.yaml that cannot be
// ingested. It is the queue's type, since this package imports that one and the
// worker has to recognise it.
type ConfigError = queue.ConfigError

// CheckConfig parses raw .docz.yaml bytes and decides whether docz-api ingests
// the repository they came from (DESIGN-0031 §3). It is the only place that
// decides, so whatever checks a config beforehand agrees with the ingest.
//
// Parsing is doczcfg.ParseBytes: the decode and normalisation doczcfg.Load
// applies, with no file written and no $HOME/.docz.yaml merged. On top of docz's
// own validation, the blocks docz-api cannot do without must really be in the
// file, because ParseBytes fills in whatever is missing. A private repository
// must also say who may read it.
//
// The error is a *ConfigError. Warnings do not keep a repository out.
func CheckConfig(raw []byte, private bool) (cfg doczcfg.Config, warnings []string, err error) {
	cfg, err = doczcfg.ParseBytes(raw)
	if err != nil {
		return doczcfg.Config{}, nil, &ConfigError{
			Code:    queue.ConfigUnparseable,
			Message: ".docz.yaml cannot be read: " + strings.TrimPrefix(err.Error(), "yaml: "),
			Err:     err,
		}
	}

	blocks, err := declaredBlocks(raw)
	if err != nil {
		return doczcfg.Config{}, nil, &ConfigError{
			Code: queue.ConfigUnparseable, Message: ".docz.yaml cannot be read: " + err.Error(), Err: err,
		}
	}
	if err := blocks.require(private); err != nil {
		return doczcfg.Config{}, nil, err
	}

	found := cfg.Validate()
	for i := range found {
		if found[i].Severity == finding.Warning {
			warnings = append(warnings, found[i].Detail)
		}
	}
	if err := doczcfg.FirstError(found); err != nil {
		return doczcfg.Config{}, warnings, &ConfigError{
			Code: queue.ConfigInvalid, Message: ".docz.yaml is not valid: " + err.Error(), Err: err,
		}
	}
	return cfg, warnings, nil
}

// blocks is what a .docz.yaml really declares, before docz fills in defaults.
type blocks struct {
	DocsDir *string        `yaml:"docs_dir"`
	Types   map[string]any `yaml:"types"`
	Access  struct {
		Scopes []string `yaml:"scopes"`
	} `yaml:"access"`
}

func declaredBlocks(raw []byte) (*blocks, error) {
	var b blocks
	if err := yaml.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("read its blocks: %w", err)
	}
	return &b, nil
}

// require returns a *ConfigError for the first required block that is missing,
// naming it and what to add.
func (b *blocks) require(private bool) error {
	const old = "The config may be from an older docz. Add, for example:\n\n"

	if b.DocsDir == nil {
		return &ConfigError{
			Code:    queue.ConfigIncomplete,
			Message: ".docz.yaml has no docs_dir. " + old + "docs_dir: docs",
		}
	}
	if len(b.Types) == 0 {
		return &ConfigError{
			Code:    queue.ConfigIncomplete,
			Message: ".docz.yaml has no types: block, or an empty one. " + old + "types:\n  rfc:\n    enabled: true",
		}
	}
	if private && !b.namesScope() {
		return &ConfigError{
			Code: queue.AccessMissing,
			Message: "This repository is private and its .docz.yaml does not say who may read it. " +
				"Add an access: block that names a scope. public:read lets everyone who can sign in to docz read it:\n\n" +
				"access:\n  scopes:\n    - " + doczcfg.ScopePublicRead,
		}
	}
	return nil
}

// namesScope reports whether the access: block names at least one scope. An
// empty block does not: docz reads it as public:read, which nobody chose.
func (b *blocks) namesScope() bool {
	for _, s := range b.Access.Scopes {
		if strings.TrimSpace(s) != "" {
			return true
		}
	}
	return false
}
