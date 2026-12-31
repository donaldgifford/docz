type "note" {
  go_package = "pkg/note"

  region "steps" {
    heading {
      level = 2
      text  = "Steps"
    }
    reader  = "numbered"
    columns = ["A"]
  }

  region "owners" {
    heading {
      level = 2
      text  = "Owners"
    }
    reader = "table"

    region "notes" {
      heading {
        level = 3
        text  = "Notes"
      }
      fields = ["Owner"]
    }
  }

  rule "region.missing" {
    severity = "error"
    since    = 1
    summary  = "Declared twice, and outside its type."
    fix      = "Rename it."
  }
}
