# The runbook type: its statuses and the rules its package reports.

type "runbook" {
  go_package        = "pkg/runbook"
  generate_headings = true
  generate_skeleton = true

  status "Draft" {}
  status "Active" { finished = true }
  status "Needs Review" {}
  status "Deprecated" {}

  region "last-verified" {
    check = "checkLastVerifiedTable"
    heading {
      level = 2
      text  = "Last Verified"
    }
    reader   = "table"
    columns  = ["Date", "PR", "Commit", "Verified by"]
    required = true
  }

  region "overview" {
    heading {
      level = 2
      text  = "Overview"
    }
    reader   = "field"
    fields   = ["Service", "Owner"]
    required = true
  }

  region "when" {
    check = "checkItems"
    heading {
      level = 2
      text  = "When to Use"
    }
    reader   = "items"
    required = true
  }

  region "prerequisites" {
    check = "checkItems"
    heading {
      level = 2
      text  = "Prerequisites"
    }
    reader   = "items"
    required = true
  }

  region "procedure" {
    heading {
      level  = 3
      prefix = "Procedure"
    }
    required = true
    repeat   = true

    region "steps" {
      check = "checkSteps"
      heading {
        level = 4
        text  = "Steps"
      }
      reader   = "ordered"
      required = true
    }

    region "verification" {
      check = "checkItems"
      heading {
        level = 4
        text  = "Verification"
      }
      reader   = "items"
      required = true
    }

    region "rollback" {
      heading {
        level = 4
        text  = "Rollback"
      }
      required = true
    }
  }

  region "scenario" {
    heading {
      level  = 3
      prefix = "Scenario:"
    }
    required = true
    repeat   = true

    region "steps" {
      check = "checkSteps"
      heading {
        level = 4
        text  = "Steps"
      }
      reader   = "ordered"
      required = true
    }
  }

  region "escalation" {
    check = "checkEscalationTable"
    heading {
      level = 2
      text  = "Escalation"
    }
    reader   = "table"
    columns  = ["Who", "When", "How"]
    required = true
  }

  region "references" {
    check = "checkReferences"
    heading {
      level = 2
      text  = "References"
    }
    reader   = "references"
    required = true
  }

  region "open-questions" {
    check = "checkOpenQuestions"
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

  rule "runbook.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "runbook.procedure.duplicate-token" {
    severity = "error"
    since    = 1
    summary  = "Two procedures claim one token, so their steps cannot be addressed."
    fix      = "Give each procedure heading its own token, as in Procedure 1 and Procedure 2."
  }

  rule "runbook.procedure.no-title" {
    severity = "warning"
    since    = 1
    summary  = "A procedure heading has no title."
    fix      = "Write the title after the colon in the procedure's heading."
  }

  rule "runbook.procedure.no-steps" {
    severity = "error"
    since    = 1
    summary  = "A procedure has no steps."
    fix      = "Add a numbered list under the procedure's Steps heading."
  }

  rule "runbook.step.empty" {
    severity = "error"
    since    = 1
    summary  = "A step is a numbered item with no text."
    fix      = "Write what the step does, or remove the item."
  }

  rule "runbook.step.unordered" {
    severity = "warning"
    since    = 1
    summary  = "A bullet sits at the top level of a list of numbered steps."
    fix      = "Number the item, or indent it under the step it belongs to."
  }

  rule "runbook.scenario.no-symptom" {
    severity = "warning"
    since    = 1
    summary  = "A troubleshooting scenario does not say what its symptom is."
    fix      = "Fill the scenario's **Symptom:** line."
  }

  rule "runbook.scenario.no-steps" {
    severity = "error"
    since    = 1
    summary  = "A troubleshooting scenario has no steps."
    fix      = "Add a numbered list of what to do under the scenario."
  }

  rule "runbook.overview.no-owner" {
    severity = "warning"
    since    = 1
    summary  = "The overview names no owner."
    fix      = "Fill the **Owner:** line in the overview."
  }

  rule "runbook.status.no-procedure" {
    severity = "error"
    since    = 1
    summary  = "An Active runbook has no procedure in it to run."
    fix      = "Add a procedure, or move the status back to Draft."
  }

  rule "runbook.last-verified.bad-date" {
    severity = "error"
    since    = 1
    summary  = "The Last Verified row's date is not YYYY-MM-DD."
    fix      = "Write the date as YYYY-MM-DD."
  }

  rule "runbook.last-verified.bad-pr" {
    severity = "warning"
    since    = 1
    summary  = "The Last Verified row's PR is neither #N nor a URL."
    fix      = "Write the PR as #N or as its URL."
  }

  rule "runbook.last-verified.bad-commit" {
    severity = "error"
    since    = 1
    summary  = "The Last Verified row's commit is not 7 to 40 hex characters."
    fix      = "Write the commit's SHA, short or whole."
  }

  rule "runbook.last-verified.no-verifier" {
    severity = "error"
    since    = 1
    summary  = "The Last Verified row has a date and names nobody who ran the runbook."
    fix      = "Name who ran it in the row's Verified By cell."
  }

  rule "runbook.last-verified.extra-rows" {
    severity = "warning"
    since    = 1
    summary  = "The Last Verified table has more than one row, and only the first is read."
    fix      = "Replace the row when the runbook is run again; do not add one."
  }

  rule "runbook.last-verified.missing" {
    severity = "warning"
    since    = 1
    summary  = "An Active runbook has never been verified."
    fix      = "Run the runbook and fill the Last Verified row."
  }
}
