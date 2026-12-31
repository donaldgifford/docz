package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	clischema "github.com/donaldgifford/docz/v3/api/cli"
	"github.com/donaldgifford/docz/v3/pkg/adr"
	"github.com/donaldgifford/docz/v3/pkg/design"
	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/repo"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/impl"
	"github.com/donaldgifford/docz/v3/pkg/investigation"
	"github.com/donaldgifford/docz/v3/pkg/rfc"
	"github.com/donaldgifford/docz/v3/pkg/runbook"
)

// errValidateFailed marks a run that found something at or above the
// caller's threshold. Its own text is never shown — the summary message
// wrapped around it is.
var errValidateFailed = errors.New("validation failed")

var (
	validateStrict bool
	validateFormat string
	validateFix    bool
)

// validateOpts is the per-invocation flag state, packed so the handler
// never reads a global.
type validateOpts struct {
	strict bool
	format string
	fix    bool
}

// validateFixOutput is what `--format json --fix` emits: the pass and the
// report it left behind, in one object.
//
// A second bare report would be two JSON documents on one stream, which is
// not a thing a consumer can decode. The `fixed` key is how a consumer knows
// which shape it has.
type validateFixOutput struct {
	SchemaVersion int                       `json:"schema_version"`
	Fixed         *repo.InsertRegionsReport `json:"fixed"`
	Report        *repo.ValidateReport      `json:"report"`
}

// validateOutput is the plain `--format json` report with the
// schema_version api/cli/validate.schema.json pins beside its fields.
type validateOutput struct {
	SchemaVersion int `json:"schema_version"`
	*repo.ValidateReport
}

var validateCmd = &cobra.Command{
	Use:   "validate [type|id|path]",
	Short: "Check documents against their schema and report drift",
	Long: `Validate documents against the regions their schema requires, the content
rules of each region kind, their frontmatter, and the drift only a
regeneration can see: a stale table of contents, and a README index table
that is not what 'docz update' would write.

With no argument every enabled type is checked. The argument is a type
name first; anything else is one document, by id or by path (repo-relative
or absolute, under an enabled type's directory). One document is read once
and checked alone: no sibling, no template, and no README index is read, and
--fix writes that document only.

Findings print one per line as 'path:line code detail'. The code is the
stable part: the wording after it may change, the code will not. With
--format json, index drift is the separate "index" array and is counted in
neither "errors" nor "warnings", so a CI gate on the JSON checks all three.

With --fix, documents whose regions were read by inference get those regions
marked, and markers docz read leniently are rewritten in the canonical
spelling. Nothing else is changed: a section the document does not have is
not invented, so what --fix cannot repair is reported afterwards for you to
fix by hand. A second --fix over the same repository writes nothing.

Exit codes:
  0  nothing found, or warnings only without --strict
  1  errors were found, or anything was found with --strict
  2  the command was used wrongly (unknown type, bad --format, a path the
     repository does not own)

` + config.TypesHelp(),
	Args: cobra.MaximumNArgs(1),
	RunE: runValidate,
}

func init() {
	validateCmd.Flags().BoolVar(&validateStrict, "strict", false,
		"fail on warnings and index drift as well as errors")
	validateCmd.Flags().StringVar(&validateFormat, "format", formatText,
		"output format: text or json")
	validateCmd.Flags().BoolVar(&validateFix, "fix", false,
		"mark the regions inference finds, then report what is left")
	rootCmd.AddCommand(validateCmd)
}

func runValidate(cmd *cobra.Command, args []string) error {
	opts := validateOpts{strict: validateStrict, format: validateFormat, fix: validateFix}

	return getRunner().validate(cmdContext(cmd), opts, args)
}

// validate runs the repository tier, composes the per-type tier onto it,
// prints the result, and returns the exit code as an error.
//
// The composition is the point of the whole three-tier shape (ADR-0002
// Decision 4): repo may not import a type package, so nothing dispatches on
// a document's type except this function, in a switch a reader can see all
// of at once.
func (r *Runner) validate(ctx context.Context, opts validateOpts, args []string) error {
	format, err := resolveStatusFormat(opts.format)
	if err != nil {
		return err
	}

	if r.ConfigBroken {
		report := repo.ValidateReport{Config: r.configFindings()}
		retally(&report)

		if err := r.printValidateReport(format, &report); err != nil {
			return err
		}

		return validateOutcome(&report, opts.strict)
	}

	rp := r.repoOrOpen()

	if len(args) == 1 && isDocumentArg(&r.Cfg, args[0]) {
		return r.validateDocument(ctx, rp, format, opts, args[0])
	}

	report, err := r.validatePass(ctx, rp, args, opts)
	if err != nil {
		return validateExitError(err)
	}

	if !opts.fix {
		if err := r.printValidateReport(format, &report); err != nil {
			return err
		}

		return validateOutcome(&report, opts.strict)
	}

	return r.validateFix(ctx, rp, format, args, opts, &report)
}

// validatePass is one full validation: the repository tier plus the per-type
// tier composed onto it.
//
// Extracted because `--fix` runs it twice — once to find what to mark, once to
// report what is left — and a fix that reported against a different set of
// checks than it decided from would be reporting about a different repository.
func (r *Runner) validatePass(
	ctx context.Context, rp *repo.Repo, args []string, opts validateOpts,
) (repo.ValidateReport, error) {
	report, err := rp.Validate(ctx, args, repo.ValidateOptions{Strict: opts.strict})
	if err != nil {
		return report, err
	}

	applyTypeTier(&report)

	// The configuration's findings ride every run over a type or the
	// whole repository. One document is checked alone, without them.
	report.Config = r.configFindings()
	retally(&report)

	return report, nil
}

// configFindings checks the .docz.yaml the run read. A Runner with no
// ConfigFile, and a file that is not there, have none.
func (r *Runner) configFindings() []finding.Finding {
	if r.ConfigFile == "" {
		return nil
	}

	raw, err := os.ReadFile(r.ConfigFile)
	if err != nil {
		return nil
	}

	_, found := config.Check(raw, config.CheckOptions{})

	return found
}

// configLabel is the path config findings print under: relative to the
// repository root when the file is inside it.
func (r *Runner) configLabel() string {
	if rel, err := filepath.Rel(r.RepoRoot, r.ConfigFile); err == nil && r.RepoRoot != "" && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}

	return r.ConfigFile
}

// validateDocument is `docz validate <id|path>`: one document, read once,
// with the per-type tier run over the same bytes (DESIGN-0024 §4).
//
// The report has the shape a type-wide run prints, with one document in it
// and no template or index entry, because those are repository findings
// rather than the document's.
func (r *Runner) validateDocument(
	ctx context.Context, rp *repo.Repo, format string, opts validateOpts, arg string,
) error {
	first, err := r.documentPass(ctx, rp, arg)
	if err != nil {
		return err
	}

	if !opts.fix {
		if err := r.printValidateReport(format, &first); err != nil {
			return err
		}

		return validateOutcome(&first, opts.strict)
	}

	var fixed repo.InsertRegionsReport

	if len(fixableTypes(&first)) > 0 {
		fixed, err = rp.InsertRegionsIn(ctx, []string{first.Docs[0].Path})
		if err != nil {
			return validateExitError(err)
		}
	}

	second, err := r.documentPass(ctx, rp, first.Docs[0].Path)
	if err != nil {
		return err
	}

	return r.printFixed(format, &fixed, &second, opts.strict)
}

// isDocumentArg reports whether validate's argument names a document rather
// than a type: not a type name, and shaped like a path or like an id. A bare
// word that is neither stays on the type path, so a mistyped type is still
// reported as an unknown type (exit 2) rather than as a missing document.
func isDocumentArg(cfg *config.Config, arg string) bool {
	if _, err := cfg.ValidateType(arg); err == nil {
		return false
	}

	return looksLikePath(arg) || strings.Contains(arg, "-")
}

// documentPass validates one document into a one-entry report.
func (r *Runner) documentPass(ctx context.Context, rp *repo.Repo, arg string) (repo.ValidateReport, error) {
	doc, err := r.resolveDocument(ctx, rp, arg)
	if err != nil {
		return repo.ValidateReport{}, err
	}

	report := repo.ValidateReport{Docs: []repo.DocFindings{{
		Type:          doc.Type,
		Path:          doc.Path,
		Schema:        doc.Schema,
		Content:       doc.Content,
		ContentSHA256: doc.ContentSHA256,
		Findings:      doc.Findings,
	}}}

	applyTypeTier(&report)

	return report, nil
}

// validateFix marks the regions inference found, then reports what is left.
//
// The first report is never printed. Its job is to decide whether there is
// anything to mark; printing findings that the next paragraph of output has
// already fixed would be the most confusing thing this command could do.
// What the user sees is the pass, then the state of the repository after it,
// and the exit code is the second report's.
func (r *Runner) validateFix(
	ctx context.Context,
	rp *repo.Repo,
	format string,
	args []string,
	opts validateOpts,
	first *repo.ValidateReport,
) error {
	var fixed repo.InsertRegionsReport

	if types := fixableTypes(first); len(types) > 0 {
		var err error

		fixed, err = rp.InsertRegions(ctx, types, repo.InsertRegionsOptions{})
		if err != nil {
			// The report is not printed on this path. A pass that aborted
			// mid-write leaves a repository whose state is the error's to
			// describe, and re-validating it would bury that behind a
			// hundred findings.
			return validateExitError(err)
		}
	}

	second, err := r.validatePass(ctx, rp, args, opts)
	if err != nil {
		return validateExitError(err)
	}

	return r.printFixed(format, &fixed, &second, opts.strict)
}

// printFixed prints a --fix run, the pass then the report it left, and
// returns the second report's exit code.
func (r *Runner) printFixed(
	format string, fixed *repo.InsertRegionsReport, second *repo.ValidateReport, strict bool,
) error {
	if format == formatJSON {
		enc := json.NewEncoder(r.Out)
		enc.SetIndent("", "  ")

		out := validateFixOutput{
			SchemaVersion: clischema.SchemaVersionValidate,
			Fixed:         fixed,
			Report:        second,
		}

		if err := enc.Encode(out); err != nil {
			return err
		}

		return validateOutcome(second, strict)
	}

	if err := r.printFixReport(fixed); err != nil {
		return err
	}

	if err := r.printValidateText(second); err != nil {
		return err
	}

	return validateOutcome(second, strict)
}

// fixableTypes names the types holding at least one document the migration
// pass would touch.
//
// Types rather than documents, because that is the granularity
// repo.InsertRegions works at. Nothing is lost by widening: the pass is
// idempotent and never re-marks a document that already carries a region, so
// the extra documents in a named type are read and left alone. Narrowing to
// the exact document list would mean a second API that could disagree with
// the first about what "already marked" means.
//
// The two codes are the two things the pass can repair. region.inferred says
// a document was read by inference and would be marked; marker.spelling says
// its markers are docz's but not canonically spelled, which the pass rewrites
// in place. Anything else in the report is for an author to fix by hand, and
// running the pass would not help.
func fixableTypes(report *repo.ValidateReport) []string {
	seen := make(map[string]bool)

	var types []string

	for i := range report.Docs {
		doc := &report.Docs[i]

		for _, f := range doc.Findings {
			if f.Code != finding.CodeRegionInferred && f.Code != finding.CodeMarkerSpelling {
				continue
			}

			if !seen[doc.Type] {
				seen[doc.Type] = true
				types = append(types, doc.Type)
			}

			break
		}
	}

	return types
}

// printFixReport writes one line per document the pass changed.
//
// Nothing is printed for a document it left alone. A repository of a hundred
// already-marked documents should say nothing about them, so that the handful
// of lines it does print are the whole of what changed.
func (r *Runner) printFixReport(report *repo.InsertRegionsReport) error {
	for _, res := range report.Changed {
		parts := make([]string, 0, 2)

		if len(res.Inserted) > 0 {
			parts = append(parts, "marked "+strings.Join(res.Inserted, ", "))
		}

		if res.Fixed > 0 {
			parts = append(parts, "canonicalized "+plural(res.Fixed, "marker"))
		}

		if _, err := fmt.Fprintf(r.Out, "%s: %s\n",
			res.Path, strings.Join(parts, "; ")); err != nil {
			return err
		}
	}

	return nil
}

// applyTypeTier appends each document's type-specific findings to the
// generic ones.
//
// Documents only. A Templates entry is a rendered template validated against
// its schema, checked with placeholder metadata so a sound template reports
// nothing (repo.checkTemplate); running a type's content rules over comment
// prose and placeholders would report a finding on every run of every
// healthy repository, which is the fastest way to teach somebody to ignore
// output.
//
// The bytes are the ones the generic tier judged, carried on the report, so
// the tiers can never disagree about which version of a file they read
// (DESIGN-0024 §4).
func applyTypeTier(report *repo.ValidateReport) {
	for i := range report.Docs {
		doc := &report.Docs[i]

		typeCheck := typeValidator(doc.Schema, doc.Type)
		if typeCheck == nil {
			continue
		}

		doc.Findings = append(doc.Findings, typeCheck(doc.Content)...)

		sortFindings(doc.Findings)
	}

	retally(report)
}

// typeValidator returns the per-type checker for a document, or nil when no
// type package claims it.
//
// The switch is on the schema the document validated against, falling back to
// its type name, because the schema is what the document said it was: a
// custom `spike` type whose documents declare `schema: investigation` gets
// the investigation rules, which is the whole reason the grammar is over
// region kinds rather than type names (ADR-0002 R7).
//
// Nil for anything else, and that is the normal case for a custom type. A
// registry keyed by name would let a type package be reached without being
// imported, which is exactly the dispatch ADR-0002 Decision 4 rules out; an
// explicit switch means the set of built-in types is visible in one place and
// the linker can see every package the CLI depends on.
func typeValidator(schema, typeName string) func([]byte) []finding.Finding {
	name := schema
	if name == "" {
		name = typeName
	}

	switch name {
	case "rfc":
		return rfc.Validate
	case "adr":
		return adr.Validate
	case "design":
		return design.Validate
	case "impl":
		return impl.Validate
	case "investigation":
		return investigation.Validate
	case "runbook":
		return runbook.Validate
	default:
		return nil
	}
}

// sortFindings puts a document's findings in the order a reader walks it: by
// line, then by code.
//
// The same rule validate applies within its own tier, applied again here
// because two tiers cannot merge-sort without agreeing on a tie-break neither
// of them owns — so the caller that holds both does it (repo.DocFindings).
func sortFindings(findings []finding.Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}

		return findings[i].Code < findings[j].Code
	})
}

// retally recounts the report's severity totals after the per-type tier has
// appended to it.
//
// repo.Validate counts what it found, which is no longer the whole report by
// the time this runs. Recounting rather than incrementing as findings arrive,
// for the same reason repo does: a total that disagrees with the findings
// beside it is worse than no total.
func retally(report *repo.ValidateReport) {
	report.Errors, report.Warnings = 0, 0

	for i := range report.Config {
		switch report.Config[i].Severity {
		case finding.Error:
			report.Errors++
		case finding.Warning:
			report.Warnings++
		}
	}

	for _, group := range [][]repo.DocFindings{report.Docs, report.Templates} {
		for i := range group {
			for _, f := range group[i].Findings {
				switch f.Severity {
				case finding.Error:
					report.Errors++
				case finding.Warning:
					report.Warnings++
				}
			}
		}
	}
}

// printValidateReport writes the report in the requested format.
func (r *Runner) printValidateReport(format string, report *repo.ValidateReport) error {
	if format == formatJSON {
		enc := json.NewEncoder(r.Out)
		enc.SetIndent("", "  ")

		return enc.Encode(validateOutput{
			SchemaVersion:  clischema.SchemaVersionValidate,
			ValidateReport: report,
		})
	}

	return r.printValidateText(report)
}

// printValidateText writes one line per finding, then one per drifted index.
//
// Templates come before documents, matching the order the checks ran in and
// the order a reader needs: a template that lost a region reports the same
// region missing from every document made from it, so seeing the template
// first is seeing the cause first.
func (r *Runner) printValidateText(report *repo.ValidateReport) error {
	// The configuration first: a wrong docs_dir or type block is the cause
	// of whatever the documents below it report.
	for i := range report.Config {
		f := &report.Config[i]
		if _, err := fmt.Fprintf(r.Out, "%s:%d %s %s\n", r.configLabel(), f.Line, f.Code, f.Detail); err != nil {
			return err
		}
	}

	for _, group := range [][]repo.DocFindings{report.Templates, report.Docs} {
		for i := range group {
			if err := r.printDocFindings(&group[i]); err != nil {
				return err
			}
		}
	}

	// The library reports index drift as an IndexDrift rather than a Finding,
	// because the table is generated and the fix is `docz update` rather than
	// an edit (DESIGN-0015 §4). It is still printed in the finding line
	// format: a user skimming output wants one shape, and a code is what
	// they would filter on either way.
	for _, drift := range report.Index {
		if _, err := fmt.Fprintf(r.Out, "%s:0 %s %s\n", drift.Path, finding.CodeIndexDrift,
			"index table is out of date; run docz update to regenerate it"); err != nil {
			return err
		}
	}

	return nil
}

// printDocFindings writes one entry's findings.
//
// An entry with an empty path is docz's own embedded template, which has no
// file a person could open; it is named by its type instead, so a finding
// about it is still attributable.
func (r *Runner) printDocFindings(entry *repo.DocFindings) error {
	path := entry.Path
	if path == "" {
		path = "<embedded " + entry.Type + " template>"
	}

	for _, f := range entry.Findings {
		if _, err := fmt.Fprintf(r.Out, "%s:%d %s %s\n",
			path, f.Line, f.Code, f.Detail); err != nil {
			return err
		}
	}

	return nil
}

// validateOutcome maps a report onto the process exit code.
//
// Errors always fail. Warnings and index drift fail only under --strict,
// which is what makes the flag the CI gate (docz issue #97): a stale ToC and
// a drifted index are both `docz update`'s work rather than an author's, so a
// developer running validate by hand should see them without being stopped by
// them.
func validateOutcome(report *repo.ValidateReport, strict bool) error {
	drift := len(report.Index)

	if report.Errors == 0 && (!strict || report.Warnings+drift == 0) {
		return nil
	}

	return exitErrorf(errValidateFailed, "%s", validateSummary(report))
}

// validateSummary is the one-line count the failure message carries.
func validateSummary(report *repo.ValidateReport) string {
	parts := []string{
		plural(report.Errors, "error"),
		plural(report.Warnings, "warning"),
	}

	if drift := len(report.Index); drift > 0 {
		parts = append(parts, plural(drift, "drifted index"))
	}

	return strings.Join(parts, ", ")
}

// plural renders a count with its noun, adding an s for anything but one.
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}

	return fmt.Sprintf("%d %ss", n, noun)
}

// validateExitError maps a repo.Validate failure onto an exit code.
//
// A token the user got wrong is a usage error and exits 2, the same code
// `docz status set` uses for one. Everything else — an unreadable directory,
// a cancelled run — exits 1.
func validateExitError(err error) error {
	var unknown *repo.UnknownTypeError
	if errors.As(err, &unknown) {
		return exitErrorf(errExitCode2, "%v", unknown)
	}

	var disabled *repo.TypeDisabledError
	if errors.As(err, &disabled) {
		return exitErrorf(errExitCode2, "%v", disabled)
	}

	var pathErr *repo.PathError
	if errors.As(err, &pathErr) {
		return exitErrorf(errExitCode2, "%v", pathErr)
	}

	return err
}
