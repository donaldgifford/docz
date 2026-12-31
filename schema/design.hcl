# The design type: its statuses and the rules its package reports.

type "design" {
  go_package = "pkg/design"

  status "Draft" {}
  status "In Review" {}
  status "Approved" { finished = true }
  status "Implemented" { finished = true }
  status "Abandoned" {}

  rule "design.parse" {
    severity = "error"
    since    = 1
    summary  = "The document could not be read as this type: it has no frontmatter, or it holds a bare carriage return."
    fix      = "Fix the finding the general rules report for the same document; this one goes with it."
  }

  rule "design.goals.empty" {
    severity = "warning"
    since    = 1
    summary  = "The goals section has no items in it."
    fix      = "List each goal as a bullet."
  }

  rule "design.status.open-question" {
    severity = "error"
    since    = 1
    summary  = "A question is still open at a status that says the document is settled (Approved or Implemented)."
    fix      = "Resolve the question with a > **Resolved DATE: (a).** blockquote under it, or move the status back."
  }

  rule "design.decisions.mismatch" {
    severity = "warning"
    since    = 1
    summary  = "A resolved question has no row in the decisions table, or a row has no question."
    fix      = "Add the missing row, or remove the row that names no question."
  }
}
