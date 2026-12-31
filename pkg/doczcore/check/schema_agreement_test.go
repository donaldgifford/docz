package check

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/api/schema"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// schemaRegion is a region as api/schema's generated files carry it.
type schemaRegion struct {
	Kind    string         `json:"kind"`
	Reader  string         `json:"reader"`
	Columns []string       `json:"columns"`
	Repeat  bool           `json:"repeat"`
	Regions []schemaRegion `json:"regions"`
}

type checkFunc = func(region []byte, at docparse.Region) []finding.Finding

// readerChecks is the content rule each reader goes with. A reader with
// more than one has kinds whose rule says the same thing in the kind's own
// words (criteria are bullets, steps are numbered); a reader with none is
// read by a type package or not at all.
var readerChecks = map[string][]checkFunc{
	"text":       nil,
	"field":      nil,
	"decisions":  nil,
	"items":      {checkItems, checkCriteria},
	"ordered":    {checkOrderedList, checkSteps},
	"checklist":  {checkTasks},
	"questions":  {checkOpenQuestions},
	"references": {checkReferences},
}

// TestSchemaAgreesWithTheKindCatalogue holds every region of every type's
// schema to this package's catalogue: the kind is in it, repeat is the
// opposite of Singleton, and the reader is the one its Check reads. A
// table's columns are held by running the Check: a table with the schema's
// columns passes, and the same table without any one of them does not.
func TestSchemaAgreesWithTheKindCatalogue(t *testing.T) {
	t.Parallel()

	seen := 0

	for _, name := range schema.Names() {
		raw, err := schema.Type(name)
		if err != nil {
			t.Fatal(err)
		}

		var typed struct {
			Regions []schemaRegion `json:"regions"`
		}

		if err := json.Unmarshal(raw, &typed); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		var walk func(regions []schemaRegion)

		walk = func(regions []schemaRegion) {
			for i := range regions {
				seen++

				agree(t, name, &regions[i])
				walk(regions[i].Regions)
			}
		}

		walk(typed.Regions)
	}

	if seen == 0 {
		t.Fatal("read no region from api/schema")
	}
}

func agree(t *testing.T, typ string, r *schemaRegion) {
	t.Helper()

	rule, ok := catalogue[r.Kind]
	if !ok {
		t.Errorf("%s: kind %q is not in the catalogue", typ, r.Kind)

		return
	}

	if r.Repeat == rule.Singleton {
		t.Errorf("%s: %q has repeat = %v and Singleton = %v", typ, r.Kind, r.Repeat, rule.Singleton)
	}

	if r.Reader == "table" {
		agreeTable(t, typ, r, rule.Check)

		return
	}

	want, known := readerChecks[r.Reader]
	if !known {
		t.Errorf("%s: %q names reader %q, which this test has no rule for", typ, r.Kind, r.Reader)

		return
	}

	if rule.Check == nil {
		if len(want) != 0 {
			t.Errorf("%s: %q is read as %s and has no Check", typ, r.Kind, r.Reader)
		}

		return
	}

	got := reflect.ValueOf(rule.Check).Pointer()
	if !slices.ContainsFunc(want, func(f checkFunc) bool { return reflect.ValueOf(f).Pointer() == got }) {
		t.Errorf("%s: %q is read as %s, which is not what its Check reads", typ, r.Kind, r.Reader)
	}
}

func agreeTable(t *testing.T, typ string, r *schemaRegion, check checkFunc) {
	t.Helper()

	if check == nil {
		t.Errorf("%s: %q is read as a table and has no Check", typ, r.Kind)

		return
	}

	columnFindings := func(columns []string) int {
		table := "## Heading\n\n| " + strings.Join(columns, " | ") + " |\n|" +
			strings.Repeat(" --- |", len(columns)) + "\n|" + strings.Repeat(" x |", len(columns)) + "\n"

		n := 0

		for _, f := range check([]byte(table), docparse.Region{Kind: r.Kind, Start: 1}) {
			if f.Code == finding.CodeContentTableColumns {
				n++
			}
		}

		return n
	}

	if n := columnFindings(r.Columns); n != 0 {
		t.Errorf("%s: a %q table with the schema's columns %v has a column finding", typ, r.Kind, r.Columns)
	}

	for i := range r.Columns {
		without := slices.Delete(slices.Clone(r.Columns), i, i+1)
		// A table has to keep one column to be a table at all.
		without = append(without, "Other")

		if n := columnFindings(without); n == 0 {
			t.Errorf("%s: a %q table without %q has no column finding", typ, r.Kind, r.Columns[i])
		}
	}
}
