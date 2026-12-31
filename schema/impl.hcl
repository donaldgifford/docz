# The impl type: its statuses and the rules its package reports.

type "impl" {
  go_package        = "pkg/impl"
  generate_headings = true
  generate_skeleton = true

  status "Draft" {}
  status "In Progress" {}
  status "Completed" { finished = true }
  status "Paused" {}
  status "Cancelled" {}

  region "objective" {
    heading {
      level = 2
      text  = "Objective"
    }
    required = true
  }

  region "scope" {
    heading {
      level = 2
      text  = "Scope"
    }
    required = true

    region "in-scope" {
      check = "checkItems"
      heading {
        level = 3
        text  = "In Scope"
      }
      reader   = "items"
      required = true
    }

    region "out-of-scope" {
      check = "checkItems"
      heading {
        level = 3
        text  = "Out of Scope"
      }
      reader   = "items"
      required = true
    }
  }

  region "phase" {
    heading {
      level  = 3
      prefix = "Phase"
    }
    required = true
    repeat   = true

    region "tasks" {
      check = "checkTasks"
      heading {
        level = 4
        text  = "Tasks"
      }
      reader   = "checklist"
      required = true
    }

    region "criteria" {
      check = "checkCriteria"
      heading {
        level = 4
        text  = "Success Criteria"
      }
      reader   = "items"
      required = true
    }
  }

  region "file-changes" {
    check = "checkFileChangesTable"
    heading {
      level = 2
      text  = "File Changes"
    }
    reader   = "table"
    columns  = ["File", "Action", "Description"]
    required = true
  }

  region "testing" {
    heading {
      level = 2
      text  = "Testing Plan"
    }
    required = true
  }

  region "dependencies" {
    heading {
      level = 2
      text  = "Dependencies"
    }
    required = true
  }

  region "references" {
    check = "checkReferences"
    heading {
      level = 2
      text  = "References"
    }
    reader   = "references"
    required = true
  }

  region "open-questions" {
    check = "checkOpenQuestions"
    heading {
      level = 2
      text  = "Open Questions"
    }
    reader = "questions"
  }

  region "decisions" {
    heading {
      level = 2
      text  = "Decisions"
    }
    reader = "decisions"
  }

  rule "impl.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "impl.phase.duplicate-token" {
    severity = "error"
    since    = 1
    summary  = "Two phases claim one token, so neither can be addressed by it."
    fix      = "Give each phase heading its own token, as in Phase 1 and Phase 2."
  }

  rule "impl.phase.no-heading" {
    severity = "error"
    since    = 1
    summary  = "A phase region has no phase heading in it."
    fix      = "Open the phase with a heading like \"### Phase 1: Title\"."
  }

  rule "impl.phase.no-tasks" {
    severity = "error"
    since    = 1
    summary  = "A phase has no tasks."
    fix      = "Add a task list of checkboxes under the phase's Tasks heading."
  }

  rule "impl.phase.no-title" {
    severity = "warning"
    since    = 1
    summary  = "A phase heading has a token and no title."
    fix      = "Write the title after the colon in the phase's heading."
  }

  rule "impl.task.empty" {
    severity = "error"
    since    = 1
    summary  = "A task is a checkbox with no text."
    fix      = "Write what the task is, or remove the checkbox."
  }

  rule "impl.task.verify-no-command" {
    severity = "warning"
    since    = 1
    summary  = "A task has a verify line with no command in backticks."
    fix      = "Put the command to run in backticks on the task's verify line."
  }

  rule "impl.task.skipped-no-note" {
    severity = "warning"
    since    = 1
    summary  = "A task is struck through as skipped with no reason given."
    fix      = "Say why in the task's skipped note."
  }

  rule "impl.status.open-question" {
    severity = "error"
    since    = 1
    summary  = "A question is still open at a status that says the document is settled (Completed)."
    fix      = "Resolve the question with a > **Resolved DATE: (a).** blockquote under it, or move the status back."
  }
}
