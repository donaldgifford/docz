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

  rule "note.late" {
    severity = "error"
    since    = 3
    summary  = "Arrives in a version the set has not reached."
    fix      = "Raise the set's version first."
  }
}

config {
  key "docs" {
    type = "path"
  }

  key "types" {
    type     = "map"
    required = "sometimes"
  }

  key "name" {
    type = "string"

    key "inner" {
      type = "bool"
    }
  }

  key "name" {
    type = "string"
  }
}
