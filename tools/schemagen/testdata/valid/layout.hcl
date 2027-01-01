layout {
  json_schema    = "api/layout.schema.json"
  openapi_root   = "NoteLayout"
  openapi_prefix = "Layout"
  id             = "https://example.test/schemas/layout/v1"
  version        = "1.0"
  title          = "note layout"
  description    = "A note's layout: its <sections>."

  property "schema_version" {
    type     = "integer"
    const    = 1
    required = true
  }

  property "sections" {
    array       = true
    ref         = "section"
    required    = true
    description = "The sections, in order"
  }

  def "section" {
    description = "One section"

    property "id" {
      type     = "string"
      required = true
    }

    property "state" {
      enum = ["yes", "no"]
    }

    property "lines" {
      array   = true
      type    = "integer"
      minimum = 1
      maximum = 9
    }

    property "facts" {
      ref = "section_facts"
    }
  }

  def "section_facts" {
    property "count" {
      property "done" {
        type     = "integer"
        minimum  = 0
        required = true
      }
    }
  }
}
