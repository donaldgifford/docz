type "note" {
  go_package = "pkg/note"

  rule "region.missing" {
    severity = "error"
    since    = 1
    summary  = "Declared twice, and outside its type."
    fix      = "Rename it."
  }
}
