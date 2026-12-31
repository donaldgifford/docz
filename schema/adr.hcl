# The adr type: its statuses and the rules its package reports.

type "adr" {
  go_package = "pkg/adr"

  status "Proposed" {}
  status "Accepted" { finished = true }
  status "Deprecated" {}
  status "Superseded" {}

  region "summary" {
    heading {
      level = 2
      text  = "Summary"
    }
    required = true
  }

  region "context" {
    heading {
      level = 2
      text  = "Context"
    }
    required = true
  }

  region "decision" {
    heading {
      level = 2
      text  = "Decision"
    }
    required = true
  }

  region "consequences" {
    heading {
      level = 2
      text  = "Consequences"
    }
    required = true

    region "positive" {
      heading {
        level = 3
        text  = "Positive"
      }
      reader   = "items"
      required = true
    }

    region "negative" {
      heading {
        level = 3
        text  = "Negative"
      }
      reader   = "items"
      required = true
    }

    region "neutral" {
      heading {
        level = 3
        text  = "Neutral"
      }
      reader   = "items"
      required = true
    }
  }

  region "alternatives" {
    heading {
      level = 2
      text  = "Alternatives Considered"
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

  rule "adr.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "adr.decision.empty" {
    severity = "error"
    since    = 1
    summary  = "An accepted ADR has no decision written in its decision section."
    fix      = "Write the decision as the section's first paragraph."
  }

  rule "adr.consequences.empty" {
    severity = "warning"
    since    = 1
    summary  = "The consequences section lists no consequence."
    fix      = "Add at least one bullet under Positive, Negative, or Neutral."
  }

  rule "adr.superseded.no-reference" {
    severity = "warning"
    since    = 1
    summary  = "A superseded ADR does not say which record supersedes it."
    fix      = "Name the superseding ADR by its id in the document."
  }

  rule "adr.status.open-question" {
    severity = "error"
    since    = 1
    summary  = "A question is still open at a status that says the document is settled (Accepted)."
    fix      = "Resolve the question with a > **Resolved DATE: (a).** blockquote under it, or move the status back."
  }
}
