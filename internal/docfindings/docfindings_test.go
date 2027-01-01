package docfindings

import (
	"reflect"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doccheck"
	doczcfg "github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// An accepted ADR with no decision and no consequences: errors and
// warnings from both tiers.
const adrWithErrors = "---\nid: ADR-0001\ntitle: \"A decision\"\nstatus: Accepted\nauthor: A\ncreated: 2026-01-01\n---\n\n" +
	"# ADR 0001. A decision\n\n## Summary\n\nText.\n\n## Decision\n\n## Consequences\n\nProse.\n"

// The server resolves severities at the repository's schema version, as
// docz validate does: its findings are doccheck's at that version, for a
// repository that states none, the current one, and a later one.
func TestCheck_ResolvesAtTheRepositorysVersion(t *testing.T) {
	for _, stated := range []int{0, finding.SchemaVersion, finding.SchemaVersion + 1} {
		cfg := doczcfg.DefaultConfig()
		cfg.SchemaVersion = stated

		got := Check(&cfg, "adr", "docs/adr/0001-a-decision.md", []byte(adrWithErrors))

		version, _ := finding.EffectiveVersion(stated)

		want := doccheck.Check("adr", []byte(adrWithErrors), doccheck.Options{ReadOptions: doccheck.ReadOptions{
			Type:          cfg.Types["adr"],
			Filename:      "docs/adr/0001-a-decision.md",
			MinHeadings:   cfg.TOC.MinHeadings,
			SchemaVersion: version,
		}})

		if len(got) == 0 || len(Errors(got)) == 0 {
			t.Fatalf("schema_version %d: findings = %v, want some errors", stated, got)
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("schema_version %d: findings differ from doccheck's at version %d:\n got %v\nwant %v",
				stated, version, got, want)
		}
	}
}
