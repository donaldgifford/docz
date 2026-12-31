# The investigation type: its statuses and the rules its package reports.

type "investigation" {
  go_package        = "pkg/investigation"
  generate_headings = true
  generate_skeleton = true
  code_prefix       = "inv"

  status "Open" {}
  status "In Progress" {}
  status "Concluded" { finished = true }
  status "Inconclusive" { finished = true }
  status "Abandoned" {}

  region "question" {
    heading {
      level = 2
      text  = "Question"
    }
    required = true
  }

  region "hypothesis" {
    heading {
      level = 2
      text  = "Hypothesis"
    }
    required = true
  }

  region "context" {
    heading {
      level = 2
      text  = "Context"
    }
    reader   = "field"
    fields   = ["Triggered by"]
    required = true
  }

  region "approach" {
    heading {
      level = 2
      text  = "Approach"
    }
    reader   = "ordered"
    required = true
  }

  region "environment" {
    heading {
      level = 2
      text  = "Environment"
    }
    reader   = "table"
    columns  = ["Component"]
    required = true
  }

  region "findings" {
    heading {
      level = 2
      text  = "Findings"
    }
    required = true
  }

  region "conclusion" {
    heading {
      level = 2
      text  = "Conclusion"
    }
    reader   = "field"
    fields   = ["Answer"]
    required = true
  }

  region "recommendation" {
    heading {
      level = 2
      text  = "Recommendation"
    }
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

  region "open-questions" {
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

  rule "inv.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "inv.context.no-trigger" {
    severity = "warning"
    since    = 1
    summary  = "The context section does not say what triggered the investigation."
    fix      = "Fill the **Triggered by:** line in the context section."
  }

  rule "inv.conclusion.no-answer" {
    severity = "error"
    since    = 1
    summary  = "A concluded investigation has no answer in its conclusion."
    fix      = "Fill the **Answer:** line in the conclusion section."
  }

  rule "inv.conclusion.verdict" {
    severity = "warning"
    since    = 1
    summary  = "The conclusion's answer does not open with yes, no, or inconclusive, so no verdict is read from it."
    fix      = "Open the answer with Yes, No, or Inconclusive, or leave it when the question has no such answer."
  }
}
