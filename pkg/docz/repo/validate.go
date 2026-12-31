package repo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/doctemplate"
	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/docz/index"
	"github.com/donaldgifford/docz/v3/pkg/docz/validate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/check"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/toc"
)

// The metadata the template check renders a template with. Fixed values
// rather than today's date and the caller's name, so two runs over an
// unchanged repository produce the same report.
const (
	// placeholderTitle is a title that is neither empty nor a template
	// placeholder, so frontmatter.title passes for a sound template.
	placeholderTitle = "Placeholder title"

	// placeholderAuthor fills the author line; no check reads it.
	placeholderAuthor = "docz"

	// placeholderDate is ISO, which is all frontmatter.created asks.
	placeholderDate = "2000-01-01"

	// placeholderStatus is used only by a type that configures no statuses.
	// A type that configures some gets its first, since that is what `docz
	// create` writes.
	placeholderStatus = "Draft"
)

// ValidateOptions are the knobs on a validation run.
type ValidateOptions struct {
	// Strict is the caller's failure threshold, not this package's. A run
	// records the same findings either way; Strict says only that the caller
	// intends to fail on warnings as well as errors, which is why
	// ValidateReport counts the two separately and nothing here branches on
	// this field. cmd/validate.go turns it into an exit code (DESIGN-0015
	// §4) and docz-api applies its own policy to the same report.
	Strict bool
}

// DocFindings is what one document — or one type's rendered template — had to
// say about itself.
type DocFindings struct {
	// Type is the canonical type name. Path is repo-relative, forward-slashed
	// on every host: the document's path, or for a Templates entry the
	// template file a person would edit, empty when the template is docz's
	// own embedded one and there is no file to name.
	Type string `json:"type"`
	Path string `json:"path"`

	// Schema is the name the document's schema resolved under: its
	// frontmatter schema field, or its type name when that field is empty.
	// Empty means the name resolved nowhere, finding.CodeSchemaUnresolved is in
	// Findings, and validation ran against an empty schema — which is
	// well-formedness only, and deliberately still useful.
	Schema string `json:"schema"`

	// Content is the document's bytes as the checks read them, and
	// ContentSHA256 their lowercase hex SHA-256. Both are empty on a
	// Templates entry. Content is never serialized; it is here so a caller
	// composing the per-type tier judges the same bytes this tier did
	// instead of reading the file a second time.
	//
	// Both describe the LF document (DESIGN-0030 part 1.5): the read
	// converts CRLF before anything is computed, so the hash is the same
	// on every host for the same commit and equals the hash of the blob
	// git stores under core.autocrlf. It is not the hash of a CRLF
	// working-tree file.
	Content       []byte `json:"-"`
	ContentSHA256 string `json:"content_sha256,omitempty"`

	// Findings are the generic tier's, in the order it returned them, with
	// this tier's own appended after. A consumer that wants them strictly by
	// line sorts them, because two tiers cannot merge-sort without agreeing
	// on a tie-break neither of them owns.
	Findings []finding.Finding `json:"findings,omitempty"`
}

// IndexDrift reports a type whose README index table is not what a fresh
// render would produce.
//
// Not a Finding, because it is not about a document: the table is generated,
// so the fix is `docz update` rather than an edit, and a consumer that means
// to run update wants the list of types to run it for rather than a line
// number in a file nobody wrote by hand.
type IndexDrift struct {
	// Type is the canonical type name; Path is the repo-relative README.
	Type string `json:"type"`
	Path string `json:"path"`
}

// ValidateReport is everything one Validate call found.
type ValidateReport struct {
	// Docs is one entry per document, in type order and then id order — the
	// order Scan returns them in, so a report reads like the tree.
	Docs []DocFindings `json:"docs,omitempty"`

	// Templates is one entry per type validated, in the same type order.
	// Always one per type, even for a type whose template resolves nowhere:
	// a missing entry would be indistinguishable from a type that was never
	// reached.
	Templates []DocFindings `json:"templates,omitempty"`

	// Index is one entry per type whose README drifted. Empty is the healthy
	// case.
	Index []IndexDrift `json:"index,omitempty"`

	// Config is what is wrong with the repository's .docz.yaml, from
	// config.Check. Validate leaves it empty: a Repo holds a Config and
	// not the bytes it was read from, so the caller that read the file
	// fills it in and counts it, as `docz validate` does.
	Config []finding.Finding `json:"config,omitempty"`

	// Errors and Warnings are the totals over every finding in Docs and
	// Templates, by severity. ValidateOptions.Strict does not change them:
	// which total a caller fails on is the caller's policy, and a library
	// that folded the two would make the other policy unimplementable.
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`

	// DocumentSchemaVersion is the schema version the findings were
	// resolved at, the repository's Config.EffectiveSchemaVersion, and
	// Lowered is how many of them are warnings only because their rule
	// arrived in a later version. Resolve sets both. The JSON name is
	// not schema_version, which the CLI's outputs use for their own
	// shape.
	DocumentSchemaVersion int `json:"document_schema_version,omitempty"`
	Lowered               int `json:"lowered,omitempty"`
}

// Resolve lowers every error whose rule arrived after version to a
// warning (finding.Resolve) across Docs, Templates, and Config, and
// records the version and the count. It does not recount Errors and
// Warnings, which a caller that adds findings counts last.
//
// Validate calls it with the repository's version. A caller that appends
// a tier, as docz validate appends the type tier and the configuration's
// findings, calls it again; it lowers only what is still an error.
func (v *ValidateReport) Resolve(version int) {
	v.DocumentSchemaVersion = version
	v.Lowered = 0

	finding.Resolve(v.Config, version)
	v.Lowered += finding.Lowered(v.Config, version)

	for _, group := range [][]DocFindings{v.Docs, v.Templates} {
		for i := range group {
			finding.Resolve(group[i].Findings, version)
			v.Lowered += finding.Lowered(group[i].Findings, version)
		}
	}
}

// Validate runs the repository tier of DESIGN-0015 §4 over one or more types.
//
// Per type, in this order: the type's template rendered and checked against
// the schema its type name resolves to, then every document checked against
// the schema it names, then the type's README index compared with a fresh
// render. A nil or empty types slice means every enabled type, in
// Cfg.EnabledTypes order.
//
// The options are accepted and not read. Strict is the caller's failure
// threshold rather than this package's behaviour, and the parameter is here
// because the design publishes it — adding it later would break every caller.
//
// This is two of the three tiers. The per-type tier lives in pkg/impl and its
// siblings, which repo may not import (DESIGN-0014 §6 rule R2), so the caller
// composes it: switch each DocFindings on Schema with Type as the fallback,
// call that package's Validate on the document's bytes, and append. What
// arrives here is therefore complete about markers, regions, frontmatter, and
// drift, and silent about anything that needs the typed model.
//
// Cancellation is checked between types. A cancelled run returns the report
// completed so far — totals included — together with ctx.Err(), so a caller
// can report partial progress instead of discarding the types that finished.
// A filesystem failure returns the partial report the same way.
//
// One gap worth naming: a file with no frontmatter is not a document to
// document.ScanDocuments, which skips it silently, so it never reaches the
// validator and validate's frontmatter.missing cannot fire from here. That
// finding is reachable through a consumer that hands bytes straight to
// validate.Document — docz-api's no-checkout path — and through the template
// check, which validates bytes it rendered rather than bytes it scanned.
func (r *Repo) Validate(ctx context.Context, types []string, _ ValidateOptions) (ValidateReport, error) {
	names, err := r.typesOrEnabled(types)
	if err != nil {
		return ValidateReport{}, err
	}

	run := &validateRun{repo: r, schemas: make(map[string]cachedSchema)}

	var report ValidateReport

	for _, typeName := range names {
		if err := ctx.Err(); err != nil {
			report.Resolve(r.Cfg.EffectiveSchemaVersion())
			tally(&report)

			return report, err
		}

		if err := run.checkType(ctx, typeName, &report); err != nil {
			report.Resolve(r.Cfg.EffectiveSchemaVersion())
			tally(&report)

			return report, err
		}
	}

	report.Resolve(r.Cfg.EffectiveSchemaVersion())
	tally(&report)

	return report, nil
}

// DocumentReport is what ValidateDocument found in one document.
type DocumentReport struct {
	// Entry is the document as a listing would report it: its frontmatter
	// (zero when it has none or it does not parse), its type, and its
	// repo-relative path.
	Entry

	// Content is the bytes every finding was computed from, read once.
	// ContentSHA256 is their lowercase hex SHA-256, the value a caller
	// compares to prove a line number refers to the text it holds.
	//
	// Both describe the LF document (DESIGN-0030 part 1.5): CRLF line
	// endings are converted on the read, before the hash is taken, so a
	// document checked out by Git for Windows reports the content and the
	// hash of the one git stores.
	Content       []byte
	ContentSHA256 string

	// Schema is the name the document's schema resolved under, empty when
	// it resolved nowhere (see DocFindings.Schema).
	Schema string

	// Findings are the generic tier's and this tier's, as in DocFindings.
	// The per-type tier is the caller's to compose over Content, as with
	// Validate.
	Findings []finding.Finding
}

// ValidateDocument validates one document without reading any other.
//
// The path is repo-relative or absolute. It must resolve, symlinks
// followed, to a file under Root and under an enabled type's directory;
// anything else is a *PathError, because a document the configuration does
// not own has no type to validate it against. The file need not follow the
// docz filename convention, and a document with no frontmatter is validated
// rather than refused: the frontmatter findings are the point.
//
// The checks are Validate's per-document ones: the generic tier against the
// schema the document names (resolved through the same three tiers) and the
// ToC drift check. The template check and the index comparison are
// repository findings and are not run, and no sibling is scanned, so a
// broken document beside this one cannot affect its report.
func (r *Repo) ValidateDocument(ctx context.Context, path string) (DocumentReport, error) {
	if err := ctx.Err(); err != nil {
		return DocumentReport{}, err
	}

	abs, typeName, err := r.documentPath(path)
	if err != nil {
		return DocumentReport{}, err
	}

	content, err := os.ReadFile(abs)
	if err != nil {
		return DocumentReport{}, fmt.Errorf("reading %s: %w", r.RelPath(abs), err)
	}

	// The report's Content, its hash, and every finding's line describe the
	// LF document, which is what Validate's scan hands the same checks
	// (DESIGN-0030 part 1.5).
	content = docfile.NormalizeLineEndings(content)

	// A parse failure leaves the zero Frontmatter, which is what a document
	// without one looks like to every check below; validate.Document reports
	// why.
	fm, err := document.ParseFrontmatter(content)
	if err != nil {
		fm = document.Frontmatter{}
	}

	doc := document.DocEntry{Frontmatter: fm, Filename: filepath.Base(abs), Content: content}

	run := &validateRun{repo: r, schemas: make(map[string]cachedSchema)}
	found := run.checkDoc(run.typeContext(typeName), filepath.Dir(abs), &doc)
	finding.Resolve(found.Findings, r.Cfg.EffectiveSchemaVersion())

	return DocumentReport{
		Entry:         Entry{DocEntry: doc, Type: typeName, Path: found.Path},
		Content:       content,
		ContentSHA256: found.ContentSHA256,
		Schema:        found.Schema,
		Findings:      found.Findings,
	}, nil
}

// documentPath resolves a caller's path to the file to read and the enabled
// type whose directory holds it.
//
// Both sides of every comparison are real paths. The root itself may sit
// behind a symlink (a macOS temporary directory is /var on one side and
// /private/var on the other), so comparing a resolved path with an
// unresolved root would refuse every document. The returned path is the
// document's location under Root as the caller named Root, so it reports
// repo-relative like every other path this package returns.
func (r *Repo) documentPath(path string) (abs, typeName string, err error) {
	realRoot, err := filepath.EvalSymlinks(r.Root)
	if err != nil {
		return "", "", fmt.Errorf("resolving repository root: %w", err)
	}

	realPath, err := filepath.EvalSymlinks(r.Path(path))
	if err != nil {
		return "", "", fmt.Errorf("resolving %s: %w", path, err)
	}

	rel, ok := within(realRoot, realPath)
	if !ok {
		return "", "", &PathError{Path: path, Reason: "not under the repository root"}
	}

	best := -1

	for _, name := range r.Cfg.EnabledTypes() {
		dir, err := filepath.EvalSymlinks(r.TypeDir(name))
		if err != nil {
			continue
		}

		if _, ok := within(dir, realPath); ok && len(dir) > best {
			typeName, best = name, len(dir)
		}
	}

	if typeName == "" {
		return "", "", &PathError{Path: path, Reason: "not under an enabled type's directory"}
	}

	info, err := os.Stat(realPath)
	if err != nil {
		return "", "", fmt.Errorf("reading %s: %w", path, err)
	}

	if !info.Mode().IsRegular() {
		return "", "", &PathError{Path: path, Reason: "not a regular file"}
	}

	return filepath.Join(r.Root, rel), typeName, nil
}

// within reports whether path lies strictly inside dir, both real paths,
// and returns it relative to dir.
func within(dir, path string) (string, bool) {
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == "." || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}

	return rel, true
}

// validateRun is one Validate call's state: the repository it walks, and the
// schemas it has resolved so far.
//
// A per-call struct rather than fields on Repo, so two concurrent runs over
// the same Repo share nothing and a cached schema cannot outlive the
// filesystem it was read from.
type validateRun struct {
	repo    *Repo
	schemas map[string]cachedSchema
}

// cachedSchema is one schema name's resolution outcome.
//
// A non-nil err is cached as readily as a schema. An unresolvable name is a
// fact about the repository rather than a transient failure, and a repo where
// every document names the same missing skeleton should pay for one lookup,
// not one per document.
type cachedSchema struct {
	schema check.Schema
	err    error
}

// typeContext is what every check for one type needs, gathered once: the
// type's configuration, its resolved template, and the two things derived
// from that template.
type typeContext struct {
	// name is the canonical type name and cfg its configuration.
	name string
	cfg  config.TypeConfig

	// tmpl is the resolved template, and tmplErr why it did not resolve.
	// Exactly one of the two is meaningful.
	tmpl    string
	tmplErr error

	// generic is set when the type has no template of its own and tmpl is
	// the embedded generic one (issue #92).
	generic bool

	// tmplPath is the repo-relative template file a person would edit, or ""
	// when the template is the embedded one.
	tmplPath string

	// spec is the inference grammar derived from tmpl (see inferenceSpec).
	spec kinds.HeadingSpec

	// fromTemplate is the schema the template's own markers describe: the
	// third resolution tier of DESIGN-0015 §3, for a custom type that has
	// not scaffolded a schema file. Derived once here so schemaFor's fallback
	// costs nothing per document.
	fromTemplate check.Schema
}

// typeContext resolves one type's template and everything derived from it.
//
// A template that does not resolve is not a failure of this function: the
// error is carried in the context and reported by the template check, and the
// type's documents are still validated — with no inference grammar, so a
// marked document is read from its markers and an unmarked one is read as
// having no regions at all.
func (v *validateRun) typeContext(typeName string) *typeContext {
	tc := &typeContext{name: typeName, cfg: v.repo.Cfg.Types[typeName]}

	tc.tmpl, tc.generic, tc.tmplErr = doctemplate.ResolveOrGeneric(
		typeName,
		v.repo.Path(tc.cfg.Template),
		v.docsDir(),
	)
	if tc.tmplErr != nil {
		return tc
	}

	tc.tmplPath = v.templatePath(tc)
	tc.spec = tc.inferenceSpec()
	tc.fromTemplate = check.SchemaFromMarkers([]byte(tc.tmpl))

	return tc
}

// checkType runs the three per-type checks and appends their results.
//
// A filesystem failure stops the run and is returned: a directory that cannot
// be read or an index header that cannot be resolved is not a finding about a
// document, and recording it as one would bury it among findings a person is
// meant to skim. A type whose template does not resolve is the exception —
// that is a finding, because saying so is what the template check is for.
func (v *validateRun) checkType(ctx context.Context, typeName string, report *ValidateReport) error {
	tc := v.typeContext(typeName)

	report.Templates = append(report.Templates, v.checkTemplate(tc))

	docs, err := v.repo.Scan(ctx, typeName)
	if err != nil {
		return err
	}

	dir := v.repo.TypeDir(typeName)

	for i := range docs {
		report.Docs = append(report.Docs, v.checkDoc(tc, dir, &docs[i]))
	}

	return v.checkIndex(tc, docs, report)
}

// checkTemplate validates one type's rendered template against the schema its
// type name resolves to.
//
// Templates are golden tests, not schemas (DESIGN-0015 §3): the schema is its
// own artifact, so this check is the one that says a repo's template and its
// schema have drifted apart — a template override that dropped a region would
// otherwise loosen the contract silently, which is the opposite of what an
// override should be able to do.
//
// The template is rendered with placeholder metadata first, so its
// frontmatter passes by construction and what remains is structural.
// Inference is deliberately off: a template that lost its markers is exactly
// the drift this exists to report, and inferring the regions back would hide
// it.
//
// ToC drift is not checked. A template's pair is written empty and filled at
// create time, so there is nothing for drift to mean; the generic tier reads
// an empty pair as ungenerated rather than stale, which makes that a property
// of the check rather than a hope about the input.
func (v *validateRun) checkTemplate(tc *typeContext) DocFindings {
	entry := DocFindings{Type: tc.name, Path: tc.tmplPath}

	if tc.tmplErr != nil {
		entry.Findings = []finding.Finding{{
			Code:     finding.CodeTemplateUnresolved,
			Severity: finding.SeverityOf(finding.CodeTemplateUnresolved),
			Detail:   tc.tmplErr.Error(),
		}}

		return entry
	}

	entry.Schema = tc.name

	schema, err := v.schemaFor(tc.name, tc)
	if err != nil {
		entry.Schema = ""
		entry.Findings = append(entry.Findings, schemaUnresolvedFinding(tc.name, err))
	}

	rendered, filename, err := tc.render()
	if err != nil {
		entry.Findings = append(entry.Findings, finding.Finding{
			Code:     finding.CodeTemplateRender,
			Severity: finding.SeverityOf(finding.CodeTemplateRender),
			Detail:   err.Error(),
		})

		return entry
	}

	entry.Findings = append(entry.Findings, validate.Document(rendered, validate.Options{
		Schema:      schema,
		Type:        tc.cfg,
		Filename:    filename,
		MinHeadings: v.repo.Cfg.TOC.MinHeadings,
	})...)

	return entry
}

// checkDoc validates one document against the schema it names.
func (v *validateRun) checkDoc(tc *typeContext, dir string, doc *document.DocEntry) DocFindings {
	path := v.repo.RelPath(filepath.Join(dir, doc.Filename))

	name := doc.Schema
	if name == "" {
		// An absent or empty schema field means the document's own type,
		// which is the common case and what every built-in template ships,
		// so a document validates against the baked-in schema without
		// carrying a line for it (DESIGN-0015 §3).
		name = tc.name
	}

	sum := sha256.Sum256(doc.Content)

	entry := DocFindings{
		Type:          tc.name,
		Path:          path,
		Schema:        name,
		Content:       doc.Content,
		ContentSHA256: hex.EncodeToString(sum[:]),
	}

	schema, err := v.schemaFor(name, tc)
	if err != nil {
		// Validation continues against the zero Schema. A name nobody can
		// resolve costs the document its region checks, not its whole run:
		// its markers, frontmatter, and content rules are still worth
		// reporting, and refusing to look would punish the document for a
		// missing file it may not own.
		entry.Schema = ""
		entry.Findings = append(entry.Findings, schemaUnresolvedFinding(name, err))
	}

	entry.Findings = append(entry.Findings, validate.Document(doc.Content, validate.Options{
		Schema:      schema,
		Type:        tc.cfg,
		Filename:    path,
		Headings:    tc.spec,
		MinHeadings: v.repo.Cfg.TOC.MinHeadings,
	})...)

	drift := v.tocDrift(doc.Content, entry.Findings)
	entry.Findings = append(entry.Findings, drift...)

	return entry
}

// tocDrift reports a document whose table of contents the splice would
// rewrite — one of the two drift checks that need more than a document's own
// bytes (DESIGN-0015 §4).
//
// Regenerated through the toc package rather than compared by eye, so a
// finding and `docz update` cannot disagree about whether a document needs
// one. That is the same rule the generic tier follows, which is why this takes
// the findings so far: it says nothing when validate.Document already reported
// staleness, and that tier reports it for every document whose ToC region has
// content. What is left for this check is the pair that is present and still
// empty — a document created but never updated, where `docz update` has work
// to do and the generic tier deliberately stays quiet because reporting drift
// there would fail every document the moment it was created.
//
// It says nothing at all when the repo has turned the ToC off, because then
// `docz update` will not fill the pair and "run docz update" would be advice
// that does not work.
func (v *validateRun) tocDrift(content []byte, reported []finding.Finding) []finding.Finding {
	if !v.repo.Cfg.TOC.Enabled {
		return nil
	}

	for _, f := range reported {
		if f.Code == finding.CodeTocStale {
			return nil
		}
	}

	src := string(content)

	result := toc.UpdateToC(src, v.repo.Cfg.TOC.MinHeadings)
	if !result.Found || result.Updated == src {
		return nil
	}

	return []finding.Finding{{
		Code:     finding.CodeTocStale,
		Severity: finding.SeverityOf(finding.CodeTocStale),
		Line:     tocStartLine(content),
		Kind:     docparse.TocKind,
		Detail:   "table of contents is out of date; run docz update to regenerate it",
	}}
}

// tocStartLine is the 1-based line of a document's ToC start marker, or 0 when
// it has none.
//
// Through the region walker rather than a string search, so a leniently
// spelled marker is found — the same marker the splice would rewrite (INV-0009
// Finding 4).
func tocStartLine(content []byte) int {
	for _, region := range docparse.Regions(content) {
		if region.Kind == docparse.TocKind {
			return region.Start
		}
	}

	return 0
}

// checkIndex compares a type's README index with a fresh render and records
// an IndexDrift when the two differ.
//
// Through index.DryRunReadme, so what it compares against is exactly what
// `docz update` would write, down to the header resolution. The heading and
// label are built the same way update builds them for the same reason: a
// heading that differed by a word would make every README in the repository
// look drifted.
func (v *validateRun) checkIndex(tc *typeContext, docs []document.DocEntry, report *ValidateReport) error {
	header, table, err := v.repo.indexParts(tc.name, docs)
	if err != nil {
		return err
	}

	readme := v.repo.ReadmePath(tc.name)

	outcome, err := index.DryRunReadme(readme, header, table)
	if err != nil {
		return fmt.Errorf("checking index %s: %w", v.repo.RelPath(readme), err)
	}

	drifted, err := indexDrifted(readme, &outcome)
	if err != nil {
		return err
	}

	if drifted {
		report.Index = append(report.Index, IndexDrift{Type: tc.name, Path: v.repo.RelPath(readme)})
	}

	return nil
}

// indexDrifted reports whether the body DryRunReadme built differs from what
// is on disk.
//
// DryRunReadme says what it would write, not whether writing it would change
// anything, so the comparison belongs here. A README that is not there at all
// is drift — the table it should hold is missing entirely. A README with no
// marker pair is not, because it is somebody's own file and docz does not
// rewrite it, which is the rule `docz update` follows when it reports "no
// markers" and leaves the file alone.
func indexDrifted(readme string, outcome *index.UpdateOutcome) (bool, error) {
	switch outcome.Action {
	case index.ActionDryRunCreated:
		return true, nil
	case index.ActionDryRunUpdated:
		current, err := os.ReadFile(readme)
		if err != nil {
			return false, fmt.Errorf("reading %s: %w", readme, err)
		}

		// outcome.Body is LF, since index.Splice converts what it reads. A
		// README checked out with CRLF and otherwise current has not drifted.
		return string(docfile.NormalizeLineEndings(current)) != outcome.Body, nil
	case index.ActionNoMarkers, index.ActionCreated, index.ActionUpdated:
		// NoMarkers is somebody's own README. The other two are not values
		// DryRunReadme returns; naming them means a new action cannot be
		// added to index without this switch failing to compile.
	}

	return false, nil
}

// schemaFor resolves a schema name to the regions it requires, resolving each
// distinct name at most once for the run.
//
// The cache is the point. A repository's documents overwhelmingly name the
// same handful of schemas — most of them by saying nothing and getting their
// type's — so resolving per document would stat and read one file hundreds of
// times for an answer that cannot change mid-run.
//
// The third tier of DESIGN-0015 §3 is applied after the cache rather than
// through it: a schema derived from a type's own template belongs to that
// type, and caching it under the bare name would hand it to a different type
// that happened to name it, making the answer depend on which type was
// validated first.
func (v *validateRun) schemaFor(name string, tc *typeContext) (check.Schema, error) {
	hit, ok := v.schemas[name]
	if !ok {
		hit = v.resolveByName(name)
		v.schemas[name] = hit
	}

	if hit.err == nil {
		return hit.schema, nil
	}

	if name == tc.name && tc.generic {
		// A type on the generic template is held to the generic skeleton,
		// the pair `docz template override` would scaffold for it (#92).
		return v.genericSchema()
	}

	if name == tc.name && tc.tmplErr == nil {
		// A custom type that has not scaffolded a schema: its template's own
		// markers are its contract until it does (DESIGN-0015 §3, tier 3).
		return tc.fromTemplate, nil
	}

	return check.Schema{}, hit.err
}

// genericSchema is the embedded default skeleton, cached under a key no
// schema name can take, since the name grammar forbids a leading space.
//
// Embedded rather than resolved by name: a repository's own
// templates/schema/default.md is a skeleton for documents that name it, not
// a replacement for the generic template's contract.
func (v *validateRun) genericSchema() (check.Schema, error) {
	const key = " generic"

	hit, ok := v.schemas[key]
	if !ok {
		skeleton, err := doctemplate.EmbeddedSchema(doctemplate.DefaultTemplateName)
		hit = cachedSchema{err: err}
		if err == nil {
			hit.schema = check.SchemaFromMarkers(skeleton)
		}

		v.schemas[key] = hit
	}

	return hit.schema, hit.err
}

// resolveByName is the file-then-embedded half of schema resolution — the half
// that touches the filesystem, and so the half worth caching.
func (v *validateRun) resolveByName(name string) cachedSchema {
	skeleton, err := doctemplate.ResolveSchema(name, v.docsDir())
	if err != nil {
		return cachedSchema{err: err}
	}

	return cachedSchema{schema: check.SchemaFromMarkers(skeleton)}
}

// schemaUnresolvedFinding is the finding for a schema name that resolves
// nowhere. Line 1 puts it on the frontmatter block the name came from, where
// the other frontmatter findings point.
func schemaUnresolvedFinding(name string, err error) finding.Finding {
	return finding.Finding{
		Code:     finding.CodeSchemaUnresolved,
		Severity: finding.SeverityOf(finding.CodeSchemaUnresolved),
		Line:     1,
		Detail:   fmt.Sprintf("schema %q resolves to no skeleton: %v", name, err),
	}
}

// docsDir is the docs directory resolved under the repository root.
//
// Every doctemplate lookup needs it in this form: the package joins its own
// templates/... suffixes onto what it is given, and a config-relative path
// would send it to the process working directory instead of the repository a
// consumer asked about.
func (v *validateRun) docsDir() string {
	return v.repo.Path(v.repo.Cfg.DocsDir)
}

// templatePath names the repo-relative template file a person would edit to
// answer a Templates finding, or "" when the template came from the embedded
// set and there is no file to name.
//
// doctemplate.Resolve does not report which of its three tiers won, so this
// walks the first two in the same order: the explicit path in the type's
// config, then the conventional override. A stat rather than a read, because
// the content is already in hand and all that is wanted is its origin.
func (v *validateRun) templatePath(tc *typeContext) string {
	if tc.cfg.Template != "" {
		return v.repo.RelPath(v.repo.Path(tc.cfg.Template))
	}

	override := filepath.Join(v.docsDir(), config.TemplatesDir, tc.name+".md")
	if _, err := os.Stat(override); err == nil {
		return v.repo.RelPath(override)
	}

	return ""
}

// inferenceSpec derives the heading grammar that lets an unmarked document be
// read (DESIGN-0015 §6) from the type's resolved template.
//
// Known hazard, and a consequence of template resolution rather than of
// anything here: the grammar comes from the template's region markers, so a
// repository whose docs/templates/<type>.md is a pre-v2 copy without markers
// gets only the shared defaults. Inference then finds almost nothing, and
// every region the schema requires is reported region.missing on documents a
// person would call fine.
//
// The report says so in the same breath — that type's Templates entry reports
// the same regions missing from the template itself, which is the actual
// cause — and the fix is to re-export the override or to mark the documents.
// Falling back to the embedded template instead would be the wrong repair: it
// would validate a repository's documents against a grammar the repository
// does not use, which is precisely the drift the template check exists to
// find.
func (tc *typeContext) inferenceSpec() kinds.HeadingSpec {
	return kinds.SpecFromTemplate([]byte(tc.tmpl))
}

// render renders the type's template the way `docz create` does and returns
// the bytes with the filename a document made from them would take.
//
// The placeholders are chosen so that a sound template reports nothing: an id
// that is a prefix and a number of the configured width, a status the type
// allows, an ISO date, a non-empty title, and a filename whose number matches
// the id — that last pair is what the filename check compares, so passing the
// filename is safer than skipping the check.
func (tc *typeContext) render() ([]byte, string, error) {
	number := fmt.Sprintf("%0*d", tc.cfg.IDWidth, 1)
	slug := doctemplate.FilenameSlug(placeholderTitle)
	filename := number + "-" + slug + ".md"

	prefix := tc.cfg.IDPrefix
	if prefix == "" {
		// A type that configures no prefix would render an id of "-0001",
		// which is not a prefix and a number. That is the placeholder's
		// fault rather than the template's, so it gets one that parses.
		prefix = strings.ToUpper(tc.name)
	}

	status := placeholderStatus
	if len(tc.cfg.Statuses) > 0 {
		status = tc.cfg.Statuses[0]
	}

	body, err := doctemplate.Render(tc.tmpl, &doctemplate.Data{
		Number:   number,
		Title:    placeholderTitle,
		Date:     placeholderDate,
		Author:   placeholderAuthor,
		Status:   config.Status(status),
		Type:     config.DocType(tc.name),
		Prefix:   prefix,
		Slug:     slug,
		Filename: filename,
	})
	if err != nil {
		return nil, "", err
	}

	return []byte(body), filename, nil
}

// tally recounts a report's severity totals from its findings.
//
// Recounted rather than incremented as findings arrive, so the cancellation
// path returns totals that match the partial report it carries rather than
// whatever a pair of counters had reached.
func tally(report *ValidateReport) {
	report.Errors, report.Warnings = 0, 0

	for _, group := range [][]DocFindings{report.Docs, report.Templates} {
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
