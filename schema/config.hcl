# What .docz.yaml may hold: every key, its type, and the blocks a repository
# must declare. tools/schemagen writes the tree of known keys and the file's
# JSON Schema from this; run `just gen-schema` after an edit.
#
# A key's type is string, bool, int, strings (a list of strings),
# string_map (a map of strings), object (the keys nested in it), or map
# (any name, each holding the keys nested in it). required is "always" for
# a block every repository must write out, and "private" for one a private
# repository must.

config {
  go_package  = "pkg/docz/config"
  json_schema = "api/schema/docz-config.schema.json"

  key "docs_dir" {
    type     = "string"
    required = "always"
    summary  = "The directory documents live under, relative to the repository root."
  }

  key "types" {
    type     = "map"
    required = "always"
    summary  = "The document types the repository uses, by name. A repository that lists any uses only the ones it lists."

    key "enabled" {
      type    = "bool"
      summary = "Whether the type is scaffolded, created, listed, and checked."
    }

    key "dir" {
      type    = "string"
      summary = "The type's directory under docs_dir."
    }

    key "template" {
      type    = "string"
      summary = "A template path that overrides the local override and the embedded default."
    }

    key "id_prefix" {
      type    = "string"
      summary = "The word a document's id opens with, unique across types."
    }

    key "id_width" {
      type    = "int"
      summary = "How many digits a document's number is padded to."
    }

    key "statuses" {
      type    = "strings"
      summary = "The statuses a document of the type may carry."
    }

    key "status_field" {
      type    = "string"
      summary = "The frontmatter key the status is read from."
    }

    key "plural_label" {
      type    = "string"
      summary = "The type's name in headings and index titles."
    }

    key "aliases" {
      type    = "strings"
      summary = "Other names the type answers to on the command line."
    }
  }

  key "index" {
    type    = "object"
    summary = "How the README index tables are generated."

    key "auto_update" {
      type    = "bool"
      summary = "Regenerate a type's index when a document of it is created."
    }

    key "preserve_header" {
      type    = "bool"
      summary = "Keep the text above the generated table when regenerating."
    }
  }

  key "author" {
    type    = "object"
    summary = "Where a new document's author comes from."

    key "from_git" {
      type    = "bool"
      summary = "Read the author from git's user.name."
    }

    key "default" {
      type    = "string"
      summary = "The author when git gives none."
    }
  }

  key "wiki" {
    type    = "object"
    summary = "The MkDocs and TechDocs integration."

    key "auto_update" {
      type    = "bool"
      summary = "Rebuild the nav when a document is created."
    }

    key "mkdocs_path" {
      type    = "string"
      summary = "Where mkdocs.yml is, relative to the repository root."
    }

    key "plugins" {
      type    = "strings"
      summary = "The MkDocs plugins docz wiki init writes."
    }

    key "markdown_extensions" {
      type    = "strings"
      summary = "The markdown extensions docz wiki init writes."
    }

    key "exclude" {
      type    = "strings"
      summary = "Directories under docs_dir left out of the nav."
    }

    key "nav_titles" {
      type    = "string_map"
      summary = "A nav section's title, by directory name."
    }

    key "docs_dir" {
      type    = "string"
      summary = "The docs_dir docz wiki init writes to mkdocs.yml."
    }

    key "repo_url" {
      type    = "string"
      summary = "The repository's URL for mkdocs.yml."
    }

    key "site_url" {
      type    = "string"
      summary = "The site's URL for mkdocs.yml."
    }

    key "theme" {
      type    = "string"
      summary = "The MkDocs theme docz wiki init writes."
    }
  }

  key "toc" {
    type    = "object"
    summary = "The generated table of contents."

    key "enabled" {
      type    = "bool"
      summary = "Whether docz update writes tables of contents."
    }

    key "min_headings" {
      type    = "int"
      summary = "How many headings a document needs before it gets one."
    }
  }

  key "changelog" {
    type    = "object"
    summary = "Where the repository's changelog is, for tools that read this file."

    key "enabled" {
      type    = "bool"
      summary = "Whether the repository declares a changelog."
    }

    key "file" {
      type    = "string"
      summary = "The changelog's path, relative to the repository root."
    }
  }

  key "api" {
    type    = "object"
    summary = "What docz-api publishes beyond the docz documents."

    key "enabled" {
      type    = "bool"
      summary = "Publish the markdown under docs_dir as pages."
    }

    key "landing_page" {
      type    = "string"
      summary = "The repository's home page; <docs_dir>/index.md when empty."
    }

    key "exclude" {
      type    = "strings"
      summary = "Path prefixes under docs_dir that are never published."
    }

    key "additional_docs" {
      type    = "strings"
      summary = "Markdown outside docs_dir that is published too."
    }
  }

  key "sync" {
    type    = "object"
    summary = "Export targets."

    key "confluence" {
      type    = "object"
      summary = "The Confluence Cloud export."

      key "enabled" {
        type    = "bool"
        summary = "Whether the export is configured; nothing else here is checked until it is."
      }

      key "site" {
        type    = "string"
        summary = "The Cloud site's URL."
      }

      key "space" {
        type    = "string"
        summary = "The space key."
      }

      key "layout" {
        type    = "string"
        summary = "folder, one folder per repository, or page, everything under a parent page."
      }

      key "folder" {
        type    = "string"
        summary = "The folder's title; the repository's name when empty."
      }

      key "parent" {
        type    = "string"
        summary = "The page the folder sits under, or the root page of the page layout."
      }

      key "types" {
        type    = "strings"
        summary = "The types to export; every enabled type but impl when empty."
      }

      key "exclude" {
        type    = "strings"
        summary = "Path prefixes under docs_dir that are never exported."
      }

      key "api_pages" {
        type    = "bool"
        summary = "Also export the api block's landing page and additional docs."
      }

      key "mermaid" {
        type    = "object"
        summary = "How diagrams are exported."

        key "viewer" {
          type    = "string"
          summary = "auto, off, or a diagram viewer's extension key."
        }
      }
    }
  }

  key "access" {
    type    = "object"
    summary = "Who may read the repository through docz-api."

    key "scopes" {
      type     = "strings"
      required = "private"
      summary  = "The scopes that may read it, each <audience>:read."
    }
  }

  key "html" {
    type    = "object"
    summary = "The HTML docz writes for the repository."

    key "theme" {
      type    = "string"
      summary = "The theme of exported pages and the review page."
    }
  }

  key "schema_version" {
    type    = "int"
    summary = "The version of the schema set the repository is held to. A rule newer than it is a warning. Absent means 1."
  }
}
