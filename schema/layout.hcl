# The layout model: one document's layout as JSON, written as
# api/layout.schema.json and as the DocumentLayout and Layout* components
# of api/openapi.yaml. A def is an object a property refers to by name.

layout {
  json_schema    = "api/layout.schema.json"
  openapi        = "api/openapi.yaml"
  openapi_root   = "DocumentLayout"
  openapi_prefix = "Layout"
  id             = "https://github.com/donaldgifford/docz/schemas/layout/v1"
  version        = "1.1"
  title          = "docz document layout"
  description    = "One document's layout as pkg/layout computes it (DESIGN-0032 §2): its header, and its sections in document order, each with the component that draws it, its lines, its headings, and that component's facts. Facts carry structure, state, and lines, and never content: a surface takes content from its own render of the lines. Lines are 1-based and inclusive, counted in the source with its frontmatter."

  property "schema_version" {
    type     = "integer"
    const    = 1
    required = true
  }

  property "header" {
    ref      = "header"
    required = true
  }

  property "sections" {
    array    = true
    ref      = "section"
    required = true
  }

  property "inferred" {
    type        = "boolean"
    required    = true
    description = "The regions were inferred from headings; the document has no markers"
  }

  property "problems" {
    array       = true
    ref         = "problem"
    required    = true
    description = "What fell back to a text section, such as facts a type package could not read"
  }

  def "lines" {
    description = "A range of source lines, 1-based and inclusive. An empty range starts on the line after its end"

    property "start" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "end" {
      type     = "integer"
      minimum  = 0
      required = true
    }
  }

  def "header" {
    description = "What a surface draws above the sections, from the frontmatter and the lead paragraph"

    property "eyebrow" {
      type        = "string"
      required    = true
      description = "\"<site> · <type label>\", or whichever of the two exists"
    }

    property "title" {
      type     = "string"
      required = true
    }

    property "id" {
      type     = "string"
      required = true
    }

    property "status" {
      type     = "string"
      required = true
    }

    property "author" {
      type     = "string"
      required = true
    }

    property "created" {
      type     = "string"
      required = true
    }

    property "summary" {
      type        = "object"
      ref         = "lines"
      description = "The lead paragraph a surface lifts into the header; absent when the document opens with anything else"
    }
  }

  def "section" {
    description = "One section: an H2 and everything under it, or a run of regions one component draws"

    property "id" {
      type        = "string"
      required    = true
      description = "The anchor the section is linked by: its H2's id when it has one"
    }

    property "title" {
      type     = "string"
      required = true
    }

    property "kind" {
      type        = "string"
      required    = true
      description = "The region kind its regions share, or empty"
    }

    property "component" {
      type        = "string"
      enum        = ["text", "cards", "scope", "decision", "consequences", "alternatives", "risks", "criteria", "checklist", "phases", "findings", "verdict", "procedures", "scenarios", "last-verified", "questions"]
      required    = true
      description = "The component that draws the section. A surface draws a name it does not know as text"
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "regions" {
      array       = true
      ref         = "region"
      required    = true
      description = "The spans the section is made of, in order: a depth-0 region with the text that introduces it, or text outside every region"
    }

    property "headings" {
      array    = true
      ref      = "heading"
      required = true
    }

    property "facts" {
      ref = "facts"
    }

    property "count" {
      ref = "count"
    }
  }

  def "region" {
    description = "One span of a section: a depth-0 region with the text that introduces it, or text outside every region"

    property "kind" {
      type        = "string"
      required    = true
      description = "Empty for text outside every region"
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "body" {
      type        = "integer"
      minimum     = 1
      required    = true
      description = "The first line of the region itself; lines.start is earlier when text introduces it"
    }
  }

  def "heading" {
    description = "One heading inside a section, with the id its anchor has"

    property "depth" {
      type     = "integer"
      minimum  = 2
      maximum  = 6
      required = true
    }

    property "text" {
      type     = "string"
      required = true
    }

    property "id" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }
  }

  def "problem" {
    description = "Something that could not be laid out as its component and was laid out as text, or an error a check reported for the document, which then carries its code"

    property "message" {
      type     = "string"
      required = true
    }

    property "line" {
      type        = "integer"
      minimum     = 0
      required    = true
      description = "0 when the problem has no one line"
    }

    property "code" {
      type        = "string"
      description = "The code of the finding the problem is, such as open-questions.unread. Absent for a section that only fell back to text"
    }
  }

  def "count" {
    description = "The section's progress: for phases, tasks checked of every task but the skipped; for questions, those resolved of all"

    property "done" {
      type     = "integer"
      minimum  = 0
      required = true
    }

    property "total" {
      type     = "integer"
      minimum  = 0
      required = true
    }
  }

  def "task" {
    description = "One task of a phase, with its state"

    property "id" {
      type     = "string"
      required = true
    }

    property "state" {
      enum     = ["open", "done", "skipped", "deferred"]
      required = true
    }

    property "note" {
      type        = "string"
      description = "A skipped or deferred marker's note"
    }

    property "lines" {
      ref      = "lines"
      required = true
    }
  }

  def "phase" {
    description = "One phase of an implementation plan: its heading, progress, tasks, and the regions that hold them"

    property "token" {
      type     = "string"
      required = true
    }

    property "title" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "done" {
      type        = "integer"
      minimum     = 0
      required    = true
      description = "Checked tasks"
    }

    property "total" {
      type        = "integer"
      minimum     = 0
      required    = true
      description = "Every task but the skipped"
    }

    property "tasks" {
      array    = true
      ref      = "task"
      required = true
    }

    property "task_lists" {
      array    = true
      ref      = "lines"
      required = true
    }

    property "criteria" {
      array    = true
      ref      = "lines"
      required = true
    }
  }

  def "option" {
    description = "One lettered option of an open question"

    property "letter" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "recommended" {
      type     = "boolean"
      required = true
    }
  }

  def "resolution" {
    description = "An open question's resolution line"

    property "choice" {
      type     = "string"
      required = true
    }

    property "date" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }
  }

  def "question" {
    description = "One open question, from its heading through the line before the next"

    property "number" {
      type     = "integer"
      minimum  = 0
      required = true
    }

    property "title" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "options" {
      array    = true
      ref      = "option"
      required = true
    }

    property "resolved" {
      ref = "resolution"
    }

    property "resolutions" {
      array       = true
      ref         = "lines"
      required    = true
      description = "The lines of each blockquote that records the resolution or a revision of it."
    }
  }

  def "card" {
    description = "One card of a section drawn as a row of cards"

    property "kind" {
      type     = "string"
      required = true
    }

    property "variant" {
      enum     = ["ok", "bad", "neutral"]
      required = true
    }

    property "label" {
      type        = "string"
      required    = true
      description = "The card's label when its region has no heading"
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "heading" {
      type        = "integer"
      minimum     = 0
      required    = true
      description = "The line of the heading that labels the card, 0 when it has none and label stands."
    }
  }

  def "cards_facts" {
    description = "A section drawn as a row of cards: goals beside non-goals, in scope beside out of scope, an ADR's consequences"

    property "cards" {
      array    = true
      ref      = "card"
      required = true
    }
  }

  def "alternative" {
    description = "One alternative a document weighed"

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "chosen" {
      type     = "boolean"
      required = true
    }
  }

  def "table" {
    description = "One pipe table"

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "rows" {
      type     = "integer"
      minimum  = 0
      required = true
    }
  }

  def "criterion" {
    description = "One success criterion"

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "executable" {
      type     = "boolean"
      required = true
    }
  }

  def "finding" {
    description = "One finding of an investigation: a level-3 heading and what is under it"

    property "title" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }
  }

  def "step" {
    description = "One step of a procedure, a rollback, or a scenario, with the steps nested under it"

    property "id" {
      type     = "string"
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "children" {
      array    = true
      ref      = "step"
      required = true
    }
  }

  def "procedure" {
    description = "One procedure of a runbook: its steps, its rollback, and the regions that hold them"

    property "token" {
      type     = "string"
      required = true
    }

    property "title" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "steps" {
      array    = true
      ref      = "step"
      required = true
    }

    property "rollback" {
      array    = true
      ref      = "step"
      required = true
    }

    property "step_lists" {
      array    = true
      ref      = "lines"
      required = true
    }

    property "verification" {
      array    = true
      ref      = "lines"
      required = true
    }

    property "rollback_lists" {
      array    = true
      ref      = "lines"
      required = true
    }
  }

  def "scenario" {
    description = "One troubleshooting scenario of a runbook"

    property "index" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "name" {
      type     = "string"
      required = true
    }

    property "line" {
      type     = "integer"
      minimum  = 1
      required = true
    }

    property "lines" {
      ref      = "lines"
      required = true
    }

    property "steps" {
      array    = true
      ref      = "step"
      required = true
    }

    property "step_lists" {
      array    = true
      ref      = "lines"
      required = true
    }
  }

  def "facts" {
    description = "The component's typed data, under the component's name (last_verified for last-verified): structure, state, and lines, never content"

    property "phases" {

      property "phases" {
        array    = true
        ref      = "phase"
        required = true
      }
    }

    property "questions" {

      property "questions" {
        array    = true
        ref      = "question"
        required = true
      }
    }

    property "cards" {
      ref = "cards_facts"
    }

    property "scope" {
      ref = "cards_facts"
    }

    property "consequences" {
      ref = "cards_facts"
    }

    property "decision" {

      property "line" {
        type     = "integer"
        minimum  = 1
        required = true
      }
    }

    property "alternatives" {

      property "form" {
        enum     = ["sections", "items"]
        required = true
      }

      property "alternatives" {
        array    = true
        ref      = "alternative"
        required = true
      }
    }

    property "risks" {

      property "tables" {
        array    = true
        ref      = "table"
        required = true
      }
    }

    property "criteria" {

      property "criteria" {
        array    = true
        ref      = "criterion"
        required = true
      }
    }

    property "checklist" {

      property "items" {
        array    = true
        type     = "integer"
        minimum  = 1
        required = true
      }
    }

    property "findings" {

      property "findings" {
        array    = true
        ref      = "finding"
        required = true
      }
    }

    property "verdict" {

      property "line" {
        type     = "integer"
        minimum  = 1
        required = true
      }

      property "verdict" {
        enum     = ["yes", "no", "inconclusive", "unknown"]
        required = true
      }
    }

    property "procedures" {

      property "procedures" {
        array    = true
        ref      = "procedure"
        required = true
      }
    }

    property "scenarios" {

      property "scenarios" {
        array    = true
        ref      = "scenario"
        required = true
      }
    }

    property "last_verified" {

      property "line" {
        type     = "integer"
        minimum  = 0
        required = true
      }
    }
  }
}
