package config_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/doctemplate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

func TestSchemaVersion(t *testing.T) {
	t.Parallel()

	next := finding.SchemaVersion + 1

	tests := []struct {
		name      string
		yaml      string
		stated    int
		effective int
		want      []string
	}{
		{
			name:      "absent means the first version",
			yaml:      checkBase,
			stated:    finding.FirstSchemaVersion,
			effective: finding.FirstSchemaVersion,
		},
		{
			name:      "the current version",
			yaml:      checkBase + fmt.Sprintf("schema_version: %d\n", finding.SchemaVersion),
			stated:    finding.SchemaVersion,
			effective: finding.SchemaVersion,
		},
		{
			name:      "a version this docz does not know is read at the newest it does",
			yaml:      checkBase + fmt.Sprintf("schema_version: %d\n", next),
			stated:    next,
			effective: finding.SchemaVersion,
			want:      []string{"7 config.schema-version.unknown schema_version"},
		},
		{
			name:      "zero is not a version",
			yaml:      checkBase + "schema_version: 0\n",
			stated:    0,
			effective: finding.FirstSchemaVersion,
			want:      []string{"7 config.invalid schema_version"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, found := config.Check([]byte(tt.yaml), config.CheckOptions{})

			if got := brief(found); !slices.Equal(got, tt.want) {
				t.Errorf("findings = %v, want %v", got, tt.want)
			}

			if cfg.SchemaVersion != tt.stated || cfg.EffectiveSchemaVersion() != tt.effective {
				t.Errorf("version = %d, effective %d; want %d, %d",
					cfg.SchemaVersion, cfg.EffectiveSchemaVersion(), tt.stated, tt.effective)
			}
		})
	}
}

// The unknown version is a warning: a repository ahead of the docz that
// reads it is still read.
func TestSchemaVersion_UnknownIsAWarning(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.SchemaVersion = finding.SchemaVersion + 1

	found := cfg.Validate()
	if err := config.FirstError(found); err != nil {
		t.Fatalf("FirstError = %v, want none", err)
	}

	i := slices.IndexFunc(found, func(f finding.Finding) bool {
		return f.Code == finding.CodeConfigSchemaVersionUnknown
	})
	if i < 0 || found[i].Severity != finding.Warning {
		t.Fatalf("findings = %v, want one config.schema-version.unknown warning", found)
	}
}

// docz init writes the version this docz knows, where a file that states
// none is held to the first.
func TestSchemaVersion_InitWritesTheCurrentOne(t *testing.T) {
	t.Parallel()

	body, err := doctemplate.DefaultConfigYAML()
	if err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf("\nschema_version: %d\n", finding.SchemaVersion)
	if !strings.Contains(body, want) {
		t.Errorf("the generated file has no %q", want)
	}

	cfg, err := config.ParseBytes([]byte(body))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.SchemaVersion != finding.SchemaVersion {
		t.Errorf("SchemaVersion = %d, want %d", cfg.SchemaVersion, finding.SchemaVersion)
	}

	if config.DefaultConfig().SchemaVersion != finding.FirstSchemaVersion {
		t.Errorf("the default is %d, want %d", config.DefaultConfig().SchemaVersion, finding.FirstSchemaVersion)
	}
}
