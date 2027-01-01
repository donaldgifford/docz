package layout

import "github.com/donaldgifford/docz/v3/pkg/impl"

// phases reads a section of phase regions: for each region, the phase
// pkg/impl found under a heading inside it. A region that holds no phase
// has no entry, and a surface draws it as text.
func (b *builder) phases(sec *Section) bool {
	var out []Phase

	for _, lr := range sec.Regions {
		r, ok := b.region(lr)
		if !ok {
			continue
		}

		doc := b.implDoc(sec)
		if doc == nil {
			return false
		}

		var ph *impl.Phase

		for i := range doc.Phases {
			if doc.Phases[i].Line >= lr.Body && doc.Phases[i].Line <= lr.Lines.End {
				ph = &doc.Phases[i]

				break
			}
		}

		if ph == nil || b.headingAt(ph.Line) == nil {
			continue
		}

		done, total := phaseProgress(ph)

		out = append(out, Phase{
			Token: ph.Token, Title: ph.Title,
			Line: ph.Line, Lines: lr.Lines,
			Done: done, Total: total,
			Tasks:     tasks(ph.Tasks),
			TaskLists: b.childrenOf(r, "tasks"),
			Criteria:  b.childrenOf(r, "criteria"),
		})
	}

	if len(out) == 0 {
		return false
	}

	sec.Facts = &Facts{Phases: &PhasesFacts{Phases: out}}

	return true
}

// tasks are a phase's tasks with their state.
func tasks(in []impl.Task) []Task {
	out := make([]Task, 0, len(in))

	for i := range in {
		t := &in[i]

		task := Task{ID: t.ID, State: TaskOpen, Lines: Lines{Start: t.Line, End: t.EndLine}, Text: t.Text}

		switch {
		case t.Skipped != nil:
			task.State, task.Note, task.NoteLine = TaskSkipped, t.Skipped.Note, t.Skipped.Line
		case t.Deferred != nil:
			task.State, task.Note, task.NoteLine = TaskDeferred, t.Deferred.Note, t.Deferred.Line
		case t.Checked:
			task.State = TaskDone
		}

		out = append(out, task)
	}

	return out
}

// phaseProgress counts a phase as impl.Doc.Progress does: checked tasks
// over every task but the skipped.
func phaseProgress(ph *impl.Phase) (done, total int) {
	for i := range ph.Tasks {
		if ph.Tasks[i].Skipped != nil {
			continue
		}

		total++

		if ph.Tasks[i].Checked {
			done++
		}
	}

	return done, total
}
