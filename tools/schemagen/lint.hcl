# hclkit's lint schema for docz's schema files (`just schema-lint`). It
# holds the top-level shape: which blocks a file may open and what each
# must say about where its output goes. The generator's own validator
# checks the rules inside them.

block "core" {
  labels = 0
}

block "type" {
  labels = 1
}

block "config" {
  labels = 0
}

block "layout" {
  labels = 0
}

attribute "go_package" {
  block    = "core"
  required = true
  type     = string
}

attribute "page" {
  block = "core"
  type  = string
}

attribute "json_dir" {
  block = "core"
  type  = string
}

attribute "kinds_package" {
  block = "core"
  type  = string
}

attribute "skeleton_dir" {
  block = "core"
  type  = string
}

attribute "go_module" {
  block = "core"
  type  = string
}

attribute "switch_package" {
  block = "core"
  type  = string
}

attribute "version" {
  block    = "core"
  required = true
  type     = number
}

attribute "marker_prefix" {
  block = "core"
  type  = string
}

attribute "toc_marker" {
  block = "core"
  type  = string
}

attribute "go_package" {
  block    = "type"
  required = true
  type     = string
}

attribute "code_prefix" {
  block = "type"
  type  = string
}

attribute "generate_headings" {
  block = "type"
  type  = bool
}

attribute "generate_skeleton" {
  block = "type"
  type  = bool
}

attribute "generate_doc" {
  block = "type"
  type  = bool
}

attribute "doc_comment" {
  block = "type"
  type  = string
}

unique {
  block_kind = "type"
  attribute  = "go_package"
}

attribute "go_package" {
  block = "config"
  type  = string
}

attribute "json_schema" {
  block = "config"
  type  = string
}

attribute "check_package" {
  block = "core"
  type  = string
}

attribute "owned_kinds" {
  block = "core"
  type  = list(string)
}
