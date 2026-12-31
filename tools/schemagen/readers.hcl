# The readers a region may name: the closed set of ways a region's content
# is read. A reader with options lists the region attributes it takes, and
# a region sets those attributes for that reader and for no other.

# Prose. What a region with no reader is.
reader "text" {}

# A list of dash bullets.
reader "items" {}

# A numbered list, whose order means something.
reader "ordered" {}

# A list of checkboxes.
reader "checklist" {}

# Numbered questions, each with lettered options and a resolution.
reader "questions" {}

# A list of links.
reader "references" {}

# The table of decisions a document's resolved questions fill.
reader "decisions" {}

# A table with the columns the region names.
reader "table" {
  options = ["columns"]
}

# Bold labels with a value after each, the ones the region names.
reader "field" {
  options = ["fields"]
}
