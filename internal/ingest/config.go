package ingest

import (
	"errors"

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
// The checking is doczcfg.Check, which `docz validate` runs too: the decode
// and normalisation doczcfg.Load applies, docz's own validation, the blocks
// that must really be in the file (ParseBytes fills in whatever is missing),
// and, for a private repository, a scope under access. This function only
// picks the finding that keeps the repository out and words it for the
// ingest page, under the queue's codes.
//
// The error is a *ConfigError. Warnings do not keep a repository out.
func CheckConfig(raw []byte, private bool) (cfg doczcfg.Config, warnings []string, err error) {
	cfg, found := doczcfg.Check(raw, doczcfg.CheckOptions{Private: private})

	// What a file is refused for, most basic first: a file that does not
	// parse, then a block that is not there, then a value that is wrong.
	for _, code := range []string{
		finding.CodeConfigUnparseable, finding.CodeConfigBlockMissing, finding.CodeConfigInvalid,
	} {
		for i := range found {
			if found[i].Code == code {
				return doczcfg.Config{}, nil, refusal(&found[i])
			}
		}
	}

	for i := range found {
		// The server knows whether the repository is private, so the
		// CLI's "it would be refused if it were" is not its to repeat.
		if found[i].Severity == finding.Warning && found[i].Code != finding.CodeConfigAccessUnset {
			warnings = append(warnings, found[i].Detail)
		}
	}

	return cfg, warnings, nil
}

// refusal words one finding as the *ConfigError the ingest page shows.
func refusal(f *finding.Finding) *ConfigError {
	const old = "The config may be from an older docz. Add, for example:\n\n"

	switch f.Code {
	case finding.CodeConfigUnparseable:
		return &ConfigError{
			Code: queue.ConfigUnparseable, Message: ".docz.yaml cannot be read: " + f.Detail, Err: errors.New(f.Detail),
		}
	case finding.CodeConfigInvalid:
		return &ConfigError{
			Code: queue.ConfigInvalid, Message: ".docz.yaml is not valid: " + f.Detail, Err: errors.New(f.Detail),
		}
	}

	switch f.Kind {
	case "docs_dir":
		return &ConfigError{
			Code:    queue.ConfigIncomplete,
			Message: ".docz.yaml has no docs_dir. " + old + "docs_dir: docs",
		}
	case "types":
		return &ConfigError{
			Code:    queue.ConfigIncomplete,
			Message: ".docz.yaml has no types: block, or an empty one. " + old + "types:\n  rfc:\n    enabled: true",
		}
	case "access.scopes":
		return &ConfigError{
			Code: queue.AccessMissing,
			Message: "This repository is private and its .docz.yaml does not say who may read it. " +
				"Add an access: block that names a scope. public:read lets everyone who can sign in to docz read it:\n\n" +
				"access:\n  scopes:\n    - " + doczcfg.ScopePublicRead,
		}
	default:
		return &ConfigError{Code: queue.ConfigIncomplete, Message: ".docz.yaml is incomplete: " + f.Detail}
	}
}
