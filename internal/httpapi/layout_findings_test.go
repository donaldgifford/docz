package httpapi

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/internal/store"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/layout"
)

// unreadQuestions is a design whose Open Questions section is written in a
// shape docz reads nothing from: a heading that is not numbered.
const unreadQuestions = `---
id: DESIGN-0001
title: "A design"
status: Draft
author: Test
created: 2026-01-01
---
<!-- markdownlint-disable-file MD025 MD041 -->

# DESIGN 0001: A design

<!--docz:overview:start-->
## Overview

What this is.
<!--docz:overview:end-->

<!--docz:open-questions:start-->
## Open Questions

### Q1. Which store?

- Postgres
- SQLite
<!--docz:open-questions:end-->
`

// TestBuildLayout_ProblemsHoldTheDocumentsErrors is IMPL-0038 Phase 4's
// server test, the layout half: an unread Open Questions section is in the
// layout's problems under its code, with the finding's detail and line.
func TestBuildLayout_ProblemsHoldTheDocumentsErrors(t *testing.T) {
	t.Parallel()

	repo := store.Repo{Name: "docz"}
	doc := store.Document{Type: "design", Path: "docs/design/0001-a-design.md", RawMd: unreadQuestions}

	out, err := buildLayout(&repo, &doc)
	if err != nil {
		t.Fatal(err)
	}

	var got *layout.Problem

	for i := range out.Problems {
		if out.Problems[i].Code == finding.CodeOpenQuestionsUnread {
			got = &out.Problems[i]
		}
	}

	if got == nil {
		t.Fatalf("problems = %+v, want one coded %s", out.Problems, finding.CodeOpenQuestionsUnread)
	}

	before, _, ok := strings.Cut(unreadQuestions, "<!--docz:open-questions:start-->")
	if !ok {
		t.Fatal("the fixture has no open-questions region")
	}

	wantLine := 1 + strings.Count(before, "\n")
	if got.Message == "" || got.Line < wantLine || got.Line > wantLine+3 {
		t.Errorf("problem = %+v, want a message and a line at the section (%d)", got, wantLine)
	}

	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(raw, []byte(`"code":"`+finding.CodeOpenQuestionsUnread+`"`)) {
		t.Errorf("the JSON carries no code:\n%s", raw)
	}

	// Warnings are not problems: only an error costs a reader something.
	for i := range out.Problems {
		if p := &out.Problems[i]; p.Code != "" && finding.SeverityOf(p.Code) != finding.Error {
			t.Errorf("problem %+v is not an error finding", p)
		}
	}
}

// TestBuildLayout_IsBuildPlusCodedProblems holds the endpoint's layout,
// for every corpus document of every type, to pkg/layout's with the
// findings added and nothing else changed: with the coded problems taken
// out again the two are the same bytes, so a document with no error has
// the layout it had before.
func TestBuildLayout_IsBuildPlusCodedProblems(t *testing.T) {
	t.Parallel()

	checked, clean := 0, 0

	for _, typeName := range []string{"rfc", "adr", "design", "impl", "investigation", "runbook"} {
		paths, err := filepath.Glob(filepath.Join("..", "..", "pkg", typeName, "testdata", "*.md"))
		if err != nil {
			t.Fatal(err)
		}

		for _, path := range paths {
			if strings.EqualFold(filepath.Base(path), "README.md") || strings.HasSuffix(path, ".orig.md") {
				continue
			}

			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			repo := store.Repo{Name: "docz"}
			// No path: a corpus file is not named as docz names a document,
			// and the filename rule would make every one of them an error.
			doc := store.Document{Type: typeName, RawMd: string(raw)}

			want, err := layout.Build(raw, layout.Options{Spec: headingSpec(typeName), Type: typeName, Site: repo.Name})
			if err != nil {
				continue
			}

			got, err := buildLayout(&repo, &doc)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}

			checked++

			if len(got.Problems) == len(want.Problems) {
				clean++
			}

			kept := got.Problems[:0:0]

			for i := range got.Problems {
				if got.Problems[i].Code == "" {
					kept = append(kept, got.Problems[i])
				}
			}

			if kept == nil {
				kept = []layout.Problem{}
			}

			if want.Problems == nil {
				want.Problems = []layout.Problem{}
			}

			got.Problems = kept

			gotJSON, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}

			wantJSON, err := json.Marshal(want)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(gotJSON, wantJSON) {
				t.Errorf("%s: the layout differs from pkg/layout's beyond its coded problems", path)
			}
		}
	}

	if checked == 0 || clean == 0 {
		t.Fatalf("checked %d documents, %d with no error; want some of each", checked, clean)
	}
}

// TestDocumentErrors_AreCachedByContentAndConfig: a second request for
// the same version of a document does not check it again, and a change to
// the content or to the repository's configuration does.
func TestDocumentErrors_AreCachedByContentAndConfig(t *testing.T) {
	t.Parallel()

	repo := store.Repo{Name: "docz"}
	doc := store.Document{Type: "design", Path: "docs/design/0001-cache.md", RawMd: unreadQuestions}

	first := documentErrors(&repo, &doc)
	if len(first) == 0 {
		t.Fatal("no errors for a document with an unread section")
	}

	if again := documentErrors(&repo, &doc); &again[0] != &first[0] {
		t.Error("the second call checked the document again")
	}

	fixed := doc
	fixed.RawMd = strings.Replace(unreadQuestions, "### Q1. Which store?", "### 1. Which store?", 1)
	fixed.RawMd = strings.Replace(fixed.RawMd, "- Postgres\n- SQLite", "- a. Postgres\n- b. SQLite", 1)

	for _, f := range documentErrors(&repo, &fixed) {
		if f.Code == finding.CodeOpenQuestionsUnread {
			t.Error("a changed document got the old document's findings")
		}
	}

	// A status this configuration does not list is an error the default
	// configuration does not report.
	strict := repo
	strict.ConfigSnapshot = json.RawMessage(
		`{"docs_dir":"docs","types":{"design":{"enabled":true,"dir":"design","id_prefix":"DESIGN","id_width":4,"statuses":["Approved"]}}}`)

	var status bool

	for _, f := range documentErrors(&strict, &doc) {
		status = status || f.Code == finding.CodeFrontmatterStatus
	}

	if !status {
		t.Error("a changed configuration got the old configuration's findings")
	}
}
