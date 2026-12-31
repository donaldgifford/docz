core {
  go_package = "pkg/finding"
  page       = "docs/codes.md"
  json_dir   = "api/schema"
  version    = 2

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
}
