core {
  go_package = "pkg/finding"
  version    = 1

  rule "region.missing" {
    severity = "fatal"
    since    = 0
    summary  = ""
    fix      = "Add the section."
  }
}
