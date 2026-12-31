package layout_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/layout"
)

// front is nine lines, so a component document's first line is line 10.
const front = "---\nid: X-0001\ntitle: A document\nstatus: Draft\nauthor: Test\ncreated: 2026-03-04\n---\n\n# X-0001: A document\n"

// doc is a component document: its lines, joined.
func doc(lines ...string) []byte {
	return []byte(front + strings.Join(lines, "\n") + "\n")
}

// componentDocs is one small document per component that has facts, with
// the facts and the count its one section must carry.
var componentDocs = []struct {
	component string
	src       []byte
	facts     string
	count     string
}{
	{
		component: layout.Phases,
		src: doc(
			"<!--docz:phase:start-->", // 10
			"### Phase 2B: Build",
			"",
			"<!--docz:tasks:start-->",
			"#### Tasks",
			"", // 15
			"- [x] Done.",
			"- [ ] Open,",
			"  on two lines.",
			"- [ ] Later. **Deferred** — waits on the CLI.",
			"- [ ] ~~Never~~ — skipped: nothing uses it.", // 20
			"<!--docz:tasks:end-->",
			"<!--docz:criteria:start-->",
			"- It builds.",
			"<!--docz:criteria:end-->",
			"<!--docz:phase:end-->", // 25
		),
		facts: `{"phases":{"phases":[{"token":"2B","title":"Build","line":11,"lines":{"start":11,"end":24},"done":1,"total":3,"tasks":[{"id":"2B.1","state":"done","lines":{"start":16,"end":16}},{"id":"2B.2","state":"open","lines":{"start":17,"end":18}},{"id":"2B.3","state":"deferred","note":"waits on the CLI.","lines":{"start":19,"end":19}},{"id":"2B.4","state":"skipped","note":"nothing uses it.","lines":{"start":20,"end":20}}],"task_lists":[{"start":14,"end":20}],"criteria":[{"start":23,"end":23}]}]}}`,
		count: `{"done":1,"total":3}`,
	},
	{
		component: layout.Questions,
		src: doc(
			"<!--docz:open-questions:start-->", // 10
			"## Open Questions",
			"",
			"### 1. Which one?",
			"",
			"- a. This one (recommended).", // 15
			"- b. That one.",
			"",
			"> **Resolved 2026-03-04: (a).** This one.",
			"> It is simpler.",
			"", // 20
			"> **Revised 2026-03-05.** Still this one.",
			"",
			"### 2. And then?",
			"",
			"- a. Nothing.", // 25
			"<!--docz:open-questions:end-->",
		),
		facts: `{"questions":{"questions":[{"number":1,"title":"Which one?","line":13,"lines":{"start":13,"end":22},"options":[{"letter":"a","line":15,"recommended":true},{"letter":"b","line":16,"recommended":false}],"resolved":{"choice":"a","date":"2026-03-04","line":18},"resolutions":[{"start":18,"end":19},{"start":21,"end":21}]},{"number":2,"title":"And then?","line":23,"lines":{"start":23,"end":25},"options":[{"letter":"a","line":25,"recommended":false}],"resolutions":[]}]}}`,
		count: `{"done":1,"total":2}`,
	},
	{
		component: layout.Cards,
		src: doc(
			"<!--docz:goals:start-->", // 10
			"### Goals",
			"",
			"- One.",
			"<!--docz:goals:end-->",
			"<!--docz:non-goals:start-->", // 15
			"- Not this.",
			"<!--docz:non-goals:end-->",
		),
		facts: `{"cards":{"cards":[{"kind":"goals","variant":"ok","label":"Goals","lines":{"start":11,"end":13},"heading":11},{"kind":"non-goals","variant":"neutral","label":"Non-goals","lines":{"start":16,"end":16},"heading":0}]}}`,
		count: `null`,
	},
	{
		component: layout.Scope,
		src: doc(
			"<!--docz:scope:start-->", // 10
			"## Scope",
			"",
			"<!--docz:in-scope:start-->",
			"### In Scope",
			"- This.", // 15
			"<!--docz:in-scope:end-->",
			"<!--docz:out-of-scope:start-->",
			"- Not that.",
			"<!--docz:out-of-scope:end-->",
			"<!--docz:scope:end-->", // 20
		),
		facts: `{"scope":{"cards":[{"kind":"in-scope","variant":"ok","label":"In scope","lines":{"start":14,"end":15},"heading":14},{"kind":"out-of-scope","variant":"bad","label":"Out of scope","lines":{"start":18,"end":18},"heading":0}]}}`,
		count: `null`,
	},
	{
		component: layout.Decision,
		src: doc(
			"<!--docz:decision:start-->", // 10
			"## Decision",
			"",
			"<!-- What was decided. -->",
			"",
			"We use the one layout.", // 15
			"",
			"More about it.",
			"<!--docz:decision:end-->",
		),
		facts: `{"decision":{"line":15}}`,
		count: `null`,
	},
	{
		component: layout.Consequences,
		src: doc(
			"<!--docz:consequences:start-->", // 10
			"## Consequences",
			"<!--docz:positive:start-->",
			"### Positive",
			"- Good.",
			"<!--docz:positive:end-->", // 15
			"<!--docz:negative:start-->",
			"### Negative",
			"- Bad.",
			"<!--docz:negative:end-->",
			"<!--docz:neutral:start-->", // 20
			"- Neither.",
			"<!--docz:neutral:end-->",
			"<!--docz:consequences:end-->",
		),
		facts: `{"consequences":{"cards":[{"kind":"positive","variant":"ok","label":"Positive","lines":{"start":13,"end":14},"heading":13},{"kind":"negative","variant":"bad","label":"Negative","lines":{"start":17,"end":18},"heading":17},{"kind":"neutral","variant":"neutral","label":"Neutral","lines":{"start":21,"end":21},"heading":0}]}}`,
		count: `null`,
	},
	{
		component: layout.Alternatives,
		src: doc(
			"<!--docz:alternatives:start-->", // 10
			"## Alternatives Considered",
			"",
			"### Alternative A: Do nothing",
			"",
			"Cheap.", // 15
			"",
			"### Alternative B: The layout model (chosen)",
			"",
			"One model.",
			"<!--docz:alternatives:end-->", // 20
		),
		facts: `{"alternatives":{"form":"sections","alternatives":[{"line":13,"lines":{"start":13,"end":16},"chosen":false},{"line":17,"lines":{"start":17,"end":19},"chosen":true}]}}`,
		count: `null`,
	},
	{
		component: layout.Alternatives,
		src: doc(
			"<!--docz:alternatives:start-->", // 10
			"## Alternatives Considered",
			"",
			"- **Do nothing.** Cheap.",
			"- **The layout model.** Chosen: one model.",
			"<!--docz:alternatives:end-->", // 15
		),
		facts: `{"alternatives":{"form":"items","alternatives":[{"line":13,"lines":{"start":13,"end":13},"chosen":false},{"line":14,"lines":{"start":14,"end":14},"chosen":true}]}}`,
		count: `null`,
	},
	{
		component: layout.Risks,
		src: doc(
			"<!--docz:risks:start-->", // 10
			"## Risks and Mitigations",
			"",
			"| Risk | Likelihood | Impact | Mitigation |",
			"| --- | --- | --- | --- |",
			"| It breaks | Low | High | Tests |", // 15
			"| It is slow | Medium | Low | A benchmark |",
			"<!--docz:risks:end-->",
		),
		facts: `{"risks":{"tables":[{"line":13,"rows":2}]}}`,
		count: `null`,
	},
	{
		component: layout.Criteria,
		src: doc(
			"<!--docz:criteria:start-->", // 10
			"## Success Criteria",
			"",
			"- `just test` passes.",
			"- A reader finds the page.",
			"<!--docz:criteria:end-->", // 15
		),
		facts: `{"criteria":{"criteria":[{"line":13,"executable":true},{"line":14,"executable":false}]}}`,
		count: `null`,
	},
	{
		component: layout.Checklist,
		src: doc(
			"<!--docz:prerequisites:start-->", // 10
			"## Prerequisites",
			"",
			"- Access to the cluster.",
			"  - Through the VPN.",
			"- The CLI.", // 15
			"<!--docz:prerequisites:end-->",
		),
		facts: `{"checklist":{"items":[13,15]}}`,
		count: `null`,
	},
	{
		component: layout.Findings,
		src: doc(
			"<!--docz:findings:start-->", // 10
			"## Findings",
			"",
			"Two things.",
			"",
			"### It is fast", // 15
			"",
			"Measured.",
			"",
			"### It is small",
			"", // 20
			"Counted.",
			"<!--docz:findings:end-->",
		),
		facts: `{"findings":{"findings":[{"title":"It is fast","line":15,"lines":{"start":15,"end":18}},{"title":"It is small","line":19,"lines":{"start":19,"end":21}}]}}`,
		count: `null`,
	},
	{
		component: layout.Verdict,
		src: doc(
			"<!--docz:conclusion:start-->", // 10
			"## Conclusion",
			"",
			"**Answer:** No, not as it stands.",
			"",
			"It needs work.", // 15
			"<!--docz:conclusion:end-->",
		),
		facts: `{"verdict":{"line":13,"verdict":"no"}}`,
		count: `null`,
	},
	{
		component: layout.Procedures,
		src: doc(
			"<!--docz:procedure:start-->", // 10
			"### Procedure 2B: Deploy",
			"",
			"<!--docz:steps:start-->",
			"1. Build it.",
			"   1. Compile.", // 15
			"2. Ship it.",
			"<!--docz:steps:end-->",
			"<!--docz:verification:start-->",
			"- It answers.",
			"<!--docz:verification:end-->", // 20
			"<!--docz:rollback:start-->",
			"1. Revert.",
			"<!--docz:rollback:end-->",
			"<!--docz:procedure:end-->",
		),
		facts: `{"procedures":{"procedures":[{"token":"2B","title":"Deploy","line":11,"lines":{"start":11,"end":23},"steps":[{"id":"2B.1","lines":{"start":14,"end":15},"children":[{"id":"2B.1.1","lines":{"start":15,"end":15},"children":[]}]},{"id":"2B.2","lines":{"start":16,"end":16},"children":[]}],"rollback":[{"id":"2B.R1","lines":{"start":22,"end":22},"children":[]}],"step_lists":[{"start":14,"end":16}],"verification":[{"start":19,"end":19}],"rollback_lists":[{"start":22,"end":22}]}]}}`,
		count: `null`,
	},
	{
		component: layout.Scenarios,
		src: doc(
			"<!--docz:scenario:start-->", // 10
			"### Scenario: It will not start",
			"",
			"**Alert:** `Down`",
			"",
			"<!--docz:steps:start-->", // 15
			"1. Read the log.",
			"<!--docz:steps:end-->",
			"<!--docz:scenario:end-->",
		),
		facts: `{"scenarios":{"scenarios":[{"index":1,"name":"It will not start","line":11,"lines":{"start":11,"end":17},"steps":[{"id":"S1.1","lines":{"start":16,"end":16},"children":[]}],"step_lists":[{"start":16,"end":16}]}]}}`,
		count: `null`,
	},
	{
		component: layout.LastVerified,
		src: doc(
			"<!--docz:last-verified:start-->", // 10
			"## Last Verified",
			"",
			"| Date | PR | Commit | Verified by | Notes |",
			"| --- | --- | --- | --- | --- |",
			"| 2026-03-04 | #1 | abc1234 | Test | Fine |", // 15
			"<!--docz:last-verified:end-->",
		),
		facts: `{"last_verified":{"line":13}}`,
		count: `null`,
	},
}

// TestComponentFacts builds one small document per component and holds
// its one section to the component, the facts, and the count.
func TestComponentFacts(t *testing.T) {
	t.Parallel()

	seen := make(map[string]bool)

	for _, tt := range componentDocs {
		seen[tt.component] = true

		t.Run(tt.component, func(t *testing.T) {
			t.Parallel()

			l, err := layout.Build(tt.src, layout.Options{})
			if err != nil {
				t.Fatal(err)
			}

			if len(l.Sections) != 1 || len(l.Problems) != 0 {
				t.Fatalf("%d sections and problems %+v, want one section and none", len(l.Sections), l.Problems)
			}

			sec := &l.Sections[0]
			if sec.Component != tt.component {
				t.Fatalf("component %q, want %q", sec.Component, tt.component)
			}

			check(t, tt.src, &l)

			if got := compact(t, sec.Facts); got != tt.facts {
				t.Errorf("facts\n got %s\nwant %s", got, tt.facts)
			}

			if got := compact(t, sec.Count); got != tt.count {
				t.Errorf("count\n got %s\nwant %s", got, tt.count)
			}
		})
	}

	for _, c := range layout.Components() {
		if c != layout.Text && !seen[c] {
			t.Errorf("component %s has no document", c)
		}
	}
}

func compact(t *testing.T, v any) string {
	t.Helper()

	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	return string(out)
}

// TestGoldensCoverEveryComponent holds the corpus to a section of every
// component with facts, so each has a golden a surface can be read
// against.
func TestGoldensCoverEveryComponent(t *testing.T) {
	t.Parallel()

	seen := make(map[string]bool)

	for path, typ := range corpus(t) {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		l, err := layout.Build(src, options(typ))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}

		for i := range l.Sections {
			if l.Sections[i].Facts != nil {
				seen[l.Sections[i].Component] = true
			}
		}
	}

	for _, c := range layout.Components() {
		if c != layout.Text && !seen[c] {
			t.Errorf("no document in the corpus has a %s section with facts", c)
		}
	}
}
