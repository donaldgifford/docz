core {
  go_package     = "pkg/finding"
  go_module      = "example.com/demo"
  switch_package = "pkg/doccheck"
  kinds_package  = "pkg/kinds"
  skeleton_dir   = "templates/schema"
  check_package  = "pkg/check"
  owned_kinds    = ["toc"]
  page           = "docs/codes.md"
  json_dir       = "api/schema"
  version        = 2

  go_import "docparse" {
    path = "pkg/docparse"
  }

  reader_go "ordered" {
    type = "[]kinds.Step"
    read = "kinds.Steps(body)"
  }

  rule "region.missing" {
    severity = "error"
    since    = 1
    summary  = "A section the schema requires is not in the document."
    fix      = "Add the section, with its heading, where the template has it."
  }

  rule "toc.stale" {
    severity = "warning"
    since    = 1
    summary  = "The table of contents does not match the headings."
    fix      = "Run the update command to regenerate it."
  }

  rule "steps.unread" {
    severity = "warning"
    since    = 2
    summary  = "A steps section has content and no numbered item."
    fix      = "Number the steps."
    unread   = "ordered"
  }

  rule "checks.unread" {
    severity = "warning"
    since    = 2
    summary  = "A checks section has content and no checkbox."
    fix      = "Write each check as a checkbox."
    unread   = "checklist"
  }
}

config {
  go_package  = "pkg/settings"
  json_schema = "api/schema/settings.schema.json"

  key "dir" {
    type     = "string"
    required = "always"
    summary  = "Where the notes are."
  }

  key "kinds" {
    type = "map"

    key "enabled" {
      type = "bool"
    }

    key "labels" {
      type = "strings"
    }
  }

  key "site" {
    type = "object"

    key "titles" {
      type = "string_map"
    }

    key "depth" {
      type = "int"
    }

    key "readers" {
      type     = "strings"
      required = "private"
    }
  }
}
