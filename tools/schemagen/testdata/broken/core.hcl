core {
  go_package = "pkg/finding"

  rule "region.missing" {
    severity = "fatal"
    since    = 0
    summary  = ""
    fix      = "Add the section."
  }
}
