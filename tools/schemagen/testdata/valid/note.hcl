type "note" {
  go_package        = "pkg/note"
  generate_headings = true
  generate_skeleton = true
  generate_doc      = true
  doc_comment       = "a parsed note."
  code_prefix       = "nt"

  status "Draft" {}
  status "Done" { finished = true }

  region "steps" {
    heading {
      level  = 2
      prefix = "Step"
    }
    reader = "ordered"
    repeat = true

    region "checks" {
      heading {
        level = 3
        text  = "Checks"
      }
      reader   = "checklist"
      check    = "checkChecks"
      required = true
      field    = "Checks"

      doc = "Checks are every step's checks."

      go_type = "[]Check"

      fill = "readChecks"
    }
  }

  region "outcome" {
    heading {
      level = 2
      text  = "Outcome"
    }
    field    = "Outcome"
    doc      = "Outcome is what the note's steps came to."
    go_type  = "string"
    fill_doc = "readOutcome"

    also "Done" {
      type = "bool"
      doc  = "Done is true when the outcome says so."
    }
  }

  region "entry" {
    heading {
      level  = 2
      prefix = "Entry"
    }
    repeat  = true
    field   = "Entries"
    doc     = "Entries are the note's entries in document order."
    go_type = "[]Entry"
    walked  = true

    region "detail" {
      heading {
        level = 3
        text  = "Detail"
      }
    }
  }

  rule "nt.steps.none" {
    severity = "error"
    since    = 2
    summary  = "A note has no steps."
    fix      = "Add at least one step."
  }
}
