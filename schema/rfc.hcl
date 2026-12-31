# The rfc type: its statuses and the rules its package reports.

type "rfc" {
  go_package        = "pkg/rfc"
  generate_headings = true
  generate_skeleton = true

  status "Draft" {}
  status "Proposed" {}
  status "Accepted" { finished = true }
  status "Rejected" {}
  status "Superseded" {}

  region "summary" {
    heading {
      level = 2
      text  = "Summary"
    }
    required = true
  }

  region "problem" {
    heading {
      level = 2
      text  = "Problem Statement"
    }
    required = true
  }

  region "proposal" {
    heading {
      level = 2
      text  = "Proposed Solution"
    }
    required = true
  }

  region "alternatives" {
    heading {
      level = 2
      text  = "Alternatives Considered"
    }
    required = true
  }

  region "risks" {
    heading {
      level = 2
      text  = "Risks and Mitigations"
    }
    reader   = "table"
    columns  = ["Risk", "Mitigation"]
    required = true
  }

  region "criteria" {
    heading {
      level = 2
      text  = "Success Criteria"
    }
    reader   = "items"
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

  rule "rfc.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "rfc.alternatives.empty" {
    severity = "warning"
    since    = 1
    summary  = "The alternatives section names no alternative."
    fix      = "Add a heading per alternative considered, with why it was not chosen."
  }

  rule "rfc.risks.no-mitigation" {
    severity = "warning"
    since    = 1
    summary  = "A row of the risks table has no mitigation."
    fix      = "Fill the row's mitigation cell, or say that the risk is accepted."
  }

  rule "rfc.status.open-question" {
    severity = "error"
    since    = 1
    summary  = "A question is still open at a status that says the document is settled (Accepted)."
    fix      = "Resolve the question with a > **Resolved DATE: (a).** blockquote under it, or move the status back."
  }
}
