package check

import (
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// unreadCodes runs a kind's Check over a region and returns its codes.
func unreadCodes(t *testing.T, kind, region string) []string {
	t.Helper()

	rule, ok := catalogue[kind]
	if !ok || rule.Check == nil {
		t.Fatalf("kind %q has no Check", kind)
	}

	found := rule.Check([]byte(region), docparse.Region{Kind: kind, Start: 10})
	codes := make([]string, 0, len(found))

	for _, f := range found {
		if f.Line < 10 {
			t.Errorf("%s: line %d is before the region", f.Code, f.Line)
		}

		if f.Severity != finding.SeverityOf(f.Code) {
			t.Errorf("%s: severity %v is not the catalogue's", f.Code, f.Severity)
		}

		codes = append(codes, f.Code)
	}

	return codes
}

func TestUnreadRules(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, kind, region string
		want               []string
	}{
		{
			name:   "tasks written as prose",
			kind:   "tasks",
			region: "#### Tasks\n\nWire the parser, then the tests.\n",
			want:   []string{finding.CodeChecklistUnread},
		},
		{
			name:   "tasks written as a table",
			kind:   "tasks",
			region: "#### Tasks\n\n| Task | Done |\n| --- | --- |\n| Parser | yes |\n",
			want:   []string{finding.CodeChecklistUnread},
		},
		{
			name:   "tasks with nothing written yet",
			kind:   "tasks",
			region: "#### Tasks\n\n<!-- one checkbox per task -->\n",
		},
		{
			name:   "tasks as checkboxes",
			kind:   "tasks",
			region: "#### Tasks\n\n- [ ] Wire the parser\n- [x] Test it\n",
		},
		{
			// A list that is not checkboxes is the older rule's, and one
			// finding says it.
			name:   "tasks as plain bullets",
			kind:   "tasks",
			region: "#### Tasks\n\n- Wire the parser\n",
			want:   []string{finding.CodeTasksNotCheckbox},
		},
		{
			name:   "an approach written as prose",
			kind:   "approach",
			region: "## Approach\n\nRead the logs and then bisect.\n",
			want:   []string{finding.CodeOrderedUnread},
		},
		{
			name:   "an approach with nothing written yet",
			kind:   "approach",
			region: "## Approach\n\n<!-- numbered steps -->\n",
		},
		{
			name:   "an approach as numbered steps",
			kind:   "approach",
			region: "## Approach\n\n1. Read the logs\n2. Bisect\n",
		},
		{
			name:   "an approach as bullets",
			kind:   "approach",
			region: "## Approach\n\n- Read the logs\n",
			want:   []string{finding.CodeContentNotOrdered},
		},
		{
			name:   "runbook steps written as prose",
			kind:   "steps",
			region: "#### Steps\n\nRestart the service and watch the queue.\n",
			want:   []string{finding.CodeOrderedUnread},
		},
		{
			name:   "runbook steps as bullets",
			kind:   "steps",
			region: "#### Steps\n\n- Restart the service\n",
			want:   []string{finding.CodeStepsNotOrdered},
		},
		{
			name:   "runbook steps with nothing written yet",
			kind:   "steps",
			region: "#### Steps\n\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := unreadCodes(t, tc.kind, tc.region)
			if len(got) != len(tc.want) {
				t.Fatalf("codes = %v, want %v", got, tc.want)
			}

			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("codes = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestFieldsUnread(t *testing.T) {
	t.Parallel()

	at := docparse.Region{Kind: "conclusion", Start: 40}

	for _, tc := range []struct {
		name, region string
		labels       []string
		want         bool
	}{
		{"prose and no label", "## Conclusion\n\nIt was the cache.\n", []string{"Answer"}, true},
		{"the label with a value", "## Conclusion\n\n**Answer:** Yes\n", []string{"Answer"}, false},
		{"the label written the other way", "## Conclusion\n\n**Answer**: Yes\n", []string{"Answer"}, false},
		// The template's own line: found, with nothing after it.
		{"the label with no value", "## Conclusion\n\n**Answer:** <!-- Yes / No -->\n", []string{"Answer"}, false},
		{"nothing written", "## Conclusion\n\n<!-- the answer -->\n", []string{"Answer"}, false},
		{"one label of two", "## Overview\n\n**Owner:** platform\n", []string{"Service", "Owner"}, false},
		{"neither label of two", "## Overview\n\nThe billing queue.\n", []string{"Service", "Owner"}, true},
		{"no labels to read", "## Overview\n\nThe billing queue.\n", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := FieldsUnread([]byte(tc.region), at, tc.labels...)
			if (len(got) == 1) != tc.want {
				t.Fatalf("FieldsUnread = %v, want a finding: %v", got, tc.want)
			}

			if !tc.want {
				return
			}

			f := got[0]
			if f.Code != finding.CodeFieldUnread || f.Severity != finding.Warning || f.Line != 40 || f.Kind != "conclusion" {
				t.Errorf("finding = %+v", f)
			}
		})
	}
}
