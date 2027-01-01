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

// checkBase is a file with every block a repository must write.
const checkBase = "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\naccess:\n  scopes: [public:read]\n"

// brief renders findings as "line code kind" for a comparison.
func brief(found []finding.Finding) []string {
	out := make([]string, 0, len(found))
	for i := range found {
		out = append(out, fmt.Sprintf("%d %s %s", found[i].Line, found[i].Code, found[i].Kind))
	}

	return out
}

func TestCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		yaml    string
		private bool
		want    []string
	}{
		{name: "nothing wrong", yaml: checkBase},
		{
			name: "an unknown top-level key",
			yaml: checkBase + "typez:\n  rfc: {}\n",
			want: []string{"7 config.key.unknown typez"},
		},
		{
			name: "an unknown nested key",
			yaml: checkBase + "wiki:\n  auto_update: true\n  plugns: []\nsync:\n  confluence:\n    mermaid:\n      veiwer: off\n",
			want: []string{"9 config.key.unknown wiki.plugns", "13 config.key.unknown sync.confluence.mermaid.veiwer"},
		},
		{
			name: "a custom type is no finding and a key under it is",
			yaml: "docs_dir: docs\ntypes:\n  notes:\n    enabled: true\n    dir: notes\n    id_prefix: NOTE\n" +
				"    statuses: [Draft]\n    colour: blue\naccess:\n  scopes: [public:read]\n",
			want: []string{"8 config.key.unknown types.notes.colour"},
		},
		{
			name: "plan",
			yaml: "docs_dir: docs\ntypes:\n  plan:\n    enabled: true\n    dir: plan\n    id_prefix: PLAN\n" +
				"    statuses: [Draft]\naccess:\n  scopes: [public:read]\n",
			want: []string{"3 config.type.removed types.plan"},
		},
		{
			name: "two errors at once",
			yaml: "docs_dir: \"\"\ntypes:\n  rfc:\n    enabled: true\naccess:\n  scopes: [team:write]\n",
			want: []string{"1 config.invalid docs_dir", "5 config.invalid access"},
		},
		{
			name: "typez, plan, and an unknown theme",
			yaml: "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n  plan:\n    enabled: false\n" +
				"typez: {}\nhtml:\n  theme: papre\naccess:\n  scopes: [public:read]\n",
			want: []string{
				"5 config.type.removed types.plan",
				"7 config.key.unknown typez",
				"9 config.theme.unknown html.theme",
			},
		},
		{
			name: "no docs_dir",
			yaml: "types:\n  rfc:\n    enabled: true\naccess:\n  scopes: [public:read]\n",
			want: []string{"0 config.block.missing docs_dir"},
		},
		{
			name: "a null docs_dir",
			yaml: "docs_dir:\ntypes:\n  rfc:\n    enabled: true\naccess:\n  scopes: [public:read]\n",
			want: []string{"1 config.block.missing docs_dir"},
		},
		{
			name: "no types",
			yaml: "docs_dir: docs\naccess:\n  scopes: [public:read]\n",
			want: []string{"0 config.block.missing types"},
		},
		{
			name: "empty types",
			yaml: "docs_dir: docs\ntypes: {}\naccess:\n  scopes: [public:read]\n",
			want: []string{"2 config.block.missing types"},
		},
		{
			name: "no access is a warning for a caller that cannot know",
			yaml: "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n",
			want: []string{"0 config.access.unset access.scopes"},
		},
		{
			name:    "no access is an error for a private repository",
			yaml:    "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\n",
			private: true,
			want:    []string{"0 config.block.missing access.scopes"},
		},
		{
			name:    "a blank scope names nothing",
			yaml:    "docs_dir: docs\ntypes:\n  rfc:\n    enabled: true\naccess:\n  scopes: [\"  \"]\n",
			private: true,
			want:    []string{"6 config.block.missing access.scopes"},
		},
		{
			name: "an empty file",
			yaml: "",
			want: []string{
				"0 config.access.unset access.scopes",
				"0 config.block.missing docs_dir",
				"0 config.block.missing types",
			},
		},
		{
			name: "not YAML",
			yaml: "docs_dir: [docs\n",
			want: []string{"1 config.unparseable "},
		},
		{
			name: "a key written twice",
			yaml: "docs_dir: docs\ndocs_dir: other\n",
			want: []string{"2 config.unparseable "},
		},
		{
			name: "a value of the wrong type",
			yaml: "docs_dir: docs\ntypes: [rfc]\n",
			want: []string{"2 config.unparseable "},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, found := config.Check([]byte(tt.yaml), config.CheckOptions{Private: tt.private})
			if got := brief(found); !slices.Equal(got, tt.want) {
				t.Errorf("Check() =\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(tt.want, "\n  "))
			}

			for i := range found {
				if found[i].Severity != finding.SeverityOf(found[i].Code) || found[i].Detail == "" {
					t.Errorf("finding %+v: wrong severity or no detail", found[i])
				}
			}
		})
	}
}

// TestCheck_Severities pins Open Question 5: a block every repository must
// write is an error, and a missing scope is a warning until the caller
// says the repository is private.
func TestCheck_Severities(t *testing.T) {
	t.Parallel()

	for code, want := range map[string]finding.Severity{
		finding.CodeConfigBlockMissing: finding.Error,
		finding.CodeConfigAccessUnset:  finding.Warning,
		finding.CodeConfigInvalid:      finding.Error,
		finding.CodeConfigUnparseable:  finding.Error,
		finding.CodeConfigKeyUnknown:   finding.Warning,
		finding.CodeConfigTypeRemoved:  finding.Warning,
		finding.CodeConfigTypeCustom:   finding.Warning,
		finding.CodeConfigThemeUnknown: finding.Warning,
	} {
		if got := finding.SeverityOf(code); got != want {
			t.Errorf("SeverityOf(%s) = %v, want %v", code, got, want)
		}
	}
}

func TestCheck_SuggestsTheNearestKey(t *testing.T) {
	t.Parallel()

	_, found := config.Check([]byte(checkBase+"typez: {}\nzzzzzz: 1\n"), config.CheckOptions{})
	if len(found) != 2 {
		t.Fatalf("Check() = %v, want two findings", found)
	}

	if want := "typez is not a key docz reads; did you mean types?"; found[0].Detail != want {
		t.Errorf("detail = %q, want %q", found[0].Detail, want)
	}

	if want := "zzzzzz is not a key docz reads"; found[1].Detail != want {
		t.Errorf("detail = %q, want %q", found[1].Detail, want)
	}
}

// TestCheck_ReturnsTheParsedConfig holds Check's Config to ParseBytes's.
func TestCheck_ReturnsTheParsedConfig(t *testing.T) {
	t.Parallel()

	raw := []byte(checkBase + "toc:\n  min_headings: 7\n")

	cfg, found := config.Check(raw, config.CheckOptions{})
	if len(found) != 0 {
		t.Fatalf("Check() = %v, want none", found)
	}

	if cfg.TOC.MinHeadings != 7 || cfg.DocsDir != "docs" {
		t.Errorf("Check() config = min_headings %d, docs_dir %q", cfg.TOC.MinHeadings, cfg.DocsDir)
	}

	broken, found := config.Check([]byte("docs_dir: [docs\n"), config.CheckOptions{})
	if len(found) != 1 || broken.DocsDir != config.DefaultConfig().DocsDir {
		t.Errorf("Check() of a broken file = %q, %v; want the default and one finding", broken.DocsDir, found)
	}
}

// TestCheck_WhatInitWrites holds the file docz init writes to no finding,
// for a private repository too.
func TestCheck_WhatInitWrites(t *testing.T) {
	t.Parallel()

	body, err := doctemplate.DefaultConfigYAML()
	if err != nil {
		t.Fatal(err)
	}

	if _, found := config.Check([]byte(body), config.CheckOptions{Private: true}); len(found) != 0 {
		t.Errorf("Check() = %v, want none", brief(found))
	}
}
