package check

import (
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// The unread rules: a region with content that its reader reads nothing
// from (INV-0042, IMPL-0038 Phase 2). Such a region is what a surface draws
// as plain text where it has a component, and what a typed field comes back
// empty for, with nothing else saying so.
//
// Three readers had the rule already under another name: a questions region
// is open-questions.unread, a bullet list written as prose is
// content.not-bullets, and a table written as prose is content.no-table.
// The three here are the ones that had none. Each is silent for an empty
// region, which is incomplete and not malformed, and for a region another
// rule already reports: a task list of plain bullets is tasks.not-checkbox,
// and a sequence written as bullets is content.not-ordered or
// steps.not-ordered.

// unreadFinding is one unread finding, at the region's first line.
func unreadFinding(code, kind string, at docparse.Region, detail string) []finding.Finding {
	return []finding.Finding{{
		Code:     code,
		Severity: finding.SeverityOf(code),
		Line:     at.Start,
		Kind:     kind,
		Detail:   detail,
	}}
}

// checklistUnread reports a checklist region with content and neither a
// checkbox nor a list item, which is the case no other task rule reports.
func checklistUnread(region []byte, at docparse.Region) []finding.Finding {
	if len(docparse.ListItems(region)) > 0 || kinds.Body(region) == "" {
		return nil
	}

	return unreadFinding(finding.CodeChecklistUnread, at.Kind, at,
		"section has content and no checkbox: a task is a line like \"- [ ] Do the thing\"")
}

// orderedUnread reports a region read as a numbered list that has content
// and no list at all.
func orderedUnread(region []byte, at docparse.Region) []finding.Finding {
	if len(docparse.ListItems(region)) > 0 || kinds.Body(region) == "" {
		return nil
	}

	return unreadFinding(finding.CodeOrderedUnread, at.Kind, at,
		"section has content and no list: its steps are a numbered list")
}

// FieldsUnread reports a region that is read by its bold labels, has
// content, and carries none of them.
//
// It is exported because which labels a region carries is the type's to
// say: one kind is read by label in one type and as prose in another, so
// the kind catalogue cannot hold the rule and a type package calls it for
// the regions its schema reads this way. A label that is there with no
// value after it is found, so the template's own unfilled line is not
// reported; saying that a value is missing is the type's rule.
func FieldsUnread(region []byte, at docparse.Region, labels ...string) []finding.Finding {
	if len(labels) == 0 || kinds.Body(region) == "" {
		return nil
	}

	for _, label := range labels {
		if _, found := kinds.Field(region, label); found {
			return nil
		}
	}

	quoted := make([]string, 0, len(labels))
	for _, label := range labels {
		quoted = append(quoted, fmt.Sprintf("\"**%s:**\"", label))
	}

	return unreadFinding(finding.CodeFieldUnread, at.Kind, at,
		"section has content and no "+strings.Join(quoted, " or ")+" line, so nothing is read from it")
}
