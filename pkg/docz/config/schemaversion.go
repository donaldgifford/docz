package config

import (
	"fmt"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// keySchemaVersion is the key a schema version finding is about.
const keySchemaVersion = "schema_version"

// EffectiveSchemaVersion is the schema version to resolve this
// repository's severities at: the one it states, the first when it states
// none, and the newest this docz knows when it states a later one, which
// Validate reports as config.schema-version.unknown.
func (c *Config) EffectiveSchemaVersion() int {
	version, _ := finding.EffectiveVersion(c.SchemaVersion)

	return version
}

// validateSchemaVersion is the error for a version below the first. Zero
// is one too: a file that leaves the key out decodes onto the default, so
// a zero here was written.
func (c *Config) validateSchemaVersion() error {
	if c.SchemaVersion < finding.FirstSchemaVersion {
		return fmt.Errorf("schema_version must be %d or more, got %d",
			finding.FirstSchemaVersion, c.SchemaVersion)
	}

	return nil
}

// unknownSchemaVersion is the warning for a version this docz does not
// know, and nil for one it does.
func (c *Config) unknownSchemaVersion() []issue {
	if _, known := finding.EffectiveVersion(c.SchemaVersion); known {
		return nil
	}

	return []issue{{found: finding.Finding{
		Code:     finding.CodeConfigSchemaVersionUnknown,
		Severity: finding.SeverityOf(finding.CodeConfigSchemaVersionUnknown),
		Kind:     keySchemaVersion,
		Detail: fmt.Sprintf(
			"schema_version %d is newer than this docz knows (%d); the repository is read at %d",
			c.SchemaVersion, finding.SchemaVersion, finding.SchemaVersion),
	}}}
}
