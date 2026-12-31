package layout

import (
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// cards reads a run of goals and non-goals regions: a card for each.
func (b *builder) cards(sec *Section) bool {
	out := make([]Card, 0, len(sec.Regions))

	for _, lr := range sec.Regions {
		variant, label := VariantOK, "Goals"
		if lr.Kind == "non-goals" {
			variant, label = VariantNeutral, "Non-goals"
		}

		out = append(out, b.card(lr.Kind, variant, label, lr.Body, lr.Lines.End))
	}

	sec.Facts = &Facts{Cards: &CardsFacts{Cards: out}}

	return true
}

// scope reads an IMPL's scope: a card for each of the in-scope and
// out-of-scope regions.
func (b *builder) scope(sec *Section) bool {
	cards := b.childCards(sec, map[string]cardStyle{
		"in-scope":     {VariantOK, "In scope"},
		"out-of-scope": {VariantBad, "Out of scope"},
	})
	if cards == nil {
		return false
	}

	sec.Facts = &Facts{Scope: cards}

	return true
}

// tablesIn are the pipe tables whose header row is on lines from through
// through.
func (b *builder) tablesIn(from, through int) []docparse.Table {
	if b.tables == nil {
		b.tables = docparse.Tables(b.body)
		if b.tables == nil {
			b.tables = []docparse.Table{}
		}
	}

	var out []docparse.Table

	for _, t := range b.tables {
		if t.Line >= from && t.Line <= through {
			out = append(out, t)
		}
	}

	return out
}

// risks reads a risks section: its tables, whose cells a surface tints.
func (b *builder) risks(sec *Section) bool {
	facts := &RisksFacts{Tables: []Table{}}

	for _, t := range b.tablesIn(sec.Regions[0].Body, sec.Lines.End) {
		facts.Tables = append(facts.Tables, Table{Line: t.Line, Rows: len(t.Rows)})
	}

	sec.Facts = &Facts{Risks: facts}

	return true
}

// criteria reads the success criteria kinds finds.
func (b *builder) criteria(sec *Section) bool {
	var out []Criterion

	for _, lr := range sec.Regions {
		r, ok := b.region(lr)
		if !ok {
			continue
		}

		for _, c := range kinds.ShiftCriteria(kinds.Criteria(kinds.RegionBytes(b.body, r)), r) {
			out = append(out, Criterion{Line: c.Line, Executable: c.Executable})
		}
	}

	if len(out) == 0 {
		return false
	}

	sec.Facts = &Facts{Criteria: &CriteriaFacts{Criteria: out}}

	return true
}

// checklist reads a region drawn as open tasks: the lines of its list
// items that are nested under no other.
func (b *builder) checklist(sec *Section) bool {
	if b.items == nil {
		b.items = docparse.ListItems(b.body)
		if b.items == nil {
			b.items = []docparse.ListItem{}
		}
	}

	var in []docparse.ListItem

	indent := -1

	for _, it := range b.items {
		if it.Line < sec.Regions[0].Body || it.Line > sec.Lines.End {
			continue
		}

		in = append(in, it)

		if indent < 0 || it.Indent < indent {
			indent = it.Indent
		}
	}

	if len(in) == 0 {
		return false
	}

	facts := &ChecklistFacts{Items: make([]int, 0, len(in))}

	for _, it := range in {
		if it.Indent == indent {
			facts.Items = append(facts.Items, it.Line)
		}
	}

	sec.Facts = &Facts{Checklist: facts}

	return true
}

// lastVerified reads a runbook's Last Verified region: its table's line.
func (b *builder) lastVerified(sec *Section) bool {
	facts := &LastVerifiedFacts{}

	if ts := b.tablesIn(sec.Regions[0].Body, sec.Lines.End); len(ts) > 0 {
		facts.Line = ts[0].Line
	}

	sec.Facts = &Facts{LastVerified: facts}

	return true
}
