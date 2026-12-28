package ingest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/internal/queue"
)

func TestCheckConfig(t *testing.T) {
	t.Parallel()

	const (
		base   = "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n"
		public = "access:\n  scopes: [public:read]\n"
	)
	tests := []struct {
		name    string
		yaml    string
		private bool
		want    queue.ConfigCode // "" means ingested
		message string           // a part of the message, when refused
	}{
		{"public", base, false, "", ""},
		{"public with a scope", base + "access:\n  scopes: [team:read]\n", false, "", ""},
		{"private with public:read", base + public, true, "", ""},
		{"private with a team scope", base + "access:\n  scopes: [team:read]\n", true, "", ""},
		{"private without access", base, true, queue.AccessMissing, "access:\n  scopes:\n    - public:read"},
		{"private with an empty access", base + "access: {}\n", true, queue.AccessMissing, "private"},
		{"private with no scopes", base + "access:\n  scopes: []\n", true, queue.AccessMissing, "private"},
		{"private with a blank scope", base + "access:\n  scopes: [\"  \"]\n", true, queue.AccessMissing, "private"},
		{"public with an empty access", base + "access: {}\n", false, "", ""},
		{"empty file", "", false, queue.ConfigIncomplete, "docs_dir: docs"},
		{"no docs_dir", "types:\n  rfc:\n    enabled: true\n", false, queue.ConfigIncomplete, "docs_dir"},
		{"null docs_dir", "docs_dir:\ntypes:\n  rfc:\n    enabled: true\n", false, queue.ConfigIncomplete, "docs_dir"},
		{"blank docs_dir", "docs_dir: \"\"\ntypes:\n  rfc:\n    enabled: true\n", false, queue.ConfigInvalid, "docs_dir"},
		{"no types", "docs_dir: docs\n", false, queue.ConfigIncomplete, "types:\n  rfc:"},
		{"null types", "docs_dir: docs\ntypes:\n", false, queue.ConfigIncomplete, "types:"},
		{"empty types", "docs_dir: docs\ntypes: {}\n", false, queue.ConfigIncomplete, "types:"},
		{"not YAML", "docs_dir: [docs\n", false, queue.ConfigUnparseable, "line"},
		{"duplicate keys", "docs_dir: docs\ndocs_dir: other\n" + base, false, queue.ConfigUnparseable, "docs_dir"},
		{"types of the wrong kind", "docs_dir: docs\ntypes: [rfc]\n", false, queue.ConfigUnparseable, "line 2"},
		{
			"custom type without statuses",
			base + "  notes:\n    enabled: true\n    dir: notes\n    id_prefix: NOTE\n",
			false,
			queue.ConfigInvalid,
			"notes",
		},
		{"bad scope", base + "access:\n  scopes: [team:write]\n", false, queue.ConfigInvalid, "team:write"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, _, err := CheckConfig([]byte(tt.yaml), tt.private)

			if tt.want == "" {
				if err != nil {
					t.Fatalf("CheckConfig() = %v, want no error", err)
				}
				if cfg.DocsDir != "docs" {
					t.Errorf("DocsDir = %q, want docs", cfg.DocsDir)
				}
				return
			}
			var cfgErr *ConfigError
			if !errors.As(err, &cfgErr) {
				t.Fatalf("CheckConfig() = %v, want a *ConfigError", err)
			}
			if cfgErr.Code != tt.want {
				t.Errorf("Code = %q, want %q (%s)", cfgErr.Code, tt.want, cfgErr.Message)
			}
			if !strings.Contains(cfgErr.Message, tt.message) {
				t.Errorf("Message = %q, want it to hold %q", cfgErr.Message, tt.message)
			}
		})
	}
}

func TestCheckConfigWarnings(t *testing.T) {
	t.Parallel()

	raw := "docs_dir: docs\ntypes:\n  plan:\n    enabled: true\n    dir: plan\n    id_prefix: PLAN\n    statuses: [Draft]\n"
	_, warnings, err := CheckConfig([]byte(raw), false)
	if err != nil {
		t.Fatalf("CheckConfig: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "plan") {
		t.Errorf("warnings = %q, want one about plan", warnings)
	}
}

// A refused config must cost no file reads.
func TestRunRefusesConfigBeforeReadingFiles(t *testing.T) {
	t.Parallel()

	read := false
	svc := NewService(nil, fakeFetcher{
		snap:      &RepoSnapshot{ConfigYAML: []byte("docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n")},
		private:   true,
		filesRead: &read,
	}, nil)

	_, err := svc.Run(context.Background(), 1, "acme", "secret")

	var cfgErr *ConfigError
	if !errors.As(err, &cfgErr) || cfgErr.Code != queue.AccessMissing {
		t.Errorf("Run() = %v, want access_missing", err)
	}
	if read {
		t.Error("files were read for a config that is refused")
	}
}
