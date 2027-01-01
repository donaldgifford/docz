package ingest

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/internal/store"
	doczcfg "github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// unreadDesign is a design whose Open Questions section docz reads nothing
// from; its detail quotes the heading, which the log line must not.
const unreadDesign = "---\nid: DESIGN-0001\ntitle: \"A design\"\nstatus: Draft\nauthor: Test\ncreated: 2026-01-01\n---\n\n" +
	"# DESIGN 0001: A design\n\n<!--docz:overview:start-->\n## Overview\n\nWhat this is.\n<!--docz:overview:end-->\n\n" +
	"<!--docz:open-questions:start-->\n## Open Questions\n\n### Q1. Which secretstore?\n\n- Postgres\n- SQLite\n" +
	"<!--docz:open-questions:end-->\n"

// TestLogDocumentErrors is IMPL-0038 Phase 4's server test, the ingest
// half: one line for a document with errors, holding the repository, the
// path, the count, and the codes, and nothing the document says.
func TestLogDocumentErrors(t *testing.T) {
	t.Parallel()

	cfg := doczcfg.DefaultConfig()

	docs, err := buildDocuments(&cfg, []BlobEntry{
		{Path: "docs/design/0001-a-design.md", Content: []byte(unreadDesign)},
	})
	if err != nil || len(docs) != 1 {
		t.Fatalf("buildDocuments = %v, %v; want one document", docs, err)
	}

	// A document with nothing wrong with it is not mentioned.
	docs = append(docs, store.DocumentInput{Type: "frameworks", Path: "docs/frameworks/0001-ok.md", RawMD: "---\nid: FW-0001\n---\n"})

	var out bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	logDocumentErrors(context.Background(), logger, "acme/widgets", &cfg, docs)

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("wrote %d lines, want one:\n%s", len(lines), out.String())
	}

	line := lines[0]

	for _, want := range []string{
		"level=WARN", `msg="document has errors"`, "repo=acme/widgets",
		"path=docs/design/0001-a-design.md", "errors=", finding.CodeOpenQuestionsUnread,
	} {
		if !strings.Contains(line, want) {
			t.Errorf("line lacks %q:\n%s", want, line)
		}
	}

	// The detail quotes the heading; the line holds codes only.
	if strings.Contains(line, "secretstore") || strings.Contains(line, "Which") {
		t.Errorf("the line quotes the document:\n%s", line)
	}
}
