package html

import (
	"bytes"
	"html"
	"strings"

	"github.com/yuin/goldmark/ast"

	"github.com/donaldgifford/docz/v2/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v2/pkg/layout"
)

// The typed facts a section is laid out from are the layout model's
// (pkg/layout): it reads each type package the first time a region kind it
// reads is laid out, never because of the document's type name, so a
// custom type carrying IMPL regions gets phases (ADR-0002 R7). A failed
// read leaves the section's facts nil, is one entry in Page.Problems, and
// the regions it would have read are written as text. Structure, state,
// and lines come from the facts; content comes from the nodes at those
// lines.

// factsOf is the facts of the model's section s is a region of, and an
// empty set when it has none.
func factsOf(s section) *layout.Facts {
	if s.Model == nil || s.Model.Facts == nil {
		return &layout.Facts{}
	}

	return s.Model.Facts
}

// verdictClass is the verdict's modifier class: yes, no, or partial for an
// inconclusive answer, none for one that opens with none of them.
func verdictClass(v string) string {
	switch v {
	case layout.VerdictYes:
		return " yes"
	case layout.VerdictNo:
		return " no"
	case layout.VerdictInconclusive:
		return " partial"
	}

	return ""
}

// filterBar is the task filter the runtime drives, once per Phases panel.
const filterBar = `<div class="filters" role="group" aria-label="Show tasks">` +
	`<button type="button" data-filter="all">All</button>` +
	`<button type="button" data-filter="open">Open</button>` +
	`<button type="button" data-filter="done">Done</button></div>` + "\n"

// phase writes one IMPL phase as a card: its heading and progress, the
// bar, its prose, its tasks with their state, and its criteria in an ok
// callout. Progress counts as impl.Doc.Progress does: checked tasks over
// every task but the skipped.
func (d *doc) phase(w *bytes.Buffer, s section) (bool, error) {
	r, ok := d.region(s)
	facts := factsOf(s).Phases

	if !ok || facts == nil {
		return false, nil
	}

	var ph *layout.Phase

	for i := range facts.Phases {
		if facts.Phases[i].Line >= s.Body && facts.Phases[i].Line <= s.Through {
			ph = &facts.Phases[i]

			break
		}
	}

	if ph == nil {
		return false, nil
	}

	h := d.headingAt(ph.Line)
	if h == nil {
		return false, nil
	}

	if !d.filtered {
		put(w, filterBar)

		d.filtered = true
	}

	title, err := d.headingText(h)
	if err != nil {
		return false, err
	}

	put(w, `<div class="card phase"`+idAttr(h)+">\n")
	put(w, `<div class="phase-head"><h3>`)
	w.Write(title)
	put(w, "</h3>")
	progressBar(w, ph.Done, ph.Total)

	tasks := d.childrenOf(r, "tasks")
	criteria := d.childrenOf(r, "criteria")

	replace := make(map[int]replacer)

	for _, tr := range tasks {
		d.skipHeading(tr)
		d.replaceLists(replace, tr, d.taskList(ph, tr))
	}

	from := h.Line + 1

	for _, cr := range criteria {
		if err := d.textWith(w, from, cr.Start-1, replace); err != nil {
			return false, err
		}

		ch := d.headingIn(cr.Start+1, cr.End-1)
		d.skipHeading(cr)

		put(w, `<div class="callout ok"`+idAttr(ch)+`><p class="callout-title">Success criteria</p>`+"\n")

		if err := d.text(w, cr.Start+1, cr.End-1); err != nil {
			return false, err
		}

		put(w, "</div>\n")

		from = cr.End + 1
	}

	if err := d.textWith(w, from, s.Through, replace); err != nil {
		return false, err
	}

	put(w, "</div>\n")

	return true, nil
}

// skipHeading leaves a child region's heading out of the text: the element
// that stands for the region carries its anchor instead.
func (d *doc) skipHeading(r docparse.Region) {
	if h := d.headingIn(r.Start+1, r.End-1); h != nil {
		d.skip[h.Line] = true
	}
}

// replaceLists registers write for each top-level list inside r, passing
// the region heading's anchor as an id attribute for the first.
func (d *doc) replaceLists(replace map[int]replacer, r docparse.Region, write func(*bytes.Buffer, ast.Node, string) error) {
	id := idAttr(d.headingIn(r.Start+1, r.End-1))

	for n := d.md.root.FirstChild(); n != nil; n = n.NextSibling() {
		if _, ok := n.(*ast.List); !ok {
			continue
		}

		line := d.md.startLine(n)
		if line <= r.Start || line >= r.End {
			continue
		}

		listID := id
		id = ""
		replace[line] = func(w *bytes.Buffer, n ast.Node) error { return write(w, n, listID) }
	}
}

// taskList writes one top-level list of a phase's tasks region. A list owns
// the tasks from its first line to the next block's, the first such list
// takes the region heading's anchor, and a list holding no task is the
// document's own and is written as itself.
func (d *doc) taskList(ph *layout.Phase, tr docparse.Region) func(*bytes.Buffer, ast.Node, string) error {
	id := idAttr(d.headingIn(tr.Start+1, tr.End-1))

	return func(w *bytes.Buffer, n ast.Node, _ string) error {
		from, before := d.md.startLine(n), tr.End

		// A block with no text of its own (a rule) has no line.
		for next := n.NextSibling(); next != nil; next = next.NextSibling() {
			if line := d.md.startLine(next); line > from {
				before = min(before, line)

				break
			}
		}

		if !holdsTask(ph, from, before) {
			return d.md.render(w, n)
		}

		listID := id
		id = ""

		return d.phaseTasks(w, ph, from, before, listID)
	}
}

// holdsTask reports whether a task of ph starts on a line in [from, before).
func holdsTask(ph *layout.Phase, from, before int) bool {
	for i := range ph.Tasks {
		if l := ph.Tasks[i].Lines.Start; l >= from && l < before {
			return true
		}
	}

	return false
}

// phaseTasks writes the tasks of one list of a phase's tasks region: those
// starting on a line in [from, before).
func (d *doc) phaseTasks(w *bytes.Buffer, ph *layout.Phase, from, before int, id string) error {
	put(w, `<ul class="tasks"`+id+">\n")

	for i := range ph.Tasks {
		t := &ph.Tasks[i]
		if t.Lines.Start < from || t.Lines.Start >= before {
			continue
		}

		checked := ""
		if t.State == layout.TaskDone {
			checked = " checked"
		}

		text, err := d.md.inline(t.Text, t.Lines.Start)
		if err != nil {
			return err
		}

		put(w, `<li data-state="`+t.State+`"><input type="checkbox"`+checked+` disabled><span class="text">`)

		if t.State == layout.TaskSkipped {
			put(w, "<del>")
			w.Write(text)
			put(w, "</del>")
		} else {
			w.Write(text)
		}

		if t.State == layout.TaskSkipped || t.State == layout.TaskDeferred {
			put(w, ` <span class="pill warn">`+t.State+`</span>`)

			if t.Note != "" {
				note, err := d.md.inline(t.Note, t.NoteLine)
				if err != nil {
					return err
				}

				put(w, ` <span class="note">`)
				w.Write(note)
				put(w, "</span>")
			}
		}

		put(w, "</span></li>\n")
	}

	put(w, "</ul>\n")

	return nil
}

// procedure writes one runbook procedure: its heading and prose as text,
// then its steps numbered, its verification as open tasks, and its
// rollback numbered in a bad callout, each under its own heading.
func (d *doc) procedure(w *bytes.Buffer, s section) (bool, error) {
	r, ok := d.region(s)
	facts := factsOf(s).Procedures

	if !ok || facts == nil {
		return false, nil
	}

	var pr *layout.Procedure

	for i := range facts.Procedures {
		if facts.Procedures[i].Line > r.Start && facts.Procedures[i].Line < r.End {
			pr = &facts.Procedures[i]

			break
		}
	}

	if pr == nil {
		return false, nil
	}

	replace := make(map[int]replacer)

	for _, c := range d.childrenOf(r, "steps") {
		d.replaceLists(replace, c, func(w *bytes.Buffer, _ ast.Node, _ string) error {
			return d.steps(w, pr.Steps, c)
		})
	}

	for _, c := range d.childrenOf(r, "verification") {
		d.replaceLists(replace, c, func(w *bytes.Buffer, n ast.Node, _ string) error {
			return d.openTasks(w, n, "")
		})
	}

	for _, c := range d.childrenOf(r, "rollback") {
		d.replaceLists(replace, c, func(w *bytes.Buffer, _ ast.Node, _ string) error {
			put(w, `<div class="callout bad"><p class="callout-title">Rollback</p>`+"\n")

			if err := d.steps(w, pr.Rollback, c); err != nil {
				return err
			}

			put(w, "</div>\n")

			return nil
		})
	}

	return true, d.textWith(w, s.Body, s.Through, replace)
}

// steps writes the steps of one region as ol.steps, children nested.
func (d *doc) steps(w *bytes.Buffer, steps []layout.Step, r docparse.Region) error {
	put(w, `<ol class="steps">`+"\n")

	for i := range steps {
		st := &steps[i]
		if st.Lines.Start <= r.Start || st.Lines.Start >= r.End {
			continue
		}

		if err := d.step(w, st); err != nil {
			return err
		}
	}

	put(w, "</ol>\n")

	return nil
}

// step writes one step: its id, text, commands, expected outcome, and
// children.
func (d *doc) step(w *bytes.Buffer, st *layout.Step) error {
	id := "step-" + strings.ToLower(strings.ReplaceAll(st.ID, ".", "-"))

	text, err := d.md.inline(st.Text, st.Lines.Start)
	if err != nil {
		return err
	}

	put(w, `<li id="`+html.EscapeString(id)+`"><span class="step-id">`+html.EscapeString(st.ID)+"</span> ")
	w.Write(text)
	put(w, "\n")

	for _, c := range st.Commands {
		writeCode(w, c.Lang, []byte(c.Body+"\n"))
	}

	if st.Expected != "" {
		exp, err := d.md.inline(st.Expected, st.Lines.Start)
		if err != nil {
			return err
		}

		put(w, `<p class="expected"><b>Expected:</b> `)
		w.Write(exp)
		put(w, "</p>\n")
	}

	if len(st.Children) > 0 {
		put(w, `<ol class="steps">`+"\n")

		for i := range st.Children {
			if err := d.step(w, &st.Children[i]); err != nil {
				return err
			}
		}

		put(w, "</ol>\n")
	}

	put(w, "</li>\n")

	return nil
}

// scenario writes one runbook scenario as a closed expandable: the
// symptom as its summary, the symptom, alert, and likely cause as a
// definition list, then its steps.
func (d *doc) scenario(w *bytes.Buffer, s section) (bool, error) {
	r, ok := d.region(s)
	facts := factsOf(s).Scenarios

	if !ok || facts == nil {
		return false, nil
	}

	var sc *layout.Scenario

	for i := range facts.Scenarios {
		if facts.Scenarios[i].Line > r.Start && facts.Scenarios[i].Line < r.End {
			sc = &facts.Scenarios[i]

			break
		}
	}

	if sc == nil {
		return false, nil
	}

	h := d.headingAt(sc.Line)
	if h == nil {
		return false, nil
	}

	put(w, `<details class="expand"`+idAttr(h)+"><summary>"+html.EscapeString(sc.Name)+"</summary>\n")
	put(w, `<div class="body">`+"\n<dl>\n")

	for _, f := range [][2]string{{"Symptom", sc.Symptom}, {"Alert", sc.Alert}, {"Likely cause", sc.LikelyCause}} {
		if strings.TrimSpace(f[1]) == "" {
			continue
		}

		v, err := d.md.inline(f[1], sc.Line)
		if err != nil {
			return false, err
		}

		put(w, "<dt>"+f[0]+"</dt><dd>")
		w.Write(v)
		put(w, "</dd>\n")
	}

	put(w, "</dl>\n")

	// The fields are in the definition list; the rest of the scenario's
	// prose, and its steps, follow.
	for n := h.Line + 1; n < r.End; n++ {
		if fieldLine.MatchString(d.lines[n-1]) {
			d.skip[n] = true
		}
	}

	d.skip[h.Line] = true

	replace := make(map[int]replacer)

	for _, c := range d.childrenOf(r, "steps") {
		d.replaceLists(replace, c, func(w *bytes.Buffer, _ ast.Node, _ string) error {
			return d.steps(w, sc.Steps, c)
		})
	}

	if err := d.textWith(w, s.Body, s.Through, replace); err != nil {
		return false, err
	}

	put(w, "</div>\n</details>\n")

	return true, nil
}
