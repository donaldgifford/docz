# The design type: its statuses and the rules its package reports.

type "design" {
  go_package        = "pkg/design"
  generate_headings = true
  generate_skeleton = true
  generate_doc      = true
  doc_comment       = "a parsed design document: one field per section of the template. Every string is copied out of the input, so a caller may reuse or modify the bytes it passed to Parse."

  status "Draft" {}
  status "In Review" {}
  status "Approved" { finished = true }
  status "Implemented" { finished = true }
  status "Abandoned" {}

  region "overview" {
    field = "Overview"
    doc   = "Overview is the overview region's body: what is being designed and why."
    heading {
      level = 2
      text  = "Overview"
    }
    required = true
  }

  region "goals" {
    check = "checkItems"
    field = "Goals"
    doc   = "Goals and NonGoals are the two lists under the template's \"Goals and Non-Goals\" heading. That heading is not itself a region, so both are top-level spans and not children of it."
    heading {
      level = 3
      text  = "Goals"
    }
    reader   = "items"
    required = true
  }

  region "non-goals" {
    check = "checkItems"
    field = "NonGoals"
    heading {
      level = 3
      text  = "Non-Goals"
    }
    reader   = "items"
    required = true
  }

  region "background" {
    field = "Background"
    doc   = "Background is the background region's body: context and prior art."
    heading {
      level = 2
      text  = "Background"
    }
    required = true
  }

  region "detailed-design" {
    field = "DetailedDesign"
    doc   = "DetailedDesign is the whole detailed-design region's body. Its numbered subsections are the author's structure, not a grammar (see the package comment), so they stay in the body, headings and all."
    heading {
      level = 2
      text  = "Detailed Design"
    }
    required = true
  }

  region "api-changes" {
    field = "APIChanges"
    doc   = "APIChanges is the body of the \"API / Interface Changes\" region."
    heading {
      level = 2
      text  = "API / Interface Changes"
    }
    required = true
  }

  region "data-model" {
    field = "DataModel"
    doc   = "DataModel is the body of the data-model region."
    heading {
      level = 2
      text  = "Data Model"
    }
    required = true
  }

  region "testing" {
    field = "Testing"
    doc   = "Testing is the body of the testing-strategy region. Prose, not checkboxes: a design says how a thing will be tested, and the checkboxes that track the testing live in the IMPL that implements it."
    heading {
      level = 2
      text  = "Testing Strategy"
    }
    required = true
  }

  region "rollout" {
    field = "Rollout"
    doc   = "Rollout is the body of the \"Migration / Rollout Plan\" region."
    heading {
      level = 2
      text  = "Migration / Rollout Plan"
    }
    required = true
  }

  region "open-questions" {
    check = "checkOpenQuestions"
    field = "OpenQuestions"
    doc   = "OpenQuestions is nil when the document has none. Design is the type the section matters most to, because a question left open past approval is what design.status.open-question reports."
    heading {
      level = 2
      text  = "Open Questions"
    }
    reader   = "questions"
    required = true
  }

  region "references" {
    check = "checkReferences"
    field = "References"
    doc   = "References is the references region's bullets."
    heading {
      level = 2
      text  = "References"
    }
    reader   = "references"
    required = true
  }

  region "decisions" {
    field = "Decisions"
    doc   = "Decisions is the rows of the decisions table, nil when the document has no decisions region. The DESIGN template does not ship one (it is a shared kind a document grows by hand once its questions start being answered), which is why design.decisions.mismatch is silent for a document that has none."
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
