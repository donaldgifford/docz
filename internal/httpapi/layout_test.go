package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/donaldgifford/docz/v3/api"
	"github.com/donaldgifford/docz/v3/internal/authorize"
	"github.com/donaldgifford/docz/v3/internal/store"
	"github.com/donaldgifford/docz/v3/pkg/layout"
)

// layoutDoc is a document carrying a region of every kind a component
// draws, so the layout route's answer exercises every facts schema.
const layoutDoc = `---
id: FW-0005
title: Laid out
status: Draft
author: Jane
created: 2026-03-04
---

# FW-0005: Laid out

<!--docz:overview:start-->
## Overview

A document with one region of every component.

<!--docz:overview:end-->

<!--docz:goals:start-->
### Goals

- One.
<!--docz:goals:end-->
<!--docz:non-goals:start-->
### Non-Goals

- Not this.
<!--docz:non-goals:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- This.
<!--docz:in-scope:end-->
<!--docz:out-of-scope:start-->
### Out of Scope

- Not that.
<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

<!--docz:decision:start-->
## Decision

We use the one layout.
<!--docz:decision:end-->

<!--docz:consequences:start-->
## Consequences

<!--docz:positive:start-->
### Positive

- Good.
<!--docz:positive:end-->
<!--docz:consequences:end-->

<!--docz:alternatives:start-->
## Alternatives Considered

### Alternative A: Do nothing

Cheap.

### Alternative B: The model (chosen)

One model.
<!--docz:alternatives:end-->

<!--docz:risks:start-->
## Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
| --- | --- | --- | --- |
| It breaks | Low | High | Tests |
<!--docz:risks:end-->

<!--docz:criteria:start-->
## Success Criteria

- ` + "`just test`" + ` passes.
<!--docz:criteria:end-->

<!--docz:prerequisites:start-->
## Prerequisites

- Access to the cluster.
<!--docz:prerequisites:end-->

## Implementation Phases

<!--docz:phase:start-->
### Phase 1: Build

<!--docz:tasks:start-->
#### Tasks

- [x] Done.
- [ ] Open.
- [ ] Later. **Deferred** — waits on the CLI.
- [ ] ~~Never~~ — skipped: nothing uses it.
<!--docz:tasks:end-->
<!--docz:criteria:start-->
#### Success Criteria

- It builds.
<!--docz:criteria:end-->
<!--docz:phase:end-->

<!--docz:findings:start-->
## Findings

### It is fast

Measured.
<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Yes, it does.
<!--docz:conclusion:end-->

## Procedures

<!--docz:procedure:start-->
### Procedure 1: Deploy

<!--docz:steps:start-->
1. Build it.
   1. Compile.
<!--docz:steps:end-->
<!--docz:verification:start-->
- It answers.
<!--docz:verification:end-->
<!--docz:rollback:start-->
1. Revert.
<!--docz:rollback:end-->
<!--docz:procedure:end-->

## Troubleshooting

<!--docz:scenario:start-->
### Scenario: It will not start

**Symptom:** Nothing listens.

<!--docz:steps:start-->
1. Read the log.
<!--docz:steps:end-->
<!--docz:scenario:end-->

<!--docz:last-verified:start-->
## Last Verified

| Date | PR | Commit | Verified by | Notes |
| --- | --- | --- | --- | --- |
| 2026-03-04 | #1 | abc1234 | Jane | Fine |
<!--docz:last-verified:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. Which one?

- a. This one (recommended).
- b. That one.

> **Resolved 2026-03-04: (a).** This one.

### 2. And then?

- a. Nothing.
<!--docz:open-questions:end-->
`

// layoutStore is the seeded store with the six built-in types, one corpus
// document of each, and the document of every component.
func layoutStore(t *testing.T) *fakeStore {
	t.Helper()

	st := seededStore()
	st.docs[1] = append(st.docs[1], store.Document{
		ID: 103, RepoID: 1, Type: "frameworks", DocID: "FW-0005", Title: "Laid out",
		Status: validText("Draft"), Path: "docs/frameworks/0005-laid-out.md",
		GitSha: "jkl", ContentHash: "hash5", RawMd: layoutDoc,
	})

	for i, typ := range builtinDocs {
		src, err := os.ReadFile(filepath.Join("..", "..", "pkg", typ.name, "testdata", typ.file))
		if err != nil {
			t.Fatal(err)
		}

		st.types[1] = append(st.types[1], store.DocType{
			ID: int64(20 + i), RepoID: 1, Name: typ.name, Dir: typ.name, IDPrefix: typ.prefix,
			PluralLabel: typ.name, Statuses: json.RawMessage(`["Draft"]`), Aliases: json.RawMessage(`[]`),
		})
		st.docs[1] = append(st.docs[1], store.Document{
			ID: int64(200 + i), RepoID: 1, Type: typ.name, DocID: typ.prefix + "-0001", Title: typ.name,
			Status: validText("Draft"), Path: "docs/" + typ.name + "/0001-x.md",
			GitSha: "sha", ContentHash: "hash", RawMd: string(src),
		})
	}

	return st
}

// builtinDocs is one corpus document per built-in type, with the eyebrow
// label and a component its layout must hold.
var builtinDocs = []struct {
	name, prefix, file, label, component string
}{
	{"rfc", "RFC", "booty-rfc-0001.md", "RFC", layout.Risks},
	{"adr", "ADR", "booty-adr-0001.md", "ADR", layout.Decision},
	{"design", "DESIGN", "docz-design-0014.md", "Design", layout.Cards},
	{"impl", "IMPL", "api-impl-0004.md", "Implementation plan", layout.Phases},
	{"investigation", "INV", "docz-inv-0006.md", "Investigation", layout.Findings},
	{"runbook", "RUNBOOK", "runbook-0001.md", "Runbook", layout.Procedures},
}

// layoutSchema compiles api/layout.schema.json.
func layoutSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(api.LayoutSchema))
	if err != nil {
		t.Fatal(err)
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource("layout.schema.json", doc); err != nil {
		t.Fatal(err)
	}

	sch, err := c.Compile("layout.schema.json")
	if err != nil {
		t.Fatal(err)
	}

	return sch
}

// getLayout fetches a layout, holds the body to the schema, and decodes it.
func getLayout(t *testing.T, srv http.Handler, sch *jsonschema.Schema, path string) layout.Layout {
	t.Helper()

	rec := doGet(t, srv, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body)
	}

	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	if err := sch.Validate(inst); err != nil {
		t.Fatalf("GET %s does not match layout.schema.json:\n%v", path, err)
	}

	var out layout.Layout
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	return out
}

func TestGetDocLayout(t *testing.T) {
	t.Parallel()

	st := layoutStore(t)
	srv := testServer(st, fixedAuthorizer{allowed: authorize.AllowedRepos{1, 2}})
	sch := layoutSchema(t)

	for _, typ := range builtinDocs {
		t.Run(typ.name, func(t *testing.T) {
			t.Parallel()

			id := typ.prefix + "-0001"
			l := getLayout(t, srv, sch, "/api/v1/repos/acme/platform/types/"+typ.name+"/docs/"+id+"/layout")

			if l.SchemaVersion != layout.SchemaVersion || l.Header.Eyebrow != "platform · "+typ.label || l.Header.ID == "" {
				t.Errorf("schema_version %d, header %+v", l.SchemaVersion, l.Header)
			}

			if !slices.ContainsFunc(l.Sections, func(s layout.Section) bool {
				return s.Component == typ.component && s.Facts != nil
			}) {
				t.Errorf("no %s section with facts among %d sections", typ.component, len(l.Sections))
			}
		})
	}

	t.Run("a custom type, by its prefix, with every component", func(t *testing.T) {
		t.Parallel()

		l := getLayout(t, srv, sch, "/api/v1/repos/acme/platform/types/FW/docs/FW-0005/layout")

		if l.Header.Eyebrow != "platform · frameworks" || l.Header.Title != "Laid out" || l.Inferred || len(l.Problems) != 0 {
			t.Errorf("header %+v, inferred %v, problems %+v", l.Header, l.Inferred, l.Problems)
		}

		seen := make(map[string]*layout.Section)
		for i := range l.Sections {
			seen[l.Sections[i].Component] = &l.Sections[i]
		}

		for _, c := range layout.Components() {
			if s := seen[c]; s == nil || c != layout.Text && s.Facts == nil {
				t.Errorf("no %s section with facts", c)
			}
		}

		if c := seen[layout.Phases].Count; c == nil || c.Done != 1 || c.Total != 3 {
			t.Errorf("phases count %+v, want 1 of 3", c)
		}

		if c := seen[layout.Questions].Count; c == nil || c.Done != 1 || c.Total != 2 {
			t.Errorf("questions count %+v, want 1 of 2", c)
		}
	})
}

// TestGetDocLayoutNotFound holds every way a caller may not read a
// document to getDoc's 404.
func TestGetDocLayoutNotFound(t *testing.T) {
	t.Parallel()

	const path = "/api/v1/repos/acme/platform/types/FW/docs/FW-0005/layout"

	hidden := func(st *fakeStore) {
		st.repos[0].HiddenAt = pgtype.Timestamptz{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	}

	for name, tc := range map[string]struct {
		allowed authorize.AllowedRepos
		path    string
		change  func(*fakeStore)
	}{
		"unknown document":      {authorize.AllowedRepos{1}, "/api/v1/repos/acme/platform/types/FW/docs/FW-0099/layout", nil},
		"unknown type":          {authorize.AllowedRepos{1}, "/api/v1/repos/acme/platform/types/nope/docs/FW-0005/layout", nil},
		"another type's id":     {authorize.AllowedRepos{1}, "/api/v1/repos/acme/platform/types/rfc/docs/FW-0005/layout", nil},
		"repo not allowed":      {authorize.AllowedRepos{999}, path, nil},
		"a hidden repository":   {authorize.AllowedRepos{1}, path, hidden},
		"an unknown repository": {authorize.AllowedRepos{1}, "/api/v1/repos/acme/nope/types/FW/docs/FW-0005/layout", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			st := layoutStore(t)
			if tc.change != nil {
				tc.change(st)
			}

			srv := testServer(st, fixedAuthorizer{allowed: tc.allowed})
			if rec := doGet(t, srv, tc.path); rec.Code != http.StatusNotFound {
				t.Errorf("GET %s = %d, want 404", tc.path, rec.Code)
			}
		})
	}
}

// TestGetDocLayoutRefused holds a stored document pkg/layout refuses, one
// with no frontmatter, to a 500 that says nothing of the document: ingest
// parsed every stored document, so the failure is the server's.
func TestGetDocLayoutRefused(t *testing.T) {
	t.Parallel()

	srv := testServer(layoutStore(t), fixedAuthorizer{allowed: authorize.AllowedRepos{1}})

	rec := doGet(t, srv, "/api/v1/repos/acme/platform/types/FW/docs/FW-0001/layout")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("GET layout of a document with no frontmatter = %d, want 500", rec.Code)
	}

	if got := rec.Body.String(); got != `{"error":"internal error"}`+"\n" {
		t.Errorf("body = %s", got)
	}
}
