package investigation

import (
	"fmt"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
)

// Validate reports the findings only the typed model can see.
//
// It is the type tier of DESIGN-0015 §4, not the whole of validation: the
// generic tier (validate.Document) checks markers, frontmatter, and region
// presence against the document's schema, and the two run side by side. So
// nothing here repeats a generic finding — a document with no conclusion
// region is region.missing there, and inv.conclusion.no-answer here only when
// its status claims the investigation is over.
//
// A document Parse rejects yields exactly one finding. Every check below reads
// a parsed Doc, so reporting more would mean guessing at a document the parser
// could not read.
func Validate(doc []byte) []finding.Finding {
	// The same conversion Parse makes, so the rules below read the bytes
	// the parsed lines number.
	doc = docfile.NormalizeLineEndings(doc)

	parsed, err := Parse(doc)

	return typeFindings(doc, &parsed, err)
}

// typeFindings is Validate over a document already parsed, so Read, which
// returns the parsed Doc as well, parses once. doc is in LF, parsed is what
// Parse made of it, and err is what Parse returned.
func typeFindings(doc []byte, parsed *Doc, err error) []finding.Finding {
	if err != nil {
		return []finding.Finding{{
			Code:     CodeParse,
			Severity: finding.SeverityOf(CodeParse),
			Detail:   strings.TrimPrefix(err.Error(), "investigation: "),
		}}
	}

	// The same resolution Parse made, so a finding and a field cannot disagree
	// about where a region is. Both rules below report something a region does
	// not say, and a line nobody wrote has no number — so the line comes from
	// the region that should have carried it.
	regions, _ := kinds.ResolveRegions(doc, headings)

	var out []finding.Finding

	if f, ok := triggerFinding(parsed, regions); ok {
		out = append(out, f)
	}

	if f, ok := conclusionFinding(parsed, regions); ok {
		out = append(out, f)
	}

	return append(out, unreadConclusion(doc, regions, out)...)
}

// unreadConclusion reports a conclusion region that has content and no
// "**Answer:**" line, while nothing above has said so: at a finished status
// the missing answer is inv.conclusion.no-answer, an error, and saying it
// twice in different words would train a reader to skim both.
//
// The context region is read by its label too and has no call here, for
// the same reason: a context with content and no "**Triggered by:**" line
// is inv.context.no-trigger whatever the status. The template's own
// unfilled label line is found, so a new document trips neither.
func unreadConclusion(doc []byte, regions []docparse.Region, reported []finding.Finding) []finding.Finding {
	for i := range reported {
		if reported[i].Code == CodeConclusionNoAnswer {
			return nil
		}
	}

	for _, r := range regions {
		if r.Kind == kindConclusion && r.Closed {
			return check.FieldsUnread(kinds.RegionBytes(doc, r), r, fieldAnswer)
		}
	}

	return nil
}

// triggerFinding reports a context region that does not say what prompted the
// investigation.
//
// A warning rather than an error, and only when the region is there: an
// investigation with no context section at all is region.missing in the
// generic tier, and saying it twice in different words would train a reader to
// skim both.
func triggerFinding(parsed *Doc, regions []docparse.Region) (finding.Finding, bool) {
	at, ok := regionStart(regions, kindContext)
	if !ok || parsed.TriggeredBy != "" {
		return finding.Finding{}, false
	}

	return finding.Finding{
		Code:     CodeContextNoTrigger,
		Severity: finding.SeverityOf(CodeContextNoTrigger),
		Line:     at,
		Kind:     kindContext,
		Detail: `context region has no "**Triggered by:**" field, ` +
			"so nothing records what prompted the investigation",
	}, true
}

// conclusionFinding reports the one thing wrong with a conclusion, of at most
// two: an answer that is missing when the status says the work is over, or one
// that does not open with a verdict. The two cannot both hold, because the
// second needs the answer the first says is absent.
func conclusionFinding(parsed *Doc, regions []docparse.Region) (finding.Finding, bool) {
	// 0 when the document has no conclusion region, which Finding documents as
	// "the whole document" — and for the no-answer rule that is the truth: the
	// missing answer is not on any line.
	at, _ := regionStart(regions, kindConclusion)

	if parsed.Answer == "" {
		if !concluded(parsed.Status) {
			return finding.Finding{}, false
		}

		// An error, not a warning. A status of Concluded is a claim other
		// documents link to, and a consumer that renders the verdict beside the
		// link has nothing to render.
		return finding.Finding{
			Code:     CodeConclusionNoAnswer,
			Severity: finding.SeverityOf(CodeConclusionNoAnswer),
			Line:     at,
			Kind:     kindConclusion,
			Detail: fmt.Sprintf(
				`status %q with no "**Answer:**" field: the question is not answered`,
				string(parsed.Status)),
		}, true
	}

	if parsed.Verdict != VerdictUnknown {
		return finding.Finding{}, false
	}

	return finding.Finding{
		Code:     CodeConclusionVerdict,
		Severity: finding.SeverityOf(CodeConclusionVerdict),
		Line:     at,
		Kind:     kindConclusion,
		Detail: fmt.Sprintf(
			"answer opens with %q, which is not yes, no, or inconclusive: "+
				"a consumer cannot read a verdict from it",
			firstWord(parsed.Answer)),
	}, true
}

// concluded reports whether a status says the investigation is over.
//
// Folded, and against the two words rather than against the configured status
// list: this rule is about a document that claims to have finished, and a repo
// that renames its other statuses has not changed what "Concluded" means.
func concluded(status config.Status) bool {
	switch strings.ToLower(strings.TrimSpace(string(status))) {
	case wordConcluded, wordInconclusive:
		return true
	default:
		return false
	}
}

// regionStart returns the first line of the named region, and whether the
// document has one. A region left unclosed is not counted: Parse skipped it,
// so a rule that read it would report against a field Parse never filled.
func regionStart(regions []docparse.Region, kind string) (int, bool) {
	for _, r := range regions {
		if r.Kind == kind && r.Closed {
			return r.Start, true
		}
	}

	return 0, false
}
