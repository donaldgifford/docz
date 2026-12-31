# The investigation type: its statuses and the rules its package reports.

type "investigation" {
  go_package        = "pkg/investigation"
  generate_headings = true
  generate_skeleton = true
  generate_doc      = true
  doc_comment       = "a parsed investigation document: one field per section of the template. Every string is copied out of the input, so a caller may reuse or modify the bytes it passed to Parse."
  code_prefix       = "inv"

  status "Open" {}
  status "In Progress" {}
  status "Concluded" { finished = true }
  status "Inconclusive" { finished = true }
  status "Abandoned" {}

  region "question" {
    field = "Question"
    doc   = "Question is the question region's body: what the investigation set out to answer."
    heading {
      level = 2
      text  = "Question"
    }
    required = true
  }

  region "hypothesis" {
    field = "Hypothesis"
    doc   = "Hypothesis is the hypothesis region's body."
    heading {
      level = 2
      text  = "Hypothesis"
    }
    required = true
  }

  region "context" {
    field    = "Context"
    doc      = "Context is the context region's body, the \"**Triggered by:**\" line included. The field is the same bytes read a second way, not a line cut out of the prose."
    go_type  = "string"
    fill_doc = "readContext"
    also "TriggeredBy" {
      type = "string"
      doc  = "TriggeredBy is the text after \"**Triggered by:**\", \"\" when the field is absent or still holds the template's placeholder comment."
    }

    heading {
      level = 2
      text  = "Context"
    }
    reader   = "field"
    fields   = ["Triggered by"]
    required = true
  }

  region "approach" {
    check   = "checkOrderedList"
    field   = "Approach"
    doc     = "Approach are the steps of the approach region's list, numbered or bulleted alike: the fleet writes it ordered, and a document that bullets it is describing the same thing."
    go_type = "[]kinds.Item"
    fill    = "readApproach"
    heading {
      level = 2
      text  = "Approach"
    }
    reader   = "ordered"
    required = true
  }

  region "environment" {
    check   = "checkEnvironmentTable"
    field   = "Environment"
    doc     = "Environment are the rows of the environment table, mapped by column position. Nil for a document with no table, or one whose only row is the template's empty placeholder."
    go_type = "[]Component"
    fill    = "environment"
    heading {
      level = 2
      text  = "Environment"
    }
    reader   = "table"
    columns  = ["Component"]
    required = true
  }

  region "findings" {
    field   = "Findings"
    doc     = "Findings are the level-3 headings inside the findings region with the evidence under each. The titles are the author's (\"Observation 1\" from the template, or whatever the finding was), so nothing here depends on how they are worded."
    go_type = "[]kinds.Section"
    fill    = "readFindings"
    heading {
      level = 2
      text  = "Findings"
    }
    required = true
  }

  region "conclusion" {
    field    = "Conclusion"
    doc      = "Conclusion is the conclusion region's body, the \"**Answer:**\" line included."
    go_type  = "string"
    fill_doc = "readConclusion"
    also "Answer" {
      type = "string"
      doc  = "Answer is the text after \"**Answer:**\", \"\" when the field is absent or unfilled. Either bold spelling the corpus writes is read (kinds.Field)."
    }

    also "Verdict" {
      type = "Verdict"
      doc  = "Verdict is Answer's first word as a value: VerdictUnknown when the answer is empty, or when its first word is none of yes, no, or inconclusive. Answer stays the text, because the sentence after the verdict is usually the useful half of it."
    }

    heading {
      level = 2
      text  = "Conclusion"
    }
    reader   = "field"
    fields   = ["Answer"]
    required = true
  }

  region "recommendation" {
    field = "Recommendation"
    doc   = "Recommendation is the recommendation region's body: what should happen next."
    heading {
      level = 2
      text  = "Recommendation"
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
    field = "Decisions"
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
