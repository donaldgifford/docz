package cmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

var explainCmd = &cobra.Command{
	Use:   "explain <code>",
	Short: "Explain a finding's code",
	Long: `Print what a finding's code means and what to do about it: its severity,
the schema version the rule arrived in, a summary, and the fix.

The text is the code's section of docs/reference/codes.md, from the
catalogue built into this docz; it does not read the repository.

Exit codes:
  0  printed
  1  no such code; the nearest codes are named`,
	Args: cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		return getRunner().explain(args[0])
	},
}

func init() {
	rootCmd.AddCommand(explainCmd)
}

func (r *Runner) explain(code string) error {
	code = strings.ToLower(strings.TrimSpace(code))

	info, ok := finding.LookupCode(code)
	if !ok {
		near := nearestCodes(code, finding.Codes())
		if len(near) == 0 {
			return exitErrorf(errExitCode1, "no finding code %q; docz schema core lists the core's, "+
				"and docz schema <type> a type's", code)
		}

		return exitErrorf(errExitCode1, "no finding code %q; the nearest are %s", code, strings.Join(near, ", "))
	}

	_, err := fmt.Fprintf(r.Out, "%s\n\nSeverity: %s\nSince: %d\n%s\n%s\n\nFix: %s\n",
		info.Code, info.Severity, info.Since, explainType(info.Type), info.Summary, info.Fix)

	return err
}

// explainType is the line naming a code's type, and empty for a code that
// belongs to none.
func explainType(name string) string {
	if name == "" {
		return ""
	}

	return "Type: " + name + "\n"
}

// How many codes an unknown one is answered with, and how far a code may
// be from it and still be named.
const (
	nearestMax      = 5
	nearestDistance = 3
)

// nearestCodes returns the codes an unknown one most likely meant, nearest
// first: those within a few edits of it, then those that share its first
// word. It returns none when nothing is close.
func nearestCodes(code string, all []finding.CodeInfo) []string {
	type scored struct {
		code     string
		distance int
	}

	family, _, _ := strings.Cut(code, ".")

	var near []scored

	for i := range all {
		d := editDistance(code, all[i].Code)

		first, _, _ := strings.Cut(all[i].Code, ".")
		if d > nearestDistance && first != family {
			continue
		}

		near = append(near, scored{code: all[i].Code, distance: d})
	}

	slices.SortStableFunc(near, func(a, b scored) int { return a.distance - b.distance })

	if len(near) > nearestMax {
		near = near[:nearestMax]
	}

	out := make([]string, 0, len(near))
	for _, n := range near {
		out = append(out, n.code)
	}

	return out
}

// editDistance is the Levenshtein distance between two strings, by byte:
// codes are ASCII.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i

		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}

			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}

		prev = cur
	}

	return prev[len(b)]
}
