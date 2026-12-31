# The readers a region may name: the closed set of ways a region's content
# is read. A reader with options lists the region attributes it takes, and
# a region sets those attributes for that reader and for no other.
#
# A reader with must_read is one whose regions are drawn from what it reads,
# so a region with content it reads nothing from is a finding: the schema
# files give each such reader one rule that names it in an unread attribute.

# Prose. What a region with no reader is.
reader "text" {}

# A list of dash bullets.
reader "items" {
  must_read = true
}

# A numbered list, whose order means something.
reader "ordered" {
  must_read = true
}

# A list of checkboxes.
reader "checklist" {
  must_read = true
}

# Numbered questions, each with lettered options and a resolution.
reader "questions" {
  must_read = true
}

# A list of links.
reader "references" {}

# The table of decisions a document's resolved questions fill.
reader "decisions" {}

# A table with the columns the region names.
reader "table" {
  options   = ["columns"]
  must_read = true
}

# Bold labels with a value after each, the ones the region names.
reader "field" {
  options   = ["fields"]
  must_read = true
}
