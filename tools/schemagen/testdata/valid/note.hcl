type "note" {
  go_package  = "pkg/note"
  code_prefix = "nt"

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
      required = true
    }
  }

  rule "nt.steps.none" {
    severity = "error"
    since    = 2
    summary  = "A note has no steps."
    fix      = "Add at least one step."
  }
}
