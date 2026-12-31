package finding

import "fmt"

// FirstSchemaVersion is the version a repository is held to when it states
// none.
const FirstSchemaVersion = 1

// EffectiveVersion is the schema version to read a repository at, given
// the one it states. Zero, a repository that states none, is the first
// version. A version above SchemaVersion is one this build does not know:
// the repository is read at the newest it does, and known is false.
func EffectiveVersion(stated int) (version int, known bool) {
	switch {
	case stated < FirstSchemaVersion:
		return FirstSchemaVersion, true
	case stated > SchemaVersion:
		return SchemaVersion, false
	default:
		return stated, true
	}
}

// Resolve lowers, in place, each error whose rule arrived after version
// to a warning, and says in its detail which version makes it an error.
// It returns how many it lowered. A version below the first is the first,
// and a second call lowers nothing more, since what it lowered is no
// longer an error.
//
// A check reports a finding at its rule's severity. Resolve is what a
// caller that knows the repository's version runs last, so a repository
// held to an older schema set sees a newer rule without failing on it.
func Resolve(findings []Finding, version int) int {
	return resolve(findings, version, LookupCode)
}

// resolve is Resolve over any catalogue.
func resolve(findings []Finding, version int, lookup func(string) (CodeInfo, bool)) int {
	if version < FirstSchemaVersion {
		version = FirstSchemaVersion
	}

	lowered := 0

	for i := range findings {
		f := &findings[i]
		if f.Severity != Error {
			continue
		}

		info, ok := lookup(f.Code)
		if !ok || info.Since <= version {
			continue
		}

		f.Severity = Warning

		note := fmt.Sprintf("an error at schema version %d", info.Since)
		if f.Detail == "" {
			f.Detail = note
		} else {
			f.Detail += " (" + note + ")"
		}

		lowered++
	}

	return lowered
}

// Lowered counts the findings Resolve lowered at version: a warning whose
// rule is an error that arrived later. It is a count over the findings
// and not a tally kept while lowering, so a report resolved in two steps
// still has one answer.
func Lowered(findings []Finding, version int) int {
	return lowered(findings, version, LookupCode)
}

func lowered(findings []Finding, version int, lookup func(string) (CodeInfo, bool)) int {
	if version < FirstSchemaVersion {
		version = FirstSchemaVersion
	}

	n := 0

	for i := range findings {
		if findings[i].Severity != Warning {
			continue
		}

		if info, ok := lookup(findings[i].Code); ok && info.Severity == Error && info.Since > version {
			n++
		}
	}

	return n
}
