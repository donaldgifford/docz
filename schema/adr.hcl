# The adr type: its statuses and the rules its package reports.

type "adr" {
  go_package = "pkg/adr"

  # What tools/schemagen writes for the type beyond its codes: the kind
  # constants and headings table, and the marker skeleton.
  generate_headings = true
  generate_skeleton = true
  generate_doc      = true
  doc_comment       = "a parsed ADR document: one field per section of the template. Every string is copied out of the input, so a caller may reuse or modify the bytes it passed to Parse."

  status "Proposed" {}
  status "Accepted" { finished = true }
  status "Deprecated" {}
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

  region "context" {
    field = "Context"
    doc   = "Context is the context region's body: what motivated the decision."
    heading {
      level = 2
      text  = "Context"
    }
    required = true
  }

  region "decision" {
    field = "Decision"
    doc   = "Decision is the decision region's body, its Supporting Data subsection included. The subsection is evidence for the decision and not a section beside it, so cutting it out would drop the data from the one field a reader asks for the decision."
    heading {
      level = 2
      text  = "Decision"
    }
    required = true
  }

  region "consequences" {
    field      = "Consequences"
    doc        = "Consequences are the three consequence lists, each nested one level inside the consequences region."
    struct     = "Consequences"
    struct_doc = "Consequences are an ADR's three consequence lists. Three fields and not one list carrying a polarity, because the template gives each its own region and a consumer reads them apart: a release note shows what a decision bought, a review shows what it cost."
    heading {
      level = 2
      text  = "Consequences"
    }
    required = true

    region "positive" {
      check = "checkItems"
      field = "Positive"
      heading {
        level = 3
        text  = "Positive"
      }
      reader   = "items"
      required = true
    }

    region "negative" {
      check = "checkItems"
      field = "Negative"
      heading {
        level = 3
        text  = "Negative"
      }
      reader   = "items"
      required = true
    }

    region "neutral" {
      check = "checkItems"
      field = "Neutral"
      heading {
        level = 3
        text  = "Neutral"
      }
      reader   = "items"
      required = true
    }
  }

  region "alternatives" {
    field   = "Alternatives"
    doc     = "Alternatives is nil when the document names none."
    go_type = "[]kinds.Alternative"
    fill    = "readAlternatives"
    heading {
      level = 2
      text  = "Alternatives Considered"
    }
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
