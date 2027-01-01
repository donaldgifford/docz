# The rules that belong to no document type. tools/schemagen reads this
# directory and writes the catalogue, the code constants, and the page of
# codes; run `just gen-schema` after an edit.

core {
  go_package     = "pkg/doczcore/finding"
  go_module      = "github.com/donaldgifford/docz/v3"
  switch_package = "pkg/doccheck"
  kinds_package  = "pkg/doczcore/kinds"
  skeleton_dir   = "pkg/docz/doctemplate/templates/schema"
  check_package  = "pkg/doczcore/check"
  owned_kinds    = ["toc", "index"]
  page           = "docs/reference/codes.md"
  json_dir       = "api/schema"

  # The schema set's version. A rule's since names the version it arrived
  # in, and none may name a later one.
  version = 1

  # Every region marker is an HTML comment that opens with this word:
  # <!--docz:summary:start-->.
  marker_prefix = "docz"

  # The one region docz generates rather than reads, and the marker it
  # keeps from before the prefix: <!--toc:start-->.
  toc_marker = "toc"

  # The frontmatter keys docz reads. A required key is one whose absence is
  # a finding.
  # The packages a generated Doc and its switch may name, beside kinds.
  go_import "config" {
    path = "pkg/docz/config"
  }

  go_import "docparse" {
    path = "pkg/doczcore/docparse"
  }

  # How each reader's regions are read in a generated switch: the type of
  # the field, and the expression over body, the region's bytes, and r, the
  # region. A reader with no block here is read by a function the region
  # names in fill.
  reader_go "text" {
    type = "string"
    read = "kinds.Body(body)"
  }

  reader_go "items" {
    type = "[]kinds.Item"
    read = "kinds.ShiftItems(kinds.Items(body), r)"
  }

  reader_go "questions" {
    type = "[]kinds.Question"
    read = "kinds.ShiftQuestions(kinds.OpenQuestions(body), r)"
  }

  reader_go "decisions" {
    type = "[]kinds.Decision"
    read = "kinds.ShiftDecisions(kinds.Decisions(body), r)"
  }

  reader_go "references" {
    type = "[]kinds.Reference"
    read = "kinds.ShiftReferences(kinds.References(body), r)"
  }

  frontmatter "id" {
    go_field = "ID"
    required = true
    summary  = "The type's prefix, a hyphen, and the document's number."
  }

  frontmatter "title" {
    go_field = "Title"
    required = true
    summary  = "The document's title."
  }

  frontmatter "status" {
    go_field = "Status"
    go_type  = "config.Status"
    required = true
    summary  = "One of the type's statuses."
  }

  frontmatter "author" {
    go_field = "Author"
    summary  = "Who wrote the document."
  }

  frontmatter "created" {
    go_field = "Created"
    required = true
    summary  = "The date the document was written, as YYYY-MM-DD."
  }

  frontmatter "schema" {
    summary = "The marker skeleton the document follows, when it is not its type's own."
  }

  rule "checklist.unread" {
    severity = "warning"
    since    = 1
    summary  = "A task list section has content and no checkbox could be read from it."
    fix      = "Write each task as - [ ] followed by the task."
    unread   = "checklist"
  }

  rule "config.access.unset" {
    severity = "warning"
    since    = 1
    summary  = "The configuration names no scope under access, so docz-api would refuse the repository if it is private."
    fix      = "Add an access block with a scope, such as public:read, or ignore it for a public repository."
  }

  rule "config.block.missing" {
    severity = "error"
    since    = 1
    summary  = "The configuration leaves out a block every repository must write: docs_dir, types, or, for a private repository, a scope under access."
    fix      = "Write the block out; docz init shows each one."
  }

  rule "config.invalid" {
    severity = "error"
    since    = 1
    summary  = "A value in the configuration is one docz cannot use."
    fix      = "Correct the value the finding names."
  }

  rule "config.key.unknown" {
    severity = "warning"
    since    = 1
    summary  = "The configuration holds a key docz does not read."
    fix      = "Correct the spelling, or remove the key."
  }

  rule "config.schema-version.unknown" {
    severity = "warning"
    since    = 1
    summary  = "The configuration states a schema version newer than this docz knows."
    fix      = "Upgrade docz, or lower schema_version in .docz.yaml to a version this docz knows. Until then the repository is read at the newest version it does know."
  }

  rule "config.theme.unknown" {
    severity = "warning"
    since    = 1
    summary  = "html.theme names a theme docz does not have, and the default is used."
    fix      = "Name one of the themes the finding lists."
  }

  rule "config.type.custom" {
    severity = "warning"
    since    = 1
    summary  = "The configuration declares a type that is not built in. Commands print it as a note, and docz validate does not report it."
    fix      = "Nothing, if the type is meant; correct the name if it is a typo."
  }

  rule "config.type.removed" {
    severity = "warning"
    since    = 1
    summary  = "The configuration declares plan, which was a built-in type through v1 and is now read as a custom type."
    fix      = "Keep the block to go on using it as a custom type, or remove it."
  }

  rule "config.unparseable" {
    severity = "error"
    since    = 1
    summary  = "The configuration file is not YAML docz can read."
    fix      = "Correct the syntax, or the value of the wrong type, at the line the finding names."
  }

  rule "content.no-table" {
    severity = "warning"
    since    = 1
    summary  = "A section whose kind is a table is written as prose."
    fix      = "Write the section as a table with the template's columns."
    unread   = "table"
  }

  rule "content.not-bullets" {
    severity = "warning"
    since    = 1
    summary  = "A section whose kind is a list of bullets has content and no bullet."
    fix      = "Write each entry as a dash bullet."
    unread   = "items"
  }

  rule "content.not-ordered" {
    severity = "warning"
    since    = 1
    summary  = "A section that is a sequence has a bullet where a numbered item belongs."
    fix      = "Number the list so the order can be followed."
  }

  rule "content.table-columns" {
    severity = "warning"
    since    = 1
    summary  = "A table is missing a column its kind reads."
    fix      = "Add the missing column to the header row, as the template has it."
  }

  rule "field.unread" {
    severity = "warning"
    since    = 1
    summary  = "A section read by its bold labels has content and none of its labels."
    fix      = "Write each value on a line that opens with its label in bold, like **Answer:** Yes."
    unread   = "field"
  }

  rule "file.crlf" {
    severity = "error"
    since    = 1
    summary  = "The file holds a bare carriage return, one that is not part of a CRLF line ending."
    fix      = "Convert the file's line endings to LF or CRLF throughout."
  }

  rule "file.name" {
    severity = "error"
    since    = 1
    summary  = "The filename is not a docz filename, or its number is not the id's number."
    fix      = "Rename the file to its id's number and a slug, like 0001-some-slug.md."
  }

  rule "frontmatter.created" {
    severity = "warning"
    since    = 1
    summary  = "The created date is absent or is not YYYY-MM-DD."
    fix      = "Set created to the date the document was written, as YYYY-MM-DD."
  }

  rule "frontmatter.id-number" {
    severity = "error"
    since    = 1
    summary  = "The id's number is not as many digits as the type uses."
    fix      = "Pad the id's number to the type's width, as in RFC-0001."
  }

  rule "frontmatter.id-prefix" {
    severity = "error"
    since    = 1
    summary  = "The id is absent, is not a prefix and a number, or has another type's prefix."
    fix      = "Set id to the type's prefix, a hyphen, and the document's number."
  }

  rule "frontmatter.missing" {
    severity = "error"
    since    = 1
    summary  = "The document has no YAML frontmatter block, or the block does not parse."
    fix      = "Open the file with a frontmatter block between two --- lines, as the template has it."
  }

  rule "frontmatter.status" {
    severity = "error"
    since    = 1
    summary  = "The status is absent or is not one the type allows."
    fix      = "Set status to one of the type's statuses, or run docz status set."
  }

  rule "frontmatter.title" {
    severity = "warning"
    since    = 1
    summary  = "The title is empty or still holds the template's placeholder."
    fix      = "Set title to the document's own title."
  }

  rule "index.drift" {
    severity = "warning"
    since    = 1
    summary  = "A generated index table does not match the documents beside it."
    fix      = "Run docz update to regenerate the table."
  }

  rule "marker.in-fence" {
    severity = "warning"
    since    = 1
    summary  = "A marker-shaped line sits inside a fenced block, where it is text and opens no region."
    fix      = "Move the marker out of the fence, or leave it if it is an example."
  }

  rule "marker.spelling" {
    severity = "warning"
    since    = 1
    summary  = "A marker was read but is not spelled the way docz writes it."
    fix      = "Run docz validate --fix, which rewrites the marker in place."
  }

  rule "marker.stray-end" {
    severity = "error"
    since    = 1
    summary  = "An end marker has no start marker before it."
    fix      = "Add the start marker above the section, or remove the end marker."
  }

  rule "marker.unclosed" {
    severity = "error"
    since    = 1
    summary  = "A start marker is never closed."
    fix      = "Add the matching end marker below the section."
  }

  rule "open-questions.no-options" {
    severity = "warning"
    since    = 1
    summary  = "A question has no lettered options under it."
    fix      = "List the options under the question as - a., - b., and so on."
  }

  rule "open-questions.numbering" {
    severity = "error"
    since    = 1
    summary  = "A question's number does not follow the one before it."
    fix      = "Renumber the questions in order from 1."
  }

  rule "open-questions.unread" {
    severity = "error"
    since    = 1
    summary  = "The open-questions section has content and no question could be read from it."
    fix      = "Write each question as a heading like \"### 1. Title\" with lettered options under it."
    unread   = "questions"
  }

  rule "ordered.unread" {
    severity = "warning"
    since    = 1
    summary  = "A section read as a numbered list has content and no list."
    fix      = "Write the steps as a numbered list."
    unread   = "ordered"
  }

  rule "references.no-link" {
    severity = "warning"
    since    = 1
    summary  = "A reference has no link."
    fix      = "Give the reference a markdown link to what it names."
  }

  rule "region.duplicate-singleton" {
    severity = "error"
    since    = 1
    summary  = "A region that a document or its parent holds once appears again."
    fix      = "Merge the two sections into one, or remove the second pair of markers."
  }

  rule "region.inferred" {
    severity = "warning"
    since    = 1
    summary  = "The document has no markers, so its regions were found from its headings."
    fix      = "Run docz validate --fix to write the markers."
  }

  rule "region.missing" {
    severity = "error"
    since    = 1
    summary  = "A region the schema requires is not in the document."
    fix      = "Add the section with its heading and markers, where the template has it."
  }

  rule "region.wrong-parent" {
    severity = "error"
    since    = 1
    summary  = "A region sits outside the region its kind belongs in."
    fix      = "Move the section, with its markers, inside its parent's markers."
  }

  rule "schema.name" {
    severity = "error"
    since    = 1
    summary  = "The frontmatter's schema name is not lower-case letters, digits, hyphens, and underscores."
    fix      = "Rename the schema to those characters only."
  }

  rule "schema.unresolved" {
    severity = "error"
    since    = 1
    summary  = "The frontmatter's schema name resolves to no skeleton."
    fix      = "Name a schema that exists under the templates directory, or remove the key."
  }

  rule "steps.not-ordered" {
    severity = "error"
    since    = 1
    summary  = "A steps section is a bullet list with no numbered item."
    fix      = "Number the steps so they can be followed and addressed."
  }

  rule "tasks.nested-checkbox" {
    severity = "error"
    since    = 1
    summary  = "A checkbox is indented under another item, where it is not read as a task."
    fix      = "Move the checkbox to the top level of the task list, or make it plain text."
  }

  rule "tasks.not-checkbox" {
    severity = "error"
    since    = 1
    summary  = "A task list item is not a checkbox."
    fix      = "Write the item as - [ ] followed by the task."
  }

  rule "template.render" {
    severity = "error"
    since    = 1
    summary  = "A type's template is not valid text/template, or asks for data docz does not supply."
    fix      = "Fix the template's actions; docz template show prints the embedded one."
  }

  rule "template.unresolved" {
    severity = "error"
    since    = 1
    summary  = "A type's template resolves nowhere: no configured path, no file under the templates directory, and no embedded default."
    fix      = "Add the template file, or point the type's template key at one."
  }

  rule "toc.missing" {
    severity = "warning"
    since    = 1
    summary  = "The schema requires a table of contents and the document has no marker pair for one."
    fix      = "Add the toc marker pair below the title and run docz update."
  }

  rule "toc.stale" {
    severity = "warning"
    since    = 1
    summary  = "The table of contents does not match the document's headings."
    fix      = "Run docz update to regenerate it."
  }
}
