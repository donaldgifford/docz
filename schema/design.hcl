# The design type: its statuses and the rules its package reports.

type "design" {
  go_package        = "pkg/design"
  generate_headings = true
  generate_skeleton = true

  status "Draft" {}
  status "In Review" {}
  status "Approved" { finished = true }
  status "Implemented" { finished = true }
  status "Abandoned" {}

  region "overview" {
    heading {
      level = 2
      text  = "Overview"
    }
    required = true
  }

  region "goals" {
    heading {
      level = 3
      text  = "Goals"
    }
    reader   = "items"
    required = true
  }

  region "non-goals" {
    heading {
      level = 3
      text  = "Non-Goals"
    }
    reader   = "items"
    required = true
  }

  region "background" {
    heading {
      level = 2
      text  = "Background"
    }
    required = true
  }

  region "detailed-design" {
    heading {
      level = 2
      text  = "Detailed Design"
    }
    required = true
  }

  region "api-changes" {
    heading {
      level = 2
      text  = "API / Interface Changes"
    }
    required = true
  }

  region "data-model" {
    heading {
      level = 2
      text  = "Data Model"
    }
    required = true
  }

  region "testing" {
    heading {
      level = 2
      text  = "Testing Strategy"
    }
    required = true
  }

  region "rollout" {
    heading {
      level = 2
      text  = "Migration / Rollout Plan"
    }
    required = true
  }

  region "open-questions" {
    heading {
      level = 2
      text  = "Open Questions"
    }
    reader   = "questions"
    required = true
  }

  region "references" {
    heading {
      level = 2
      text  = "References"
    }
    reader   = "references"
    required = true
  }

  region "decisions" {
    heading {
      level = 2
      text  = "Decisions"
    }
    reader = "decisions"
  }

  rule "design.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "design.goals.empty" {
    severity = "warning"
    since    = 1
    summary  = "The goals section has no items in it."
    fix      = "List each goal as a bullet."
  }

  rule "design.status.open-question" {
    severity = "error"
    since    = 1
    summary  = "A question is still open at a status that says the document is settled (Approved or Implemented)."
    fix      = "Resolve the question with a > **Resolved DATE: (a).** blockquote under it, or move the status back."
  }

  rule "design.decisions.mismatch" {
    severity = "warning"
    since    = 1
    summary  = "A resolved question has no row in the decisions table, or a row has no question."
    fix      = "Add the missing row, or remove the row that names no question."
  }
}
