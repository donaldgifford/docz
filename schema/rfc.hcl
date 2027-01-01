# The rfc type: its statuses and the rules its package reports.

type "rfc" {
  go_package        = "pkg/rfc"
  generate_headings = true
  generate_skeleton = true
  generate_doc      = true
  doc_comment       = "a parsed RFC document: one field per section of the template. Every string is copied out of the input, so a caller may reuse or modify the bytes it passed to Parse."

  status "Draft" {}
  status "Proposed" {}
  status "Accepted" { finished = true }
  status "Rejected" {}
  status "Superseded" {}

  region "summary" {
    field = "Summary"
    doc   = "Summary is the summary region's body."
    heading {
      level = 2
      text  = "Summary"
    }
    required = true
  }

  region "problem" {
    field = "Problem"
    doc   = "Problem is the problem region's body, its Supporting Data subsection included: the heading and the evidence under it are part of the statement, not a section of their own. The template does not mark the subsection, so there is nothing to read it separately with, and an author who moves a number from the prose into the table has not changed what the problem is."
    heading {
      level = 2
      text  = "Problem Statement"
    }
    required = true
  }

  region "proposal" {
    field = "Proposal"
    doc   = "Proposal is the proposal region's body."
    heading {
      level = 2
      text  = "Proposed Solution"
    }
    required = true
  }

  region "alternatives" {
    field   = "Alternatives"
    doc     = "Alternatives are the options the RFC considered and did not take, read from whichever shape the document uses (kinds.Alternatives)."
    go_type = "[]kinds.Alternative"
    fill    = "readAlternatives"
    heading {
      level = 2
      text  = "Alternatives Considered"
    }
    required = true
  }

  region "risks" {
    check   = "checkRisksTable"
    field   = "Risks"
    doc     = "Risks are the rows of the risks table."
    go_type = "[]Risk"
    fill    = "risks"
    heading {
      level = 2
      text  = "Risks and Mitigations"
    }
    reader   = "table"
    columns  = ["Risk", "Mitigation"]
    required = true
  }

  region "criteria" {
    check   = "checkCriteria"
    field   = "Criteria"
    doc     = "Criteria are the success criteria at the document level. An RFC has one set for the whole proposal, unlike an IMPL, which has one per phase."
    go_type = "[]kinds.Criterion"
    fill    = "readCriteria"
    heading {
      level = 2
      text  = "Success Criteria"
    }
    reader   = "items"
    required = true
  }

  region "references" {
    check = "checkReferences"
    field = "References"
    heading {
      level = 2
      text  = "References"
    }
    reader   = "references"
    required = true
  }

  region "open-questions" {
    check = "checkOpenQuestions"
    field = "OpenQuestions"
    doc   = "OpenQuestions is nil when the document has none. The section is optional for every type but design."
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
