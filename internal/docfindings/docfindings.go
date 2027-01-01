// Package docfindings checks one stored or fetched document against the
// configuration of the repository it came from. The ingest runs it to log
// the documents that have errors, and the layout endpoint runs it to list
// those errors beside the sections, so the two cannot disagree about what
// is wrong with a document.
//
// It holds no rule. The checking is pkg/doccheck, which docz validate runs
// too; this package only gathers what that call needs from a repository's
// configuration.
package docfindings

import (
	"encoding/json"
	"sort"

	"github.com/donaldgifford/docz/v3/pkg/doccheck"
	doczcfg "github.com/donaldgifford/docz/v3/pkg/docz/config"
	doczdoc "github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// Check returns every finding for a document of the named type, against
// the repository's own configuration: the type's statuses, id prefix and
// width, and the ToC threshold. The schema is the one the document names
// in its frontmatter, or the type's own; the server has no checkout, so
// it is the skeleton docz embeds and never a repository's override.
func Check(cfg *doczcfg.Config, typeName, path string, content []byte) []finding.Finding {
	name := typeName

	if fm, err := doczdoc.ParseFrontmatter(content); err == nil && fm.Schema != "" {
		name = fm.Schema
	}

	return doccheck.Check(name, content, doccheck.Options{ReadOptions: doccheck.ReadOptions{
		Type:        cfg.Types[typeName],
		Filename:    path,
		MinHeadings: cfg.TOC.MinHeadings,
		// The repository's version, so the server lowers a newer rule as
		// docz validate does.
		SchemaVersion: cfg.EffectiveSchemaVersion(),
	}})
}

// Errors returns the findings that are errors, in the order given.
func Errors(found []finding.Finding) []finding.Finding {
	var out []finding.Finding

	for i := range found {
		if found[i].Severity == finding.Error {
			out = append(out, found[i])
		}
	}

	return out
}

// Codes returns the distinct codes among findings, sorted.
func Codes(found []finding.Finding) []string {
	seen := make(map[string]bool, len(found))

	var out []string

	for i := range found {
		if !seen[found[i].Code] {
			seen[found[i].Code] = true
			out = append(out, found[i].Code)
		}
	}

	sort.Strings(out)

	return out
}

// ConfigFromSnapshot reads the configuration a repository row stores, the
// JSON of the Config its last ingest parsed. A snapshot that does not
// decode gives the default configuration, so a document is still checked,
// against docz's own statuses.
func ConfigFromSnapshot(snapshot json.RawMessage) doczcfg.Config {
	cfg := doczcfg.DefaultConfig()

	var stored doczcfg.Config
	if len(snapshot) == 0 || json.Unmarshal(snapshot, &stored) != nil || len(stored.Types) == 0 {
		return cfg
	}

	return stored
}
