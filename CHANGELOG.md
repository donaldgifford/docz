# Changelog

All notable changes to this project are documented here. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
this project adheres to [Semantic Versioning](https://semver.org/).
## [unreleased]

### Features

- *(schemagen)* Add the generator's loader and schema model over hclkit
- *(schemagen)* Take the schema directory and the output root as arguments
- *(schema)* Write the core rules as schema/core.hcl
- *(schema)* Write the six type schema files with statuses and rules
- *(schemagen)* Generate the code catalogue into the finding package
- *(schemagen)* [**breaking**] Generate every package's code constants from the schema
- *(schemagen)* Generate docs/reference/codes.md, a section per code
- *(schema)* Add every region to the six type schema files
- *(schema)* Declare the frontmatter keys and the marker prefix in core.hcl
- *(schemagen)* Hold a region's reader to a closed set
- *(schemagen)* Generate the schema model as JSON under api/schema
- *(api)* Add the closed JSON Schema for the schema files
- *(cli)* Add docz schema
- *(cli)* Add docz explain
- *(validate)* Give every reader an unread rule
- *(schema)* Write schema/config.hcl, every key .docz.yaml may hold
- *(schema)* Generate a JSON Schema for .docz.yaml
- *(config)* Generate the tree of known keys as Go data
- *(config)* [**breaking**] Return findings from Config.Validate
- *(config)* Add Check, the findings of a .docz.yaml's bytes
- *(validate)* Report the configuration's findings first
- *(cli)* Add the config array to validate's JSON contract
- *(types)* Add Read, one lenient call for the model and every finding
- *(doccheck)* Add the switch from a type's name to its package
- *(ingest)* Log each document that has errors
- *(layout)* Give a layout problem a code
- *(httpapi)* Report a document's errors as layout problems
- *(schemagen)* Generate pkg/adr's tables, skeleton, Doc, and region switch
- *(finding)* Add the schema set's version and resolve severities at one
- *(config)* Add schema_version, the version a repository is held to
- *(validate)* Report findings at the repository's schema version
- *(schemagen)* Generate every type's heading table and skeleton
- *(schemagen)* Generate Doc for rfc, design, and investigation
- *(schemagen)* Generate the kind catalogue from the schema files
- *(schemagen)* Generate Doc for impl and runbook
- *(schemagen)* Generate the layout model's schema and OpenAPI components

### Bug Fixes

- *(schemagen)* Mark the report line's unchecked write as every command's is
- *(config)* Read the file with the yaml module the library already uses

### Refactor

- [**breaking**] Move the module path to github.com/donaldgifford/docz/v3
- [**breaking**] Move docz's own packages to pkg/docz
- [**breaking**] Add pkg/doczcore/docfile for what readers and writers share
- [**breaking**] Split validate and docwrite between the two trees
- *(validate)* Take each finding's severity from the catalogue
- *(ingest)* Run config.Check for the required blocks
- *(validate)* Call pkg/doccheck for the type tier

### Documentation

- Add DESIGN-0033 and IMPL-0038 for the schema and generator as v3
- *(investigation)* INV-0042, archived and removed repositories
- *(investigation)* Settle INV-0042's open questions
- *(investigation)* Confirm that a repository made private stays readable
- *(investigation)* Say when a repository made private is hidden
- *(adr)* Add ADR-0006, docz v3 ends the v1 shape freeze
- *(impl)* Tick IMPL-0038 Phase 0's finished tasks and name what is left
- *(ci)* Record the v3 beta line and what a v2 fix from release/v2 takes
- Start the v2 to v3 migration guide
- Bring the READMEs and CLAUDE.md files to the v3 layout
- *(adr)* Note in ADR-0001 and ADR-0002 that ADR-0006 ends the freeze
- *(impl)* Record Phase 0's checks and defer the merge and the tag
- *(impl)* Tick the schema file tasks of IMPL-0038 Phase 1
- *(wiki)* Add the finding codes page to the nav under Reference
- *(claude)* Record the schema files, the generator, and the catalogue
- *(impl)* Record Phase 1's checks and defer the merge and the tag
- *(impl)* Record the new unread rules' counts
- Document docz schema and docz explain
- *(migrating)* Note the three new unread warnings
- *(impl)* Record Phase 2's checks and defer the merge and the tag
- Describe the config's findings and Config.Validate's new shape
- *(impl)* Record Phase 3's checks and defer the merge and the tag
- Record the ADR trial, the schema versions, and IMPL-0038's progress
- *(impl)* Record the trial gate's answer
- Record the generated type packages
- Record the generated kind catalogue and what Phase 5 has left

### Testing

- *(check)* Give the general rules their own tests and hold the split
- *(consumer)* Name the consumer module's files for the v3 layout
- *(schemagen)* Hold the rule validator to every problem and its position
- *(layer)* Name hclkit, hcl, and go-cty as refused under pkg/
- *(catalogue)* Hold the code catalogue closed both ways
- *(schemagen)* Hold the schema's regions to the tables and skeletons
- *(check)* Hold the schema's readers to the kind catalogue
- *(cli)* Hold docz schema and docz explain in the contract test
- *(ui)* Mark docz schema's list as an output docz-review never reads
- *(config)* Hold Validate's findings to the catalogue
- *(layer)* Hold the importers of a type package to a list
- *(consumer)* Call Read and pkg/doccheck from outside the module
- *(schemagen)* Delete the heading-table and skeleton agreement tests
- *(ui)* Scope the session menu's provider check to the menu

### Miscellaneous Tasks

- *(publish)* Fail when a chart push fails
- *(chart)* Bump charts/docz to 2.0.0-beta.1 for 3.0.0-beta.1
- *(just)* Add gen-schema and gen-schema-check
- *(just)* Add schema-fmt and schema-lint over hclkit's CLI
- Run the schema checks in just ci and on every pull request
- *(chart)* Bump charts/docz to 2.0.0-beta.2 for v3.0.0-beta.2
- *(chart)* Bump charts/docz to 2.0.0-beta.3 for v3.0.0-beta.3
- *(config)* Write this repository's access scope out
- *(chart)* Bump charts/docz to 2.0.0-beta.4 for v3.0.0-beta.4
- *(chart)* Bump charts/docz to 2.0.0-beta.5
- Ignore a stray schemagen build at the root
- *(ui)* Install the design system from npmjs.org
- *(chart)* Renumber the v3 beta to v3.0.0-beta.1

## [2.11.0] - 2026-12-30

### Features

- *(validate)* Report sections docz cannot read as errors

### Documentation

- *(inv)* INV-0042, docz validate as a lint
- Write five documents' open questions in the format docz reads

### Miscellaneous Tasks

- *(chart)* Bump charts/docz to 1.9.0 for 2.11.0

## [2.10.0] - 2026-12-29

### Features

- *(api)* Add the document layout's schema
- *(api)* Embed the layout schema and hold it closed
- *(layout)* Add pkg/layout with Build and the model's types
- *(layout)* Cut a document into spans as the exporter does
- *(layout)* Add the kind-to-component table
- *(layout)* Group spans into sections, one per H2
- *(layout)* Give sections and headings their ids
- *(layout)* Add the header, with the lead paragraph's lines
- *(layout)* Define a facts type per component and close the schema
- *(layout)* Read an IMPL's phases into the phases facts
- *(layout)* Read open questions into the questions facts
- *(layout)* Read the runbook, ADR, and investigation facts
- *(layout)* Read the line-range facts of the remaining components
- *(layout)* Leave a section with no facts as text
- *(layout)* Give a section its count for the rail
- *(api)* Specify getDocLayout in OpenAPI 1.10.0
- *(api)* Serve a document's layout model
- *(cli)* Carry the layout model in docz inspect
- *(theme)* Generate the docz theme from the design system
- *(site)* Draw every document surface in the docz theme
- *(site)* Return a rendered document's top-level blocks with their lines
- *(site)* Draw a document's sections from its layout model
- *(site)* Take heading ids from the layout model by line
- *(site)* Read a document through its layout model
- *(site)* Draw one header from the layout model
- *(site)* Move the reader's metadata into a closed Details disclosure
- *(site)* Keep the model's rail as a disclosure below 1181px
- *(site)* Fall back to the flat render without a word
- *(site)* Send an old ?tab= link to its section
- *(site)* Draw an IMPL's phases as cards
- *(site)* Draw open questions as disclosures
- *(site)* Draw scope and goals as paired cards
- *(site)* Draw an ADR's decision, consequences, and alternatives
- *(site)* Draw an RFC's risks and success criteria
- *(site)* Draw an investigation's findings and verdict
- *(site)* Draw a runbook's procedures and scenarios
- *(site)* Draw a runbook's prerequisites and last run

### Bug Fixes

- *(layout)* Drop a region that overlaps the one before it
- *(api)* Give the layout's schema_version a type
- *(layout)* Keep a section's last inferred child region
- *(layout)* Read no decision from a region that opens with a heading
- *(html)* Write a phase's tasks once, in the list that holds them
- *(site)* Cut the ToC block only between markers on lines of their own

### Refactor

- *(html)* Build the page's tabs from the layout model
- *(html)* Lay sections out from the layout model's facts
- *(html)* Delete what moved to the layout model
- *(site)* Delete the document pane

### Documentation

- Amend DESIGN-0032 for what IMPL-0036's questions decided
- *(pkg)* Describe pkg/layout, and fix two lint findings
- *(pkg)* Describe the layout model's facts
- *(impl)* Check that the exporter's signatures are unchanged
- *(impl)* Check the exporter's goldens, hashes, fuzz, and safety tests
- *(impl)* Check that the fragment fixtures the UI embeds do not move
- *(pkg)* Record that the layout lives in pkg/layout
- *(impl)* Check the MCP server gains nothing from the layout model
- Record the layout model's two outlets
- *(impl)* Close IMPL-0036 phase 4, the compose comparison deferred
- *(impl)* Defer the design-system bump to its own pull request
- *(impl)* Check the document view stays behind the route's lazy boundary
- Record the reader's document view and the docz theme
- *(impl)* Check the components' parts are in tokens.css
- Record the components, the parity test, and its path filter
- Replace the document pane's notes with the document view's
- *(impl)* Withdraw IMPL-0031
- *(impl)* Revise IMPL-0037 for what IMPL-0036 taught
- *(impl)* Defer IMPL-0036's release tasks to the maintainer
- *(impl)* Check IMPL-0036's testing plan

### Styling

- *(review)* Format the review fixture script

### Testing

- *(layout)* Hold pkg/layout to importing no renderer
- *(layout)* Add a golden layout for every corpus document
- *(api)* Validate every golden layout against the schema
- *(layout)* Add FuzzBuild, and clamp an empty region's span
- *(consumer)* Build a layout from outside the module
- *(layout)* Hold the type packages to one lazy read by region kind
- *(layout)* Hold every line in a section's facts inside the section
- *(layout)* Hold each component to a small document written for it
- *(html)* Benchmark Render before and after the move to the model
- *(api)* Hold getDocLayout to the OpenAPI contract
- *(api)* Cover the layout handler
- *(cli)* Regenerate the inspect contract fixtures with the layout
- *(review)* Accept a docz inspect with and without a layout
- *(review)* Wait for the document before selecting in it
- *(site)* Serve the demo documents' layout models from MSW
- *(site)* Hold the view's fallback to text
- *(site)* Wait for the rail's disclosure to open before following a link
- *(site)* Hold the rail for a document of each type
- *(site)* Hold every component to the nodes the pipeline rendered
- *(site)* Hold the rail to no count
- *(site)* Draw a diagram and a widget inside a component
- *(site)* Draw every component for a corpus document that has it
- *(site)* Hold the view and the Go page to one outline
- *(site)* Move the XSS gate to the document view
- Delete the fragment fixtures and their generators
- *(site)* Hold HTML sinks to MermaidBlock
- *(site)* Sweep the document view's components with axe
- *(site)* Cover the reader's components in a browser
- *(site)* Run the a11y and rendering specs on the document view
- *(site)* Hold every reader e2e spec to no fragment request

### Miscellaneous Tasks

- *(chart)* Bump charts/docz to 1.8.0 for 2.10.0

## [2.9.2] - 2026-12-29

### Documentation

- Add DESIGN-0032 and its two implementation plans
- *(ui)* Add the DESIGN-0032 mockup

### Miscellaneous Tasks

- *(ui)* Bump the design system to 0.7.0

## [2.9.1] - 2026-12-28

### Bug Fixes

- *(ingest)* Hide a repository that was made private

### Documentation

- Say what happens to a repository made private

### Miscellaneous Tasks

- *(chart)* Bump docz to 1.7.1 for 2.9.1

## [2.9.0] - 2026-12-28

### Features

- *(auth)* Show an OIDC user's name and not their subject

### Bug Fixes

- *(ui)* Drop a queued notice once the ingests have ended, and explain 0 documents

### Documentation

- Record the homelab run and set the 2.9.0 versions
- Complete IMPL-0035 and move what is left to issues

## [2.9.0-beta.1] - 2026-12-26

### Features

- *(ingest)* Judge a repository's config before reading its files
- *(store)* Record ingest outcomes, and hide removed repositories
- *(repocheck)* Find docz repositories the webhooks missed
- *(adminapi)* List every docz repository's ingest, and act on it
- *(ui)* The ingest status page
- *(chart)* Grant scopes and trust issuers without MCP

### Documentation

- *(doctemplate)* Say what access: means for a private repository
- *(impl)* IMPL-0035 Phase 3
- *(impl)* IMPL-0035 Phase 4
- *(impl)* IMPL-0035 Phase 5
- *(impl)* IMPL-0035 Phase 6

### Testing

- *(githubapp)* Parse the fake GitHub's page numbers as int

### Miscellaneous Tasks

- *(release)* Prepare v2.9.0-beta.1

## [2.8.3] - 2026-12-26

### Documentation

- *(impl)* IMPL-0035 Phase 2

### Performance

- *(githubapp)* Read a repository's files in GraphQL batches

### Miscellaneous Tasks

- *(chart)* Set charts/docz to 1.6.3 for v2.8.3

## [2.8.2] - 2026-12-26

### Features

- *(plugins)* Support docz and docz-html in Codex
- *(ingest)* Name the empty-repository and no-manifest outcomes

### Bug Fixes

- *(ci)* Bump mise-action to v5 in the Windows install check
- *(ui)* Es-toolkit 1.54.0 and parse5 8.1.1 for two advisories
- *(webhook)* Ingest an unknown repository when a push brings its manifest
- *(queue)* Finish quietly when there is nothing to ingest

### Documentation

- *(impl)* Record the v2.8.0 release and close out IMPL-0034
- *(inv)* Add INV-0040, the manual Windows test plan on an Arm VM
- *(inv)* Note in INV-0040 that v2.8.0 was cut
- *(impl)* Record the claude-skills copy of the three plugins
- *(investigation)* INV-0041, repositories docz-api never ingests
- *(design)* DESIGN-0031, a repository ingest page
- *(design)* Record the answers for DESIGN-0031 and INV-0041
- *(design)* Settle DESIGN-0031 questions 12 and 13
- *(impl)* IMPL-0035, missed repositories and the ingest page
- *(impl)* Settle IMPL-0035's questions, add the config schema follow-up
- *(impl)* IMPL-0035 Phase 1, conclude INV-0041

### Testing

- *(e2e)* A repository first seen empty is ingested by a later push

### Miscellaneous Tasks

- *(chart)* Set charts/docz to 1.6.2 for v2.8.2

## [2.8.1] - 2026-12-16

### Bug Fixes

- *(deps)* Bump Go to 1.26.12, x/net to 0.64.0, and klauspost/compress to 1.20.2

### Miscellaneous Tasks

- *(chart)* Set charts/docz to 1.6.1 for v2.8.1

## [2.8.0] - 2026-12-15

### Miscellaneous Tasks

- *(chart)* Set charts/docz to 1.6.0 for v2.8.0

## [2.8.0-beta.1] - 2026-12-05

### Features

- *(document)* Add NormalizeLineEndings
- *(document)* LoadFrontmatter returns LF content for a CRLF file
- *(types)* The six type packages read CRLF as LF
- *(validate)* Document reads CRLF as LF; file.crlf is a bare carriage return
- *(docwrite)* SetStatusBytes and SetTaskStateBytes read CRLF and return LF
- *(docwrite)* Render writes LF from a CRLF template override
- *(doctemplate)* On-disk index headers and schemas come back LF
- *(repo)* InsertRegions and ValidateDocument read CRLF as LF
- *(export)* Html.Render and confluence.Render read CRLF as LF
- *(repo)* RelPath is forward-slashed on every host
- *(plugins)* Docz-html allows its two commands under PowerShell

### Bug Fixes

- *(toc)* UpdateToC no longer writes mixed line endings into a CRLF document
- *(index)* Splice no longer writes mixed line endings into a CRLF README
- *(ui)* Dompurify 3.5.1 for CVE-2026-144292
- *(export)* Mermaid 12.4.1, which bundles DOMPurify 3.4.17
- *(deps)* Chi 5.4.0 for GHSA-j6qf-3m9c-vwj3

### Refactor

- *(cmd)* Drop the ToSlash calls RelPath made redundant

### Documentation

- Windows support for the docz CLI and library (INV-0039, DESIGN-0030, IMPL-0034)
- *(ci)* Describe the Windows test job in .github/CLAUDE.md
- *(repo)* ContentSHA256 is the hash of the LF document
- *(status)* Say what status set does with CRLF and what exit 2 still covers
- *(api)* Content and content_sha256 describe the LF document
- *(design)* Amend DESIGN-0005 Decision 7 with a pointer to DESIGN-0030
- *(docparse)* The reader takes any bytes; docz hands it LF
- Record the line-ending rule in the pkg CLAUDE.md files
- *(impl)* Record Phase 2's results and set IMPL-0034 In Progress
- *(repo)* Reported paths are repo-relative and forward-slashed
- *(api)* Every reported path is described as forward-slashed
- Record the forward-slashed path rule in the area guides
- *(impl)* Record Phase 3's results
- *(impl)* Record Phase 4's results and the tests that skip on Windows
- *(impl)* The snapshot release holds both windows zips
- *(readme)* A Windows install section
- *(plugins)* The docz plugin's wording covers Windows
- *(plugins)* Docz-review is Linux and macOS, and WSL on Windows
- Record the Windows targets in the plugin and CI guides
- *(impl)* Mark the release-dependent tasks deferred
- *(impl)* Record Phase 5's and Phase 6's results
- *(impl)* Check off the testing plan
- *(impl)* Fill in the Phase 1 table from the Windows job's first run

### Styling

- *(export)* One field per line in the lone-CR case

### Testing

- Skip the symlink and unreadable-file cases where Windows cannot set them up
- *(repo)* Update over a CRLF document and a CRLF README
- *(cmd)* Assert the lone CR where the CLI tests asserted CRLF
- *(repo)* Expect forward-slashed reported paths on every host
- *(cmd)* No governed path in the CLI's JSON holds a backslash
- *(windows)* Add the round trip through a CRLF checkout
- Fix the seven tests the Windows job's first run failed

### Miscellaneous Tasks

- Add a root .gitattributes so every checkout is LF
- Add a Test Go (Windows) job that reports without failing the workflow
- *(windows)* Run the round trip after the unit tests
- *(release)* Build docz for windows
- *(release)* Archive the windows build as a zip
- *(release)* A Windows block in the release header
- *(chart)* Bump charts/docz to 1.6.0-beta.1 for v2.8.0-beta.1
- *(release)* Verify the Windows install after a release
- *(windows)* Enforce the Windows job
- *(ui)* Just ui e2e builds the review page and checks for docz first
- *(ci)* Trim dependabot.yml to what it can do; drop the forge locks
- *(ci)* Weekly Trivy lockfile scan; exclude CodeQL's go/log-injection

## [2.7.0] - 2026-12-02

### Bug Fixes

- *(deps)* Bump react-router to 8.5.1 for CVE-2026-139995 and CVE-2026-139996

### Documentation

- *(impl)* Record the homelab check of both betas in IMPL-0033

### Miscellaneous Tasks

- *(chart)* Set charts/docz to 1.5.0 for v2.7.0

## [2.7.0-beta.2] - 2026-11-24

### Bug Fixes

- *(ui)* Send a relative link to a type's README to the type's page
- *(deps)* Bump OpenTelemetry to 1.47.0 for GO-2026-6974 and GO-2026-6975

### Documentation

- *(impl)* Record the beta's result and the package access in IMPL-0033
- *(impl)* Record the keyboard check in IMPL-0033
- *(inv)* Add INV-0038 on a relative --repo-root doubling the root
- *(design)* DESIGN-0029 roots are absolute, per INV-0038

### Miscellaneous Tasks

- *(chart)* Bump charts/docz to 1.5.0-beta.2 for v2.7.0-beta.2

## [2.7.0-beta.1] - 2026-11-23

### Features

- *(ui)* Pin @donaldgifford/design-system 0.6.0 with its registry
- *(ui)* Fail `just ui install` early when NPM_TOKEN is unset
- *(ui)* Add oklch.ts, the token resolver and oklch-to-hex conversion
- *(ui)* Compile the stylesheet on the design system's core.css
- *(ui)* Set the dark class on <html> beside data-mode
- *(ui)* Read the shell's values from the design system's tokens
- *(ui)* Generate pkg/theme's charcoal tokens from the design system
- *(theme)* Generate charcoal from the design system 0.6.0
- *(ui)* Map a status to the design system's badge variant
- *(ui)* Draw status and type marks with the design system's Badge and Dot
- *(ui)* Draw the states, cards, page headers, and sign-in with the design system
- *(ui)* Draw the account menu with the design system's DropdownMenu
- *(ui)* Build the palette on the design system's CommandDialog
- *(ui)* Draw the directory's filters and hit rows with the design system
- *(ui)* Switch a document's format with the design system's SegmentedControl
- *(ui)* Draw the reader's outline, lifecycle, and details with the design system
- *(ui)* List a type's documents in the design system's DataTable
- *(ui)* Put every route in the design system's frame
- *(ui)* Highlight site-rendered code in a light and a dark theme
- *(ui)* Move the review page's controls onto the design system

### Bug Fixes

- *(deps)* Go 1.26.11 and brotli 1.2.7 for govulncheck
- *(deps)* Golang.org/x/net 0.62.0 for CVE-2026-78661
- *(ui)* Hand mermaid hex for the shell's oklch tokens
- *(ui)* Pre-bundle the shim Base UI's store imports in dev

### Refactor

- *(ui)* Remove shell.css and scope docz's names to documents

### Documentation

- *(investigation)* INV-0036, docz-site on the shared design system or docz as a backend of repo-guardian's UI
- *(investigation)* INV-0033, docz-review inside a Rex floating pane
- *(investigation)* INV-0034, a terminal viewer for docz documents
- *(design)* DESIGN-0027, docz view and docz-review-rex
- *(investigation)* INV-0035, Go or Bun, not Rust, for docz view and docz-review-rex
- *(design)* Revise DESIGN-0027 against INV-0035 and Rex Custom UI
- *(design)* Rexweb as a third docz-review opener in DESIGN-0027
- Split CLAUDE.md into per-directory files
- Drop the Go patch version from the server's pin note
- *(inv)* Sketch docz-site on the design system for INV-0036
- *(inv)* Record the design-system spike in INV-0036
- *(inv)* Conclude INV-0036 with the Go side and the upstream issue
- *(inv)* Record design-system#32's answer and 0.5.0 in INV-0036
- *(inv)* Add the 0.5.0 release note's three cautions to INV-0036
- *(inv)* Add design-system 0.6.0 to INV-0036
- *(design)* Add DESIGN-0028 and IMPL-0033 for the design-system adoption
- *(ui)* Say how to install with the registry token
- *(ui)* Rewrite CLAUDE.md for the new head of the stylesheet
- Record that charcoal.css is generated and how a bump goes
- *(impl)* Put IMPL-0033's deferred markers behind the task text
- *(impl)* Record IMPL-0033 Phase 5
- *(impl)* Record IMPL-0033 Phase 6
- *(impl)* Record IMPL-0033 Phase 7
- *(impl)* Record IMPL-0033 Phase 8
- *(impl)* Record IMPL-0033 Phase 9
- *(impl)* Record two decisions in IMPL-0033
- *(inv)* Add INV-0037 on nested .docz.yaml files in one repository
- *(design)* Add DESIGN-0029 for projects and the repo and site jobs
- *(impl)* Record the pull request, the beta, and the app-switcher issue in IMPL-0033

### Testing

- *(ui)* Fail on bg-accent, text-accent, or border-accent under src
- *(theme)* Hold charcoal.css to the design system ui/bun.lock pins
- *(ui)* Hold tokens.css's parts/ lines to the parts src imports
- *(ui)* Find the review page's tabs in the widget spec

### Miscellaneous Tasks

- Pass the registry token to every ui install
- *(ui)* Take the registry token as a build secret
- Pass the registry token to every step that bakes a ui target
- *(ui)* Pass the registry token in the just and compose image builds
- Add just gen-charcoal and its drift check
- *(ui)* Raise the eager JavaScript budget to 165 KB
- *(ui)* Drop the direct cmdk dependency
- *(ui)* Set the bundle budget to the measured total plus 6 KB
- *(chart)* Bump charts/docz to 1.5.0-beta.1 for v2.7.0-beta.1

## [2.6.2] - 2026-11-05

### Features

- *(plugin)* Bring the docz plugin home from claude-skills
- *(plugin)* List docz in this repository's marketplace
- *(plugin)* Docz 2.1.0, the docz plugin caught up with docz v2

### Bug Fixes

- *(review)* Make the round diff readable in light mode

### Documentation

- DESIGN-0026 Implemented and IMPL-0032 Completed, merged as #218
- Every docz plugin is written here and copied to claude-skills
- *(plugin)* The docz plugin's README names both marketplaces
- *(plugin)* The core docz skill under 150 lines, as claude-skills' harness requires
- *(inv)* INV-0032, docz-review's page after Plannotator
- *(inv)* INV-0032 review fixes, INV-0030 question 2 folded in
- *(inv)* INV-0032 adversarial review and responses
- *(inv)* INV-0032 step 4, two passes in each tool

### Miscellaneous Tasks

- Merge main into docs/impl-0032-completed

## [2.6.1] - 2026-11-02

### Miscellaneous Tasks

- *(chart)* Bump docz to 1.4.0 for v2.6.1

## [2.6.0] - 2026-11-02

### Features

- *(export/html)* Render a fragment for a host page to embed, and docz export html --fragment
- *(theme)* Docz.mount runs the runtime inside one element, for a host page that embeds a fragment
- *(api)* Serve each document as a docz-html fragment for the reader (spec 1.8.0)
- *(site)* Generate page.css, pkg/theme scoped to .docz-page, beside the theme list
- *(site)* The shell in repo-guardian's look, light and dark, with no theme selector
- *(site)* Restyle the shell's chrome to repo-guardian's density
- *(site)* The reader shows a document as its docz-html fragment
- *(site)* Pages in a .docz-page, and each type's colour as the accent
- *(review)* The review page wears the shell, its document in the repository's theme

### Documentation

- *(impl)* IMPL-0030 is Completed, merged as #217
- *(design)* DESIGN-0026 and IMPL-0032, the shell in repo-guardian's look and the reader's documents as docz-html pages
- The shell, the document pane, and the review page's column (IMPL-0032)

### Testing

- *(site)* MSW serves each demo document's fragment, rendered by docz-api's own renderer
- *(site)* E2e over the reader's document pane in both shell modes

## [2.5.0] - 2026-11-01

### Features

- *(config)* The html.theme key, checked against pkg/theme (IMPL-0030)
- *(export/html)* An empty Theme is the repository's html.theme
- *(export)* --theme defaults to html.theme, and the JSON report names the theme
- *(inspect)* Report the repository's html.theme as theme
- *(review)* The session carries the repository's theme
- *(review)* Render in the session's theme, with no theme selector
- *(docz-html)* The theme comes from .docz.yaml; plugin 0.3.0 and an eval for it
- *(site)* DOCZ_THEME sets the site's default theme, validated at both ends
- *(site)* Paper first paint, and the resolved theme and mode before the first render
- *(site)* A theme selector and the light/dark toggle in the topbar
- *(chart)* Site.config.theme renders DOCZ_THEME only when set
- *(theme)* Charcoal, a neutral dark theme from repo-guardian's DESIGN-0036
- *(site)* Tokens.css imports charcoal, which the selector offers unchanged
- *(site)* Validate widget blocks in TypeScript, held to Go by a shared corpus
- *(site)* Mark docz-* widget fences after sanitize and before Shiki
- *(site)* Draw docz-flow, docz-stepper, and docz-scorecard in React

### Bug Fixes

- *(ui)* Gen-themes reads the dark block with includes
- *(site)* The topbar, logo, and palette scrim read the theme's tokens
- *(theme)* The runtime's cssEscape fallback escapes backslashes too

### Refactor

- *(ui)* The mode half moves to src/lib/appearance, and the site gets a theme half

### Documentation

- *(investigation)* INV-0031, the docz-review trial on its own repository
- *(impl)* IMPL-0030, one theme system across docz-html, docz-review, and docz-site
- *(impl)* IMPL-0030's open questions resolved
- *(impl)* IMPL-0031, the review page laid out like docz-html's exported page
- *(design)* Amend DESIGN-0025 with the one theme system (IMPL-0030)
- *(design)* Amend DESIGN-0024, the review page in the repository's theme
- CLAUDE.md on the html.theme key
- CLAUDE.md files on the repository's theme in export and review
- *(impl)* The specimen checked under paper light, paper dark, and classic
- *(ui)* Themes, the generated theme list, and the chart's site.config.theme
- Charcoal in the docz-html plugin's references and the .docz.yaml comment
- CLAUDE.md describes the charcoal theme
- *(site)* The markdown specimen draws each widget, and axe sweeps them
- Say where each widget is drawn
- *(impl)* Cancel IMPL-0029, its scope taken by IMPL-0030
- *(design)* DESIGN-0025's rollout is complete, IMPL-0030 its step 5
- CLAUDE.md and the plugin README match what IMPL-0030 shipped
- *(impl)* IMPL-0030's testing plan is met

### Styling

- *(site)* Format the widget view test

### Testing

- *(docz-html)* A claude plugin eval suite for the skill
- *(parity)* HTMLNormalizer drops the html: block v1.2.2 never wrote
- *(config)* Html.theme default, folding, the unknown-name warning, ParseBytes parity
- *(consumer)* The html.theme key through the public path
- *(review)* E2e per theme from the fixture repository's html.theme
- *(export)* Html.theme classic exports classic pages with no --theme
- *(ui)* Hold every theme's code surface to the lifted Shiki colours
- *(ui)* Axe and rendering specs run under every theme and mode
- *(ui)* Contrast.test.ts takes its themes from the generated list
- *(export/html)* A whole-page golden per theme
- *(ui)* The review spec runs under every appearance in the theme list
- *(site)* Drop the marker test's unused hast import
- *(site)* The XSS suite covers the widget path
- *(site)* The widget XSS helper guards instead of asserting
- *(site)* E2e draws each widget in the reader and on the review page

### Miscellaneous Tasks

- *(claude)* Enable docz-review from the docz marketplace in project settings
- This repository's .docz.yaml names its html theme
- *(ui)* Generate the theme list from pkg/theme/tokens

## [2.4.0] - 2026-11-01

### Features

- *(theme)* Pkg/theme package documentation
- *(theme)* Paper token file, light and dark
- *(theme)* Classic token file from docz-site's tokens
- *(theme)* Components stylesheet and page font tokens
- *(theme)* Page runtime for mode, tabs, copy, and the task filter
- *(theme)* Names, CSS, and Runtime over the embedded files
- *(ui)* Import pkg/theme's token files; both pages on classic
- *(plugin)* Docz-html plugin skeleton (IMPL-0028 2.1)
- *(plugin)* List docz-html in the docz marketplace (IMPL-0028 2.2)
- *(plugin)* The stage-1 docz-html skill (IMPL-0028 2.6)
- *(theme)* Docz-flow, docz-stepper, and docz-scorecard drawers (IMPL-0028 2.8)
- *(theme)* Widget styles (IMPL-0028 2.9)
- *(plugin)* What the first design loop taught the docz-html references (IMPL-0028 2.10)
- *(plugin)* The last page's findings in the docz-html references (IMPL-0028 2.10)
- *(export/html)* The Render API and its input checks (IMPL-0028 3.1)
- *(export/html)* Tabs from regions, inferred or marked (IMPL-0028 3.2)
- *(export/html)* Goldmark rendering with docz's anchors and a closed raw-HTML list (IMPL-0028 3.3)
- *(export/html)* A heading list per panel in place of the ToC (IMPL-0028 3.4)
- *(export/html)* The page skeleton, theme inlined (IMPL-0028 3.5)
- *(export/html)* Mermaid in three modes (IMPL-0028 3.7)
- *(export/html)* Page.Hash over the body (IMPL-0028 3.8)
- *(export/html)* The region-kind layout table (IMPL-0028 4.1)
- *(export/html)* Typed layouts by region kind (IMPL-0028 4.3)
- *(export/html)* Open questions as expandables (IMPL-0028 4.4)
- *(export/html)* Docz-flow, docz-stepper, and docz-scorecard widgets (IMPL-0028 4.6)
- *(export/confluence)* Fold a docz widget's YAML into an expand (IMPL-0028 4.8)
- *(export/html)* Export writes a repository's pages (IMPL-0028 5.1-5.3)
- *(export/html)* Link exported pages and inline small images (IMPL-0028 5.4-5.5)
- *(export/html)* An index page for a multi-page run (IMPL-0028 5.6)
- *(export/html)* Vendor mermaid 12.0.0 for MermaidEmbed (IMPL-0028 5.7)
- *(cmd)* Docz export html (IMPL-0028 5.8)
- *(api/cli)* The export-html JSON contract (IMPL-0028 5.9)
- *(docz-html)* Stage 2, the skill drives docz export html (IMPL-0028 5.12)
- *(review)* The review page on the paper theme (IMPL-0028 6.1)
- *(review)* A light/dark toggle sharing docz:mode and a theme selector (IMPL-0028 6.2)
- *(review)* Redraw mermaid diagrams from the new tokens on a mode change (IMPL-0028 6.3)
- *(theme)* Every theme and mode held to 4.5:1, paper's failing colours moved (IMPL-0028 6.4)

### Bug Fixes

- *(plugin)* Eyebrow names the repository first, as IMPL-0028 question 9 settled
- *(export/html)* Import yaml from go.yaml.in like the rest of pkg/

### Documentation

- *(investigation)* INV-0030, docz-review follow-ups after v2.3.0
- DESIGN-0025 and IMPL-0028, docz-html
- *(impl)* IMPL-0028 1.13, ui CI green on classic
- CLAUDE.md for pkg/theme (IMPL-0028 Phase 1)
- *(plugin)* Docz-html components reference (IMPL-0028 2.4)
- *(plugin)* Docz-html layout reference (IMPL-0028 2.5)
- *(plugin)* The docz-flow, docz-stepper, and docz-scorecard schemas (IMPL-0028 2.7)
- *(design)* DESIGN-0025 amendments from the Phase 2 loop (IMPL-0028 2.11)
- CLAUDE.md for the docz-html plugin (IMPL-0028 Phase 2)
- Pkg/export/html in CLAUDE.md and its package doc (IMPL-0028 Phase 3)
- Layouts by region kind and widgets in CLAUDE.md and the package doc (IMPL-0028 Phase 4)
- Docz export html in the README, CLAUDE.md, and the package doc (IMPL-0028 5.13)
- *(impl)* The docz-review README shows no look, so no plugin bump (IMPL-0028 6.7)
- The review page's appearance and the per-theme contrast gate (IMPL-0028 Phase 6)
- *(impl)* IMPL-0029 draft, docz-site on paper with the widgets as React components
- DESIGN-0025 Implemented and IMPL-0028 Completed (IMPL-0028 7.1)
- *(impl)* Check off the changelog regen (IMPL-0028 7.3)
- *(impl)* IMPL-0028's testing plan checked off

### Testing

- *(theme)* Completeness, literal colours, classic parity, accessors
- *(consumer)* Pkg/theme from an external module
- *(export/html)* An empty region reads as not written yet (IMPL-0028 3.6)
- *(export/html)* Golden pages over every corpus document (IMPL-0028 3.9)
- *(export/html)* Escaping, the raw-HTML list, CSP, no network, rejections (IMPL-0028 3.10)
- *(export/html)* FuzzRender, the page parsed with x/net/html (IMPL-0028 3.11)
- *(consumer)* Render a page through pkg/export/html (IMPL-0028 3.12)
- *(export/html)* Every golden page parses as HTML (IMPL-0028 Phase 3)
- *(export/html)* Pin the layout table to the catalogue and templates (IMPL-0028 4.2)
- *(export/html)* A typed parse error falls back to text (IMPL-0028 4.5)
- *(export/html)* Goldens for typed layouts and widgets (IMPL-0028 4.7)
- *(cmd)* Docz export html exit codes, --stdout, --dry-run, and reruns (IMPL-0028 5.10)
- *(ui)* Docz export html pages in chromium from file:// (IMPL-0028 5.11)
- *(ui)* Skip the export-html fixtures docz-review never parses
- *(review)* The review e2e and full-rule axe under paper light, paper dark, and classic (IMPL-0028 6.5)

### Miscellaneous Tasks

- *(ui)* Allow the dev server to read pkg/theme
- *(ui)* Send pkg/theme to the image build as the theme context
- Run the ui jobs when pkg/theme changes
- *(plugin)* Sync pkg/theme into the docz-html skill, checked in CI (IMPL-0028 2.3)
- Drop the docz-html source skill from the working tree (IMPL-0028 2.12)
- *(review)* Rebuilt binary walked through in paper light, paper dark, and classic (IMPL-0028 6.6)
- *(trufflehog)* Exclude the export goldens rendered from the placeholder DSN corpus

## [2.3.0] - 2026-10-31

### Features

- *(review)* Make arming on docz create opt-in

### Documentation

- *(review)* Document auto-arming and the plugin-free review

### Miscellaneous Tasks

- *(chart)* Bump docz to 1.3.0 for v2.3.0

## [2.2.2] - 2026-10-31

### Bug Fixes

- *(review)* Never approve from Submit or drop an unadded comment

### Documentation

- *(review)* Record the full hook drill
- *(impl)* Tick deleting the drill plugin
- *(review)* Say when Submit and Approve are available
- *(impl)* Record the docz-review trial on this repository
- *(review)* Install at user scope, and what a copied plugin needs

### Testing

- *(review)* Arm over the hook drill's real PostToolUse captures

### Miscellaneous Tasks

- *(chart)* 1.2.1 with appVersion 2.2.2 for the release

## [2.2.1] - 2026-10-30

### Bug Fixes

- *(deps)* Bump go-jose to v4.1.6 for CVE-2026-116587

### Documentation

- *(plugin)* Name docz by its mise backend in the install snippet

## [2.2.0] - 2026-10-27

### Features

- *(api/cli)* JSON Schemas for the CLI's governed outputs
- *(repo)* ValidateDocument validates one document and reads no sibling
- *(repo)* InsertRegionsIn marks the named documents only
- *(cmd)* Docz inspect reports one document's structure
- *(cmd)* Docz validate takes one document by id or path
- *(cmd)* Docz create --format json prints one envelope
- *(ui)* Generate the CLI contract types and open schemas
- *(ui)* Validate docz CLI output at run time against the open schemas
- *(ui)* A line-preserving preprocess mode for the review render
- *(ui)* A review render mode stamping data-line after sanitize
- *(ui)* Wrap review blocks in their docz regions
- *(ui)* Rendered-text anchors and their resolver
- *(ui)* The review draft and its actionable set
- *(ui)* The round's feedback message, golden-tested
- *(ui)* The review page's client and an in-process fake server
- *(ui)* Open-question cards for the review page
- *(ui)* Annotations with a selection popover and painted highlights
- *(ui)* Findings with dismiss and fix, and the status select
- *(ui)* The diff since the previous round
- *(ui)* The review page entry, app, and per-document view
- *(ui)* Docz-review's session state and its state machine
- *(ui)* Docz-review's session lease
- *(ui)* Docz-review's docz runner
- *(ui)* Docz-review arm, the PostToolUse hook's half
- *(ui)* Docz-review's rounds and submission rules
- *(ui)* Docz-review's local server
- *(ui)* The docz-review command
- *(plugin)* Docz-review's manifest and hooks
- *(plugin)* Docz-review's hook wrappers
- *(plugin)* The /docz-review:review skill
- *(plugin)* Make the repository the docz marketplace

### Bug Fixes

- *(ui)* Three findings from docz-review's security pass
- *(plugin)* Put the hooks' if filter on the handler, not the matcher group
- *(ui)* Keep a heading's copy button out of a review quote
- *(plugin)* Show the missing-binary note to the person, not the debug log
- *(ui)* Override fast-uri to 3.1.9 for seven HIGH CVEs
- *(ui)* Build the site image with the CLI types and DOM for scripts
- *(ui)* Strip a raw HTML block's markup until none is left
- *(ui)* Drop a stray < once a raw HTML block's markup is stripped
- *(ui)* Read a raw HTML block's text by parsing it, not by regex
- *(ui)* Accept a docz built where no tag is in reach

### Documentation

- *(design)* DESIGN-0024, docz-review and the CLI's JSON contract
- *(design)* DESIGN-0024 adversarial review, responses, and the revised body
- *(design)* DESIGN-0024 resolved at (a) throughout, Approved
- *(impl)* IMPL-0027 docz-review, six phases from DESIGN-0024
- IMPL-0027 questions 1, 3 to 5, 7 to 9 resolved; the plugin lives in this repository
- *(impl)* IMPL-0027 question 6 resolved (a); private-marketplace test in Phase 5
- *(impl)* IMPL-0027 question 2 resolved (a); every question answered
- Docz inspect, single-document validate, create --format json, api/cli
- *(impl)* IMPL-0027 Phase 2 gates pass
- *(ui)* A docz-review section in ui/CLAUDE.md
- *(ui)* Running and installing docz-review
- *(impl)* Close Phase 4 of IMPL-0027 and note docz-review's server
- *(plugin)* Docz-review's README
- *(impl)* Close Phase 5 of IMPL-0027
- Docz-review in CLAUDE.md
- The CLI's JSON contract and the plugin in the READMEs
- DESIGN-0024 Implemented, IMPL-0027 In Progress
- *(impl)* Close Phase 6 of IMPL-0027 up to the release
- *(impl)* IMPL-0027's testing plan after the security pass
- *(plugin)* Record the hook observations from the docz-review trial
- *(plugin)* Run docz-review from a checkout, and what a review looks like
- *(impl)* IMPL-0027's claude-skills sentence is up for review

### Testing

- *(repo)* ValidateDocument and InsertRegionsIn stay on the named file
- *(cmd)* Docz inspect resolution, refusals, every type, and the null fields
- *(cmd)* Single-document validate and before-and-after JSON goldens
- *(cmd)* Docz create --format json is one object, notes on stderr
- *(cmd)* The CLI JSON contract test over the closed schemas
- *(consumer)* ValidateDocument and InsertRegionsIn from outside the module
- *(ui)* CLI output validation over the Go contract fixtures
- *(ui)* Anchor cases ported from carryMarkers plus rendered text
- *(ui)* A review fixture repository, dev-review, and test-review
- *(ui)* The review page end to end under chromium
- *(ui)* Docz-review's server cases from the design's testing strategy
- *(ui)* The review record's contract test
- *(plugin)* The hooks through their wrappers
- *(ui)* Send the oversized review body's head over a raw socket

### Miscellaneous Tasks

- The ui path filter covers api/cli and ui.just
- *(ui)* Docz-review's four compiled binaries
- Docz-review's tests, binaries, and real-server e2e
- Release docz-review's binaries with docz
- The docz-review plugin's job
- *(chart)* 1.2.0 with appVersion 2.2.0 for the release
- *(ui)* Format check runs the lockfile's prettier

## [2.1.3] - 2026-10-23

### Miscellaneous Tasks

- *(chart)* 1.1.3 with appVersion 2.1.3 for the release

## [2.1.2] - 2026-10-23

### Bug Fixes

- *(init)* Write empty api and sync keys as [] and ""
- *(ui)* Dompurify 3.4.17 for GHSA-cg2g-xh64-v4q7 and GHSA-mrv2-3pqr-j5jr

### Miscellaneous Tasks

- *(chart)* 1.1.2 with appVersion 2.1.2 for the release

## [2.1.1] - 2026-10-21

### Documentation

- Cover v2.1.0 deploy and setup in the READMEs and RUNBOOK-0001

### Miscellaneous Tasks

- *(go)* 1.26.10
- *(chart)* 1.1.1 with appVersion 2.1.1 for the release

## [2.1.0] - 2026-10-18

### Documentation

- *(runbook)* RUNBOOK-0004 verified on the homelab and Active
- *(impl)* IMPL-0026 Completed, the homelab run done

### Miscellaneous Tasks

- *(chart)* 1.1.0 with appVersion 2.1.0 for the release

## [2.1.0-beta.3] - 2026-10-17

### Bug Fixes

- *(oauth)* Accept any port on a registered loopback redirect_uri

### Documentation

- *(design)* The loopback redirect port rule in DESIGN-0023 and RUNBOOK-0004

### Miscellaneous Tasks

- *(chart)* 1.1.0-beta.3 with appVersion 2.1.0-beta.3

## [2.1.0-beta.2] - 2026-10-17

### Testing

- *(chart)* The default image tag follows the beta appVersion

### Miscellaneous Tasks

- *(chart)* 1.1.0-beta.2 with appVersion 2.1.0-beta.2 for the beta

## [2.1.0-beta.1] - 2026-10-17

### Features

- *(export)* Leave impl out of the Confluence export unless a repository lists it
- *(export)* Remember a lost inline comment's anchor and restore it when its text returns
- *(config)* The access: block, who may read a repository through docz-api
- *(store)* The add_oauth migration and queries
- *(ingest)* Map access.scopes onto the repository row
- *(config)* MCP, OAuth, and Authz settings for docz-api
- *(oauth)* Verify JWTs from docz-api's key and trusted issuers
- *(session)* Via, Scopes, ClientID, and Issuer on Session
- *(telemetry)* Docz_api_token_verifications_total
- *(authorize)* ScopesFor and the ScopeAuthorizer
- *(session)* Authn, the one gate for a bearer, a cookie, or anonymous
- *(api)* Spec 1.7.0 with the bearerToken scheme and the session's via and scopes
- *(export)* Refuse a repository whose scopes grant the export nothing
- *(ui)* Session fixtures carry via and scopes
- *(store)* GetUser and the refresh-token and consent wrappers
- *(oauth)* The protected-resource, authorization-server, and JWKS documents
- *(oauth)* The Client ID Metadata Document fetcher
- *(oauth)* The authorization, consent, token, and revocation endpoints
- *(server)* Mount the authorization server with MCP on and a login
- *(ui)* The OAuth consent page at /oauth/consent
- *(httpapi)* Export StoreReader, ResolveType, the DTOs, and their builders
- *(telemetry)* The MCP call and rate-limit instruments
- *(mcp)* The read-only MCP server
- *(server)* Mount POST /mcp behind the gate and the limiter when MCP_ENABLED
- *(chart)* Api.mcp and api.authz, the oauth-signing-key, and DoczAPITokenFailures

### Bug Fixes

- *(oauth)* Redirect to the registered redirect_uri by index

### Documentation

- *(investigation)* Conclude INV-0022, 0023, 0025, 0026, 0028, 0029
- Status housekeeping so the listing tells the truth
- Align the legacy body Status lines with the frontmatter
- *(design)* Keep the example snippet in DESIGN-0003 as written
- *(design)* DESIGN-0022, incident and RCA as built-in document types
- *(investigation)* Conclude INV-0021, a restored ac:ref re-anchors an inline comment
- *(design)* DESIGN-0023, a read-only MCP server in docz-api with OAuth 2.1 tokens
- *(design)* Resolve DESIGN-0023's fourteen questions and conclude INV-0024
- *(impl)* IMPL-0026, the read-only MCP server in six phases
- *(impl)* Resolve IMPL-0026 questions 1, 2, and 8
- *(impl)* Resolve IMPL-0026 questions 3 to 7 and amend DESIGN-0023
- *(impl)* IMPL-0026 Phase 1 complete, the access block from a consumer
- *(impl)* IMPL-0026 Phase 2 complete
- *(impl)* IMPL-0026 Phase 3 complete
- *(api)* The OAuth endpoints and metadata documents in spec 1.7.0
- *(impl)* IMPL-0026 Phase 4 complete
- *(impl)* IMPL-0026 Phase 5 complete
- *(runbook)* RUNBOOK-0004, enable MCP on docz-api
- *(deploy)* Enabling MCP in the deploy guide and the chart section
- *(impl)* IMPL-0026 Phase 6 complete

### Testing

- *(config)* Clear every env key Load reads before each case
- *(parity)* Drop the access: block on both sides
- *(httpapi)* The authorization server's wire contract
- *(e2e)* The MCP integration suite over Postgres and Redis

### Miscellaneous Tasks

- *(store)* Regenerate confluence.sql.go for access_scopes
- *(deps)* The MCP Go SDK v1.8.0 and chi's httprate as direct requirements
- *(ci)* Ignore segmentio/asm in the licence check

## [2.0.0] - 2026-10-13

### Bug Fixes

- *(deps)* Go 1.26.9 and go.yaml.in/yaml/v3 v3.0.5

### Documentation

- *(pkg)* The v2 packages are stable from v2.0.0
- Drop the deprecated-chart notes
- Prepare the v2.0.0 release
- *(inv)* Conclude INV-0015, the v2.0.0 acceptance swap
- *(readme)* What's new in v2

### Miscellaneous Tasks

- Actions/setup-go and actions/labeler v7
- *(images)* Tag latest for a release tag only
- *(charts)* Delete the deprecated docz-api and docz-site charts
- *(release)* Publish charts/docz on a release; api and ui are images only
- *(chart)* Bump charts/docz to 1.0.0 with appVersion 2.0.0

## [2.0.0-beta.9] - 2026-10-12

### Features

- *(doctemplate)* Add ResolveOrGeneric, Resolve with the generic fallback
- *(repo)* Create, show, and validate fall back to the generic template
- *(repo)* Validate a generic-fallback type against the default schema
- *(create)* Note the generic template on stderr

### Bug Fixes

- *(docparse)* Skip HTML comment blocks in Headings, Title, and TaskItems
- *(docparse)* Slug headings the way GitHub does
- *(docparse)* Keep a tag inside a code span in the heading slug
- *(index)* Pad the README index delimiter row
- *(doctemplate)* Disable MD024 in the IMPL and runbook templates
- *(toc,index)* Switch MD013 off around the generated ToC and index
- *(doctemplate)* Wrap template lines over 80 characters
- *(doctemplate)* End the wiki landing page with one newline
- *(repo)* Docz init writes the README index a render writes
- *(ui)* Drop the blob SHA the reader labelled Commit
- *(deps)* Bump golang.org/x/net to v0.60.0

### Documentation

- *(impl)* IMPL-0024 Completed, released in v2.0.0-beta.8
- *(investigation)* INV-0021 to INV-0024 opened
- *(investigation)* INV-0024 on MCP 2026-07-28
- *(investigation)* INV-0025 a Slack bot for docz documents
- *(investigation)* INV-0026 OpenBao for credentials and JIT tokens
- *(investigation)* INV-0025 maps Slack users by their SSO email
- *(investigation)* Diagrams for INV-0021 to INV-0026
- *(investigation)* INV-0027 docz-review, an interactive review add-on
- *(investigation)* Conclude INV-0027
- *(investigation)* Related work for INV-0027
- *(investigation)* INV-0028 a document graph from the references docz already parses
- *(investigation)* INV-0029 executable acceptance in docz documents
- Add a v1 to v2 migration guide
- *(runbook)* Record RUNBOOK-0001 Procedure 3 on a real cluster
- *(impl)* Add IMPL-0025 pre-cut markdown and lint fixes
- *(impl)* Resolve IMPL-0025 open questions
- *(impl)* Land IMPL-0025 in a single pull request
- Regenerate ToCs with GitHub anchors
- *(claude)* Document GitHub slugs, comment blocks, and the lint normaliser
- *(impl)* Complete IMPL-0025 Phase 1
- *(impl)* Record the default and index header lint check
- *(impl)* Record the Phase 2 parity entries
- Regenerate READMEs and ToCs with lint-clean output
- *(claude)* Document the lint-clean index, ToC, and template rules
- *(impl)* Complete IMPL-0025 Phase 2
- *(claude)* Document the lint-generated gate
- *(validate)* Say where index drift goes in the JSON report
- *(claude)* Document init's README and the empty-index normaliser
- *(migrating)* Create plan uses the generic template
- The generic-template fallback for a custom type
- *(api)* Say git_sha on Document is a blob SHA, spec 1.6.1
- Spec 1.6.1 in CLAUDE.md and api/README.md
- *(migrating)* The markdownlint fixes and the one-time rewrite
- *(impl)* IMPL-0025 release notes drafted in the PR
- *(impl)* IMPL-0025 Completed

### Testing

- *(docparse)* Add anchors.md slug ground truth
- *(toc)* Check the ToC for anchors.md against its hand-written links
- *(docparse)* Pin comment blocks, the slug source, and duplicate collisions
- *(confluence)* Regenerate plan goldens for GitHub anchors
- *(parity)* Add the lint normaliser for IMPL-0025's output changes
- *(repo)* Pin that init leaves nothing for validate or update
- *(parity)* Collapse an empty index table for the init goldens
- Create, show, validate, and override a template-less custom type

### Miscellaneous Tasks

- *(chart)* Bump charts/docz to 0.3.1
- *(mise)* Bump markdownlint-cli2 to 0.23.3
- *(just)* Add lint-generated, a markdownlint gate over docz output
- Run lint-generated in Test Go and the just ci gate
- *(just)* Lint the ToC docz writes for anchors.md
- *(just)* Lint-generated validates a fresh init under --strict
- *(just)* Lint-generated creates the template-less custom type

## [2.0.0-beta.8] - 2026-10-08

### Features

- *(config)* Sync.confluence layout and folder
- *(doctemplate)* Generated sync block carries layout and folder
- *(confluence)* Plan the export from an fs.FS
- *(confluence)* The folder layout, recorded ids, ownership, and Overwrite
- *(export)* The CLI names its repository and warns about edited pages
- *(confluence)* Carry inline comments across an update ([#158](https://github.com/donaldgifford/docz/issues/158))
- *(export)* Warn for each inline comment an update could not re-anchor
- *(store)* Record Confluence exports and join each document's page
- *(config)* CONFLUENCE_SITE, _EMAIL, _API_TOKEN, and _SPACES
- *(docz-api)* Check the Confluence credential at startup
- *(queue)* The export:confluence task and a conflict path shared with ingest
- *(doctemplate)* EmbeddedIndexHeader, the index header without the disk tier
- *(confluence)* Confluencetest, an in-memory Confluence site
- *(export)* The repository tree, the blob resolver, and the retry table
- *(export)* Service.Run, one repository's export from a stored snapshot
- *(telemetry)* Export job and page metrics
- *(queue)* The worker serves the export queue
- *(ingest)* Enqueue a Confluence export after each ingest
- *(docz-api)* Run Confluence exports, and -export owner/name
- *(store)* Record each Confluence page's source and the version an edit was expected at
- *(httpapi)* Confluence_url on documents and GET /repos/{owner}/{name}/confluence
- *(ui)* View in Confluence on a document with a page
- *(chart)* Confluence export values, secret key, and env
- *(chart)* DoczAPIExportFailures alert and the export metrics in contrib

### Bug Fixes

- *(export)* Leave a link to a removed document unresolved
- *(confluence)* Say a server-exported page's edits are overwritten

### Documentation

- Record v2.0.0-beta.7 and close IMPL-0023
- Add a temporary README line to check CI path filtering
- Remove the temporary CI path-filter README line
- *(inv-0020)* Docz-api Confluence export without a checkout
- *(inv-0020)* Shared spaces, one-way sync, and the title test
- *(inv-0020)* Folder tests, decisions, and conclusion
- *(inv-0020)* Folder children list with the hierarchical-content scope
- *(design-0021)* Confluence export from docz-api
- *(design-0021)* Resolve all open questions, sharing a space is optional
- *(impl-0024)* Plan Phase B of the Confluence export
- *(impl-0024)* Resolve open questions; DESIGN-0021 approved
- *(design-0021)* Archived pages keep their titles
- *(impl-0024)* All phases on one branch
- *(design-0021)* An inline comment does not bump the page version
- *(impl-0024)* Phase 1 complete
- *(confluence)* Export reads through ExportOptions.FS
- *(impl-0024)* Phase 3 complete
- *(impl-0024)* Phase 4 complete
- *(impl-0024)* Phase 5 complete
- *(impl)* Check off IMPL-0024 Phase 6
- IMPL-0024 Phase 7, the export task
- IMPL-0024 Phase 8, the API and docz-site
- *(chart)* List DoczAPIExportFailures in the README
- *(runbook)* RUNBOOK-0003, enable Confluence export on docz-api
- The folder layout, comments, and the server's Confluence export
- *(design)* DESIGN-0021 Implemented, amending the Data Model for source and edited_expected
- *(impl)* IMPL-0024 testing plan checked off; live server run and release deferred to a person
- *(impl)* IMPL-0024 live server run, initial fixture results
- IMPL-0024 live scenarios recorded, RUNBOOK-0003 verified
- DESIGN-0021 amended for the removed-document link and the server's banner
- *(impl)* IMPL-0024 records both live fixes re-verified
- *(runbook)* RUNBOOK-0003 verified in #162

### Testing

- *(confluence)* Pin the export plan with a corpus golden
- *(confluence)* The plan golden through MapFS, an export that never reads the disk
- *(confluence)* Folders, ownership, recorded ids, and Overwrite over the fake
- *(confluence)* The live round trip gains a folder
- *(export)* Warnings on stderr, the repository name, the JSON folder
- *(confluence)* The inline-comment corpus, FuzzCarryMarkers, and an update over the fake
- *(confluence)* A live inline comment survives an update
- *(store)* Confluence records, the URL join, and ExportInputs as one snapshot
- *(e2e)* A repository's Confluence export through ingest, rename, removal, and disable
- *(confluence)* Live fixture repositories for the server's export check

### Miscellaneous Tasks

- *(ci)* Path-filter the Go jobs and verify GoReleaser with cosign
- *(config)* Export this repository in the folder layout

## [2.0.0-beta.7] - 2026-10-06

### Features

- *(config)* The dormant sync.confluence block
- *(doctemplate)* Write the sync block disabled in .docz.yaml
- *(export/confluence)* Render a docz document to storage format
- *(export/confluence)* The Client interface and its value types
- *(export/confluence)* Typed client errors
- *(export/confluence)* The Confluence v2 client through the Atlassian gateway
- *(export/confluence)* Hooks carried in the context
- *(export/confluence)* A nil-body update moves a page
- *(export/confluence)* Export, the reconcile
- *(cmd)* GitResolver reads the GitHub remote and default branch
- *(export/confluence)* A JSON-shaped report carrying each rendered body
- *(cmd)* Docz export confluence

### Bug Fixes

- *(export/confluence)* A foreign docz property is never edited or archived
- *(export/confluence)* Leave the parent page where it is, and skip known pages when hunting orphans
- *(otel)* Bump to 1.45.0
- *(deps)* Bump otlptracehttp to v1.45.0 and Go to 1.26.6

### Documentation

- *(impl)* Close IMPL-0022 after the v2.0.0-beta.6 run
- *(inv)* Stage five open issues as investigations
- *(inv)* Run INV-0019's prototype over the corpus
- *(inv)* INV-0019 covers the free scratch site and Jira linking
- *(inv)* INV-0019 widens to Jira and Linear work items on the free-plan floor
- *(inv)* INV-0019 maps a DESIGN to a Jira story, drops Notion, defers Linear
- *(inv)* INV-0019 records the live Confluence push and Jira projection
- *(inv)* INV-0019 fixes wide tables and chooses the Mermaid Chart apps
- *(inv)* INV-0019 reads the Mermaid Chart macro back and writes it from the sync
- *(inv)* INV-0019 settles on the Atlassian Labs mermaid viewer
- *(inv)* INV-0019 writes the mermaid viewer macro from the sync
- *(inv)* INV-0019 folds the mermaid source under the rendered diagram
- *(inv)* INV-0019 keeps the table layout attribute and drops page-width properties
- *(inv)* INV-0019 resolves its remaining questions and concludes
- *(inv)* INV-0019 status Concluded
- *(design)* DESIGN-0020, Confluence export of docz documents
- *(design)* Resolve DESIGN-0020 open questions
- *(design)* Reword DESIGN-0020's decisions list for MD029
- *(design)* Number DESIGN-0020's own decisions as its questions
- *(impl)* IMPL-0023, Confluence export Phase A, and approve DESIGN-0020
- *(impl)* Resolve IMPL-0023 open questions
- *(export/confluence)* The package comment covers the client and Export
- *(impl-0023)* Record Phase 6's live runs
- *(readme)* Docz export confluence, its flags, and the sync block
- *(claude)* Pkg/export/confluence, the sync block, the export command, and the sync normaliser
- *(development)* Pkg/export/confluence and just export-live
- *(design-0020)* Amend §3, §5, and §6 with what IMPL-0023 settled
- *(impl-0023)* Phase 7 complete
- *(impl-0023)* Record Phase 8's filed follow-ups and the steps left for a person
- *(impl-0023)* Record PR #153's CI result
- *(impl-0023)* Tick the testing plan and mark what waits on a person
- Fix DESIGN-0019's nested fence and four broken links
- *(impl-0023)* Record the scoped-token runs and the browser pass
- *(impl-0023)* Record the dependency bump and the green CI run

### Testing

- *(parity)* A sync normaliser for the new config block
- *(cmd)* Docz init and docz config carry the sync block
- *(export/confluence)* Render the fleet corpus and every template
- *(export/confluence)* Render invariants and FuzzRender
- *(export/confluence)* Request shapes, decoding, errors, and retries
- *(export/confluence)* A live round trip behind the live tag
- *(export/confluence)* Drive every reconcile arm through a fake client
- *(cmd)* Docz export confluence against a fake client
- *(consumer)* Pkg/export/confluence from outside the module

### Miscellaneous Tasks

- Goldmark, allowed under pkg/export/ only
- Enable sync.confluence for this repository
- *(chart)* Bump charts/docz to 0.2.1 for 2.0.0-beta.7

## [2.0.0-beta.6] - 2026-10-01

### Features

- *(config)* Register runbook as a disabled built-in type
- *(config)* Mark disabled built-ins in TypesHelp
- *(doctemplate)* Add the runbook body template
- *(doctemplate)* Add the runbook README index header
- *(doctemplate)* Add the runbook schema skeleton
- *(doctemplate)* Explain enabling runbook in the generated config
- *(validate)* Add the runbook region kinds to the catalogue
- *(validate)* Require runbook steps to be numbered
- *(runbook)* Add the runbook Doc model and its lookups
- *(runbook)* Add the runbook heading table, pinned to the template
- *(runbook)* Add the step grammar walker
- *(runbook)* Add runbook.Parse
- *(runbook)* Add runbook.Validate and its codes
- *(validate)* Run the runbook typed tier in docz validate
- *(create)* Name the config key that enables a disabled type
- *(ui)* Give the runbook type a curated colour
- *(ui)* Add the runbook blurb and drop the removed plan type's

### Bug Fixes

- *(ingest)* Store built-in registry aliases on the doc_types row

### Documentation

- *(impl)* Complete IMPL-0021 with v2.0.0-beta.5
- *(design)* Add DESIGN-0019 runbook built-in type
- *(design)* Make runbook a first-class type in docz-api and docz-site
- *(design)* Resolve DESIGN-0019 open questions
- *(impl)* Add IMPL-0022 runbook built-in type
- *(impl)* Resolve IMPL-0022 open questions
- *(impl)* Close IMPL-0022 Phase 1
- *(impl)* Correct the template show criterion for a disabled type
- *(validate)* Count fifty kinds in the catalogue comments
- *(impl)* Close IMPL-0022 Phase 2
- *(runbook)* Add RUNBOOK-0001 Cut a v2 beta release
- *(runbook)* Add RUNBOOK-0002 docz-api webhook deliveries fail
- *(impl)* Close IMPL-0022 Phase 3
- *(impl)* Close IMPL-0022 Phase 4
- *(init)* Describe the enabled built-in types in init's help
- *(impl)* Record the typed tier over this repository's runbooks
- *(impl)* Close IMPL-0022 Phase 5
- *(chart)* Enable runbooks only after this release is deployed
- *(readme)* Document runbook, the sixth built-in type
- *(claude)* Describe the runbook type and pkg/runbook
- Make runbook the worked example of a built-in that ships disabled
- *(index)* Link the Runbooks README
- *(impl)* Close IMPL-0022 Phase 7
- *(impl)* Record the IMPL-0022 follow-up issues
- *(impl)* Defer IMPL-0022's release steps to the human-cut tag
- *(impl)* Close IMPL-0022 Phase 6
- *(impl)* Record #143 green in IMPL-0022
- *(impl)* Check off IMPL-0022's testing plan

### Testing

- *(doctemplate)* Add the runbook template golden
- *(config)* Cover runbook as the disabled built-in
- *(repo)* Count enabled types in Init's README check
- *(parity)* Normalise the runbook built-in's config traces
- *(validate)* Cover the runbook region kinds
- *(runbook)* Add the runbook corpus and its goldens
- *(runbook)* Cover the step grammar, Last Verified, and every code
- *(core)* Forbid pkg/runbook to the core and migrate its corpus
- *(cmd)* Cover runbook create, validate, and list
- *(consumer)* Import and exercise pkg/runbook from outside
- *(httpapi)* Resolve the runbook type by name, prefix, and alias
- *(e2e)* Serve an enabled runbook type end to end
- *(ui)* Pin runbook's curated colour and hash postmortem instead
- *(ui)* Mock an enabled runbook and pin its nav entry and blurb

### Miscellaneous Tasks

- *(config)* Enable runbooks in this repository
- *(chart)* Bump charts/docz to 0.2.0 for 2.0.0-beta.6

## [2.0.0-beta.5] - 2026-09-25

### Features

- *(chart)* Charts/docz Chart.yaml
- *(chart)* Shared helpers for charts/docz
- *(chart)* Charts/docz values skeleton
- *(chart)* Charts/docz values schema skeleton
- *(chart)* Port docz-api dependency helpers to charts/docz
- *(chart)* Api block and backends in charts/docz values
- *(chart)* API workload templates in charts/docz
- *(chart)* Backend templates in charts/docz
- *(chart)* Site values block and one otel endpoint for both
- *(chart)* Site workload templates in charts/docz
- *(chart)* One Ingress and HTTPRoute pair per workload
- *(chart)* One helm test hook for both workloads
- *(chart)* Charts/docz NOTES for both workloads
- *(chart)* [**breaking**] Deprecate charts/docz-api and charts/docz-site

### Bug Fixes

- *(chart)* Anchor charts/docz helmignore so the test hook ships
- *(chart)* Omit the site's DOCZ_AUTH_PROVIDERS when auth is none

### Refactor

- *(chart)* Shared docz.hpa helper

### Documentation

- *(impl)* Record the v2.0.0-beta.4 release checks for IMPL-0020
- IMPL-0020 Completed, DESIGN-0017 Implemented
- *(inv)* INV-0014, consolidating the docz-api and docz-site charts
- *(inv)* Conclude INV-0014, one merged chart for new installs
- *(design)* DESIGN-0018, one Helm chart for docz
- *(design)* Resolve DESIGN-0018 open questions
- *(design)* DESIGN-0018 uses an empty extraLabels map for tracking
- *(impl)* IMPL-0021, charts/docz and v2.0.0-beta.5
- Resolve IMPL-0021 open questions and amend DESIGN-0018
- *(chart)* Charts/docz README template
- *(impl)* IMPL-0021 Phase 1 gates pass
- *(impl)* Record IMPL-0021 API render parity
- *(impl)* Close IMPL-0021 Phase 2 gates
- *(impl)* Record IMPL-0021 site wiring
- *(impl)* Verify authRedirectBase wording for IMPL-0021
- *(impl)* Record IMPL-0021 site and edge render parity
- *(chart)* Charts/docz README
- *(deploy)* Tailscale operator guide for GitHub webhooks
- *(impl)* Record IMPL-0021 schema rejections
- *(impl)* Close IMPL-0021 Phase 4 gates
- *(impl)* Close IMPL-0021 Phase 3 gates
- Name charts/docz as the chart
- *(impl)* Close IMPL-0021 Phase 5 gates
- *(impl)* Record IMPL-0021 follow-up issues

### Testing

- *(chart)* Charts/docz ci-values skeleton
- *(chart)* Pin charts/docz naming and label helpers
- *(chart)* Charts/docz ci-values for the API
- *(chart)* Port docz-api suites to charts/docz
- *(chart)* Point the helpers suite at api-deployment
- *(chart)* Charts/docz ci-values for the site
- *(chart)* Port docz-site suites to charts/docz
- *(chart)* Rename a ported site test to auth.providers
- *(chart)* Wiring, selector, edge, extraLabels, Tailscale, version suites

### Miscellaneous Tasks

- *(chart)* Charts/docz .helmignore
- *(chart)* Chart.just module for charts/docz
- Chart::lint in the root ci gate
- Helm-unittest finds suites in subdirectories
- *(publish)* A chart component for charts/docz
- *(publish)* Charts publish from tags, not from merges
- *(prerelease)* Publish charts/docz from the beta tag

## [2.0.0-beta.4] - 2026-09-24

### Features

- *(ui)* Generate the client from the one spec at api/openapi.yaml
- *(chart)* Docz-site chart 0.2.0 at appVersion 2.0.0-beta.4

### Bug Fixes

- *(ui)* Clear trivy's two HIGH advisories in bun.lock
- Stop quoting placeholder DSNs and a docz-api URL in new files

### Documentation

- IMPL-0019 Phase 5 integration and release checks pass; tag deferred to a human
- IMPL-0019 Phase 5 beta.3 released and verified
- Complete IMPL-0019 and implement DESIGN-0016
- *(design)* DESIGN-0017 move docz-site in as ui/
- *(design)* Resolve DESIGN-0017 open questions, all (a)
- *(design)* DESIGN-0017 §7 — Go jobs are unfiltered, drop the spec output
- *(impl)* IMPL-0020 docz-site move-in, v2.0.0-beta.4
- Resolve IMPL-0020 open questions (all a); approve DESIGN-0017
- *(impl)* IMPL-0020 lint-actions is clean after the publish changes
- *(impl)* Record the IMPL-0020 Phase 0 publish dry run
- *(impl)* Record IMPL-0020 Phase 1 — docz-site sweep merged at f1203c9
- *(impl)* Record the IMPL-0020 Phase 2 graft commands
- *(ui)* Retarget links to docz-api's old repository at docz
- *(impl)* IMPL-0020 Phase 2 local gates pass
- *(impl)* IMPL-0020 Phase 2 PR opened ([#130](https://github.com/donaldgifford/docz/issues/130))
- *(impl)* Record the IMPL-0020 Phase 2 CI fixes
- *(impl)* Record the IMPL-0020 Phase 3 spec drift drill
- *(impl)* Record the IMPL-0020 Phase 3 ui image probe
- *(ui)* Point docz-site's repository URLs at the monorepo
- *(archive)* State the docz-site namespace rule and index both trees
- *(impl)* The archive excludes already cover docs/archive/ui
- *(ui)* Bump the docz-site chart once per release, before the tag
- *(claude)* A Frontend section for ui/
- A frontend section in README, DEVELOPMENT, and CONTRIBUTING
- *(inv)* Conclude INV-0012, the client generates from the one spec
- *(inv)* INV-0012's answer opens with a verdict validate can read
- *(adr)* Correct ADR-0004's two claims DESIGN-0017 disproved
- *(impl)* Record the IMPL-0020 follow-up issues and local release checks

### Testing

- *(ui)* Snapshot the archived fixtures into src/mocks/content
- *(archive)* Pin the docz-site URL sweep and the ui/ module fence

### Miscellaneous Tasks

- *(docker)* Keep ui/ out of the docz-api build context
- *(docker)* Split bake targets per component (-api)
- *(just)* Point the api bake recipes at the -api targets
- *(publish)* Parameterise ghcr.yml and ecr.yml by component
- *(release)* Pass component: api to both publish calls
- Add the ui path-filter output
- *(mise)* Pin bun 1.3.14 and node 24.14.0 for ui/
- *(renovate)* Extend the node preset for ui/
- *(ui)* Fence ui/ off from the root Go module
- *(ui)* Fold docz-site's repository-level files into the root
- Fold docz-site's .github into the root and delete ui/.github
- Add the ui and ui-e2e jobs; helm-unittest walks every chart
- *(just)* Run ui.just from ui/ and point it at the moved chart and stack
- *(just)* Root ci gate runs the ui chain
- *(ui)* Install prettier for the format check
- *(trufflehog)* Exclude the exclude file's own history
- *(codeql)* Ignore two non-production ui files, with reasons
- *(ui)* Feed the spec to Dockerfile.ui as a named build context
- *(docker)* Add the -ui bake family for docz-site
- *(docker)* Bake both images when docker or ui changed
- *(just)* Add ui docker-build, the no-bake spelling of dev-ui
- *(deploy)* Build both images from this repository in deploy/ui
- *(deploy)* Build the local site from ui/ against the api local stack
- *(release)* Publish docz-site's image and chart from the same tag

## [2.0.0-beta.3] - 2026-09-23

### Features

- *(config)* ParseBytes decodes .docz.yaml bytes with Load's normalisation (IMPL-0019 Phase 1)

### Bug Fixes

- *(kinds,validate)* Read the option spellings the corpus actually uses

### Refactor

- *(api)* Import docz-api's packages under github.com/donaldgifford/docz/v2
- *(api)* Import docz's pkg/ under the /v2 module path
- *(ingest)* Parse .docz.yaml with doczcfg.ParseBytes
- *(search)* Name the index attributes the attribute lists share

### Documentation

- IMPL-0018 Completed — v2.0.0-beta.1 is released
- INV-0011 — consolidating docz-api and docz-site into one repo
- *(inv-0011)* Resolve seven open questions — one module, pkg/ stays
- *(adr-0004)* One repository, one module — record the consolidation
- *(adr-0004)* Resolve OQ 1 — archive all 43 incoming docs, renumber none
- *(adr-0004)* Successors for unfinished work, and a status sweep first
- *(adr-0004)* Resolve OQ 2/3/4, delete doczcontract, flip to Accepted
- Correct the no-shim claim for make build and make test
- Correct the log-% replacement claim in CLAUDE.md
- DESIGN-0016 — move docz-api in (internal/, cmd/docz-api, api/, charts/)
- Resolve DESIGN-0016's six open questions, status Approved
- IMPL-0019 — docz-api move-in, v2.0.0-beta.3
- Resolve IMPL-0019's six open questions
- Describe api and ui as just modules (IMPL-0019 Phase 0)
- IMPL-0019 Phase 0 govulncheck task checked off
- IMPL-0019 In Progress; Phase 0 complete
- Document config.ParseBytes in CLAUDE.md (IMPL-0019 Phase 1)
- IMPL-0019 Phase 2 docz-api sweep tasks deferred to a human
- IMPL-0019 Phase 2 status sweep merged, forward pointers in docz-api #44
- Record IMPL-0019 Phase 2 clone and filter-repo invocation
- Check off IMPL-0019 Phase 2 graft merge tasks
- Check off IMPL-0019 Phase 2 Dockerfile references
- Check off IMPL-0019 Phase 2 cliff.toml task
- Check off IMPL-0019 Phase 2 PR task
- Check off IMPL-0019 Phase 3 rewrite and tidy tasks
- Check off IMPL-0019 Phase 3 api.just task
- Check off IMPL-0019 Phase 3 docker.just task
- Check off IMPL-0019 Phase 3 ci gate task
- Check off IMPL-0019 Phase 3 ParseBytes swap
- Check off IMPL-0019 Phase 3 doczcontract task
- Record IMPL-0019 Phase 3 lint baseline (8 findings)
- Check off IMPL-0019 Phase 3 reflow task
- Check off IMPL-0019 Phase 3 lint findings task
- Clone docz, not docz-api, in the server's first-time setup
- Check off IMPL-0019 Phase 3 archive-spared test
- Record IMPL-0019 Phase 3 consumer go.sum count
- CLAUDE.md for IMPL-0019 Phase 3 (api module, archive test, ParseBytes in ingest)
- Check off IMPL-0019 Phase 3 PR task
- Name docz-api's old module path in CLAUDE.md without spelling it
- Check off IMPL-0019 Phase 4 layer rule and GHCR access
- *(archive)* Say what an ID means inside docs/archive/api/
- Check off IMPL-0019 Phase 4 archive README
- *(config)* Keep docs/archive/ out of the wiki and the api listing
- Check off IMPL-0019 Phase 4 exclude tasks
- Check off IMPL-0019 Phase 4 wiki nav check (0 archive pages, 55 total)
- Check off IMPL-0019 Phase 4 publish-image task
- Check off IMPL-0019 Phase 4 chart task
- *(investigation)* INV-0012 and INV-0013, successors to docz-api INV-0002 and INV-0003
- Check off IMPL-0019 Phase 4 successor investigations
- CLAUDE.md for IMPL-0019 Phase 4 (internal/ is the server's, layer rule, archive, beta publishing)
- Check off IMPL-0019 Phase 4 CLAUDE.md task

### Styling

- *(api)* Gofumpt/golines reflow of internal/ and cmd/docz-api/

### Testing

- *(config)* Pin ParseBytes to Load and to reading nothing (IMPL-0019 Phase 1)
- *(consumer)* Prove config.ParseBytes reachable from outside the module (IMPL-0019 Phase 1)
- *(ingest)* Keep the fixture-manifest clause, delete internal/doczcontract
- Pin that the import rewrite spared docz-api's archive
- Exempt the archive test from its own old-module-path scan
- *(layer)* Pkg/ never imports the server's internal/
- Wiki.exclude and api.exclude agree on docs/archive/

### Miscellaneous Tasks

- Claude settings and gitignore
- Cover the incoming repos in .gitignore, converge claude settings
- *(claude)* Allow docz validate and gh issue
- Replace make with just (ADR-0004 Decision 4)
- Drop makefmt and checkmake with the Makefile
- Go 1.26.5 across both modules and mise (IMPL-0019 Phase 0)
- Delete .checkmake.ini (IMPL-0019 Phase 0)
- *(just)* Compose api and ui as optional modules (IMPL-0019 Phase 0)
- Skip the Go jobs on a PR labelled graft (IMPL-0019 Phase 0)
- Graft docz-api's history into docz (IMPL-0019 Phase 2)
- *(api)* Point Docker references at Dockerfile.api and deploy/api/
- *(changelog)* Skip docz-api's grafted history in git-cliff
- Skip the license check on the graft PR
- *(api)* Point docz-api's image, chart, and changelog metadata at the docz repo
- Go mod tidy the merged module
- *(api)* Load api.just as the root's api module
- *(api)* Fold docker.just into api.just
- Run the api module's lint, tests, and chart lint in just ci
- *(lint)* Exclude two gosec false positives in the server, with reasons
- *(consumer)* Go mod tidy after the merge
- *(prerelease)* Publish docz-api's image and chart on a beta tag
- *(chart)* Docz-api chart 0.9.0 for v2.0.0-beta.3
- *(api)* Stop tagging a beta image as latest

## [2.0.0-beta.1] - 2026-09-21

### Features

- *(go.mod)* [**breaking**] Move to the /v2 module path
- *(docparse)* Add the region marker walker
- *(docparse)* Add ListItems and Tables
- *(document)* Add the optional schema frontmatter field
- *(template)* Wrap every built-in template section in a region
- *(template)* Embed a marker skeleton per built-in type
- *(kinds)* Add the shared region readers and heading inference
- *(validate)* Add the generic document validator
- *(impl)* Typed IMPL documents with the phase and task grammar
- *(impl)* Type-tier validator for IMPL documents
- *(docwrite)* Byte cores for status, task state, and render
- *(rfc)* Typed RFC documents
- *(adr)* Typed ADR documents
- *(design)* Typed DESIGN documents
- *(investigation)* Typed INV documents
- *(doctemplate)* Schema resolution with an enforced name grammar
- *(wiki)* Add Init and UpdateNav orchestration (IMPL-0018 Phase 2)
- *(repo)* Add pkg/doczcore/repo with Repo, typed errors, hooks, and the reads
- *(repo)* Add Update and Create (IMPL-0018 Phase 3 tasks 4-5)
- *(repo)* Add SetStatus, Init, and the template pair (IMPL-0018 Phase 3 tasks 6-8)
- *(repo)* Add Validate and InsertRegions (IMPL-0018 Phase 3 tasks 9-11)
- *(config)* [**breaking**] ADR-0003 — remove plan from the built-in catalogue
- *(cmd)* Runner carries the repo API, wired in PersistentPreRunE
- *(cmd)* Signal context and the hook-to-slog mapping
- *(cmd)* [**breaking**] Every command orchestrates through the repo and wiki API
- *(cmd)* Docz validate composes the three tiers
- *(cmd)* Docz validate --fix marks the regions inference finds

### Bug Fixes

- *(kinds)* Number reader lines from the region, not its body
- *(validate)* Stop reporting toc.missing on an unmarked document with a real ToC
- *(cmd,repo)* Act on the Phase 5 review pass (IMPL-0018)
- *(parity)* Compute $DATE in UTC and freeze the fixture date it hid

### Refactor

- *(toc)* Locate the ToC region through docparse.Regions
- *(document)* Move ErrUnsupportedLineEndings to the facts layer
- *(kinds)* Own the region-to-document line conversion
- *(doctemplate)* Promote internal/template to pkg/doczcore/doctemplate
- *(index)* Promote internal/index and add Splice, Scaffold, and the markers
- *(wiki)* Promote internal/wiki to pkg/wiki, emptying internal/

### Documentation

- INV-0008, DESIGN-0012, IMPL-0017 — the updated frontmatter field ([#93](https://github.com/donaldgifford/docz/issues/93))
- INV-0009 — ToC regeneration in docz update and markdownlint MD051 ([#101](https://github.com/donaldgifford/docz/issues/101))
- INV-0010 and DESIGN-0013 — IMPL plan API and a library-first docz ([#102](https://github.com/donaldgifford/docz/issues/102))
- V2 API unit — ADR-0002/0003, DESIGN-0014/0015, IMPL-0018 ([#104](https://github.com/donaldgifford/docz/issues/104))
- Defer the claude-skills plugin update past v2, retarget #97 to docz validate ([#105](https://github.com/donaldgifford/docz/issues/105))
- Spell the /v2 module path in README, DEVELOPMENT, and CLAUDE.md
- *(claude)* Describe the parity suite in CLAUDE.md
- Record how pr-semver-bump v1.7.4 treats a beta tag
- Document the Phase 1 type layer in CLAUDE.md and DEVELOPMENT.md
- Record the Phase 2 promotions in CLAUDE.md and DEVELOPMENT.md
- *(impl-0018)* Record the five wiki behaviour deltas Phase 5 must reconcile
- *(repo)* Cover pkg/doczcore/repo in the consumer module and the guides
- Mark regions in docz's own documents (docz validate --fix)
- Fix the 56 validation errors the corpus migration exposed (IMPL-0018 Phase 5)
- The ADR-0001 amendment, living docs, and the EXPERIMENTAL markers (IMPL-0018 Phase 5)
- DESIGN-0014/0015 Implemented, IMPL-0017 retargeted to v2 (IMPL-0018 Phase 5)
- Correct the issue #97 deferral note (IMPL-0018 Phase 5)
- Tick the Testing Plan, mark the four deferred tasks (IMPL-0018 Phase 5)
- Record the review-pass behaviour in CLAUDE.md (IMPL-0018 Phase 5)
- Record the parity date fix and clear the design index drift

### Testing

- *(consumer)* Import the /v2 path from the external module
- *(parity)* Add the seven fixture repositories
- *(parity)* Add the golden driver behind the parity build tag
- *(parity)* Add the parity and parity-capture targets with v1.2.2 goldens
- *(parity)* Make the suite hermetic and reject irregular fixture files
- *(docparse)* Golden corpus and fuzz target for the region walker
- *(kinds)* Pin the readers against the real corpus
- *(validate)* Tables per code family and the derivation goldens
- *(doczcore)* Enforce the layer rules mechanically
- *(impl)* Golden corpus of ten real plans
- *(impl)* Pin what the rendered template parses to
- *(types)* Bind each heading table to its embedded template
- *(consumer)* Prove the v2 type layer from outside the module
- *(rfc,adr,design,investigation)* Golden corpora from the real fleet
- *(rfc,adr,design,investigation)* Parse each package's own rendered template
- *(consumer)* Cover the three promoted packages from outside the module

### Miscellaneous Tasks

- Point the version ldflags at the /v2 path
- Build pre-releases from hand-pushed beta tags
- Make parity and docz validate part of make ci (IMPL-0018 Phase 5)
- *(make)* Name test-consumer in the ci target's help line

## [1.2.2] - 2026-08-30

### Bug Fixes

- *(config)* Add json struct tags mirroring .docz.yaml key spellings ([#91](https://github.com/donaldgifford/docz/issues/91))

### Documentation

- Flip DESIGN-0011 to Implemented and IMPL-0016 to Completed ([#90](https://github.com/donaldgifford/docz/issues/90))

## [1.2.1] - 2026-08-29

### Miscellaneous Tasks

- *(docz)* Dogfood the api block — publish docs pages + contributor guides ([#88](https://github.com/donaldgifford/docz/issues/88))

## [1.2.0] - 2026-08-26

### Features

- V1.2.0 — api config block and docparse.Title (IMPL-0016) ([#84](https://github.com/donaldgifford/docz/issues/84))

## [1.1.1] - 2026-08-11

### Features

- *(template,config)* Prefix-qualified H1s, PLAN off by default, DESIGN-0011/INV-0007 ([#83](https://github.com/donaldgifford/docz/issues/83))

### Documentation

- Mark DESIGN-0010 Implemented and IMPL-0015 Completed ([#79](https://github.com/donaldgifford/docz/issues/79))

## [1.1.0] - 2026-08-03

### Features

- *(config,document)* V1.1.0 — changelog config block and ParseChangelog (DESIGN-0010/IMPL-0015) ([#78](https://github.com/donaldgifford/docz/issues/78))

### Documentation

- Flip IMPL-0014 to Completed post-v1.0.0 tag ([#72](https://github.com/donaldgifford/docz/issues/72))

## [1.0.0] - 2026-07-05

### Features

- *(config)* Replace viper with yaml.v3 in config.Load (IMPL-0014 Phase 1) ([#70](https://github.com/donaldgifford/docz/issues/70))
- [**breaking**] V1.0.0 — the five-package pkg/doczcore public core (IMPL-0014) ([#71](https://github.com/donaldgifford/docz/issues/71))

### Documentation

- Mark DESIGN-0007 Implemented, resolve OQ3/OQ5/OQ8 (post-v0.5.0) ([#67](https://github.com/donaldgifford/docz/issues/67))
- Mark IMPL-0013 Completed (post-v0.5.0) ([#68](https://github.com/donaldgifford/docz/issues/68))
- Accept ADR-0001 single public core, add INV-0006 + IMPL-0014 ([#69](https://github.com/donaldgifford/docz/issues/69))

## [0.5.0] - 2026-07-01

### Features

- Promote parsing core to public pkg/doczcore surface ([#66](https://github.com/donaldgifford/docz/issues/66))

## [0.4.1] - 2026-06-24

### Documentation

- Mark DESIGN-0006 Implemented and IMPL-0012 Completed (post-merge) ([#57](https://github.com/donaldgifford/docz/issues/57))
- INV-0005 + DESIGN-0007/0008/0009 for docz-api and docz-site ([#64](https://github.com/donaldgifford/docz/issues/64))

### Miscellaneous Tasks

- Rm dependabot.yml ([#58](https://github.com/donaldgifford/docz/issues/58))
- Schema store additions ([#63](https://github.com/donaldgifford/docz/issues/63))
- Upgrade Go to 1.26.4, bump CI actions and tooling ([#65](https://github.com/donaldgifford/docz/issues/65))

## [0.4.0] - 2026-06-23

### Features

- Custom document type support (DESIGN-0006 / IMPL-0012) ([#56](https://github.com/donaldgifford/docz/issues/56))

## [0.3.0] - 2026-06-15

### Features

- *(cmd,config)* IMPL-0009 Runner pattern + DocType registry implementation (phases 2-11) ([#49](https://github.com/donaldgifford/docz/issues/49))
- *(cmd,document)* Docz status set CLI primitive (DESIGN-0005, IMPL-0011) ([#53](https://github.com/donaldgifford/docz/issues/53))

### Refactor

- *(wiki)* IMPL-0008 Phase 1 move writeMkDocsYAML into internal/wiki
- *(toc)* IMPL-0008 Phase 2 move updateToCs into internal/toc
- *(wiki)* IMPL-0008 Phase 3 extract wiki.BuildNav helper
- *(document,index)* IMPL-0008 Phase 4 split internal/index
- *(document)* IMPL-0008 Phase 5 single LoadFrontmatter helper
- *(document)* IMPL-0008 Phase 6 single DoczFilePattern + IsDoczFile
- *(template,toc)* IMPL-0008 Phase 7 rename Slugify variants
- *(wiki)* IMPL-0008 Phase 8 DocTitle returns "", err on failure
- *(index)* IMPL-0008 Phase 9 typed UpdateOutcome
- IMPL-0008 Phase 10 rename TemplateData and ToCConfig

### Documentation

- *(inv)* INV-0004 mdp integration resolved -- pkg/ now public ([#42](https://github.com/donaldgifford/docz/issues/42))
- *(inv)* INV-0002 Wave 4 status update for IMPL-0008
- *(impl)* IMPL-0008 Phase 11 partial - check off non-merge tasks
- *(impl)* Mark IMPL-0008 Completed after PRs #44 and #45 merged
- *(design)* IMPL-0009 Phase 1 DESIGN-0004 Runner pattern + DocType registry ([#47](https://github.com/donaldgifford/docz/issues/47))

### Performance

- *(update)* IMPL-0007 eliminate redundant file reads and heading parses ([#43](https://github.com/donaldgifford/docz/issues/43))

### Miscellaneous Tasks

- Nudge workflow trigger

## [0.2.0] - 2026-05-25

### Features

- *(config)* IMPL-0006 correctness and duplication cleanup ([#41](https://github.com/donaldgifford/docz/issues/41))

### Other

- Catalog-info and codeowners

### Documentation

- *(inv)* Add INV-0003 init/update should respect config-listed types
- *(inv)* Add INV-0004 v1 release plan — TUI, mdp preview, CLI parity
- *(inv)* Record INV-0004 design-review decisions
- *(inv)* Reopen INV-0004 mdp integration question
- *(impl)* Mark IMPL-0005 as Completed
- *(inv)* Add IMPL-0006..0009 prerequisite gate to INV-0004

### Miscellaneous Tasks

- Add .github/CODEOWNERS
- Add .github/dependabot.yml
- Add catalog-info.yaml

## [0.1.0] - 2026-05-15

### Bug Fixes

- Fmt

### Refactor

- *(config)* Centralize file modes, filenames, and minHeadings constants
- Modernize Go stdlib idioms
- Cobra hygiene and Validate style polish

### Documentation

- *(inv)* Add INV-0002 architectural review and cleanup opportunities
- *(impl)* Add IMPL-0005 through IMPL-0009 for INV-0002 cleanup waves
- *(impl)* Check off IMPL-0005 Phase 4 PR task with PR #36 link

### Testing

- Add regression tests for time.DateOnly and bytes.NewReader swaps

### Miscellaneous Tasks

- *(claude)* Enable additional skills plugins and permissions allowlist

## [0.0.12] - 2026-04-02

### Bug Fixes

- *(update)* Skip disabled types in docz update

## [0.0.11] - 2026-04-02

### Features

- *(config)* Add markdown_extensions, docs_dir, repo_url, site_url, theme to WikiConfig
- *(wiki)* Write docs_dir, repo_url, site_url, theme, markdown_extensions to mkdocs.yml

### Bug Fixes

- *(release)* Add ldflags to goreleaser and fix binary name typo

### Documentation

- Add markdown_extensions and optional fields to wiki config docs

### Testing

- Add tests for markdown_extensions and optional mkdocs fields

## [0.0.10] - 2026-04-02

### Features

- *(config)* Add Plugins field to WikiConfig
- *(init)* Add wiki.plugins to default config
- *(wiki)* Write configured plugins to mkdocs.yml
- *(template)* Add embedded wiki_index.md template
- *(template)* Add EmbeddedWikiIndex() accessor
- *(template)* Add WikiIndexData, ResolveWikiIndex, RenderWikiIndex
- *(wiki)* Rewrite ensureDocsIndex to use wiki index template

### Bug Fixes

- *(init)* Skip disabled types in docz init

### Documentation

- *(inv)* Add INV-0001 wiki init template and init enabled fix
- *(inv)* Conclude INV-0001 with decisions
- *(impl)* Add IMPL-0004 wiki init template and init enabled fix
- *(impl)* Resolve IMPL-0004 open questions
- Add wiki plugins, index template, and init enabled docs to README
- Add wiki_index.md and ResolveWikiIndex to DEVELOPMENT.md
- *(impl)* Mark IMPL-0004 as completed

### Testing

- Add tests for init disabled types and wiki plugins
- Add wiki index template unit and integration tests

## [0.0.9] - 2026-03-22

### Features

- *(toc)* Add core ToC package with heading parsing and slug generation
- *(config)* Add ToCConfig struct with defaults
- *(cmd)* Add toc section to default config in docz init
- *(cmd)* Wire ToC generation into docz update
- *(template)* Add ToC markers to all six document templates

### Bug Fixes

- All dependabots
- *(toc)* Fix Slugify doc comment and check off testing plan

### Documentation

- *(design)* Add DESIGN-0003 table of contents generation
- Add ToC feature documentation to README
- Add internal/toc package to DEVELOPMENT.md
- Add internal/toc to CLAUDE.md architecture section
- *(impl)* Mark IMPL-0003 as completed
- Add note about adding ToC markers to pre-v0.0.8 documents

### Testing

- *(toc)* Add unit tests for ToC package
- *(toc)* Add golden file test for ToC output
- *(config)* Add ToCConfig default and round-trip tests
- *(template)* Regenerate golden files with ToC markers
- *(cmd)* Add integration tests for ToC in update and create

### Miscellaneous Tasks

- Disable dependabot

## [0.0.8] - 2026-03-14

### Bug Fixes

- *(wiki)* Use "Home" title for root index.md in nav

### Documentation

- Update README, DEVELOPMENT, design statuses, and add CLAUDE.md

### Miscellaneous Tasks

- Initialize docz and wiki for the project

## [0.0.7] - 2026-03-14

### Features

- *(config)* Add WikiConfig struct with defaults and wire into config system
- *(wiki)* Add titles package for nav title extraction
- *(wiki)* Add NavEntry, ScanDocs, and SortEntries for nav tree building
- *(wiki)* Add MkDocs YAML read/write and nav serialization
- *(cmd)* Add wiki init and wiki update commands
- *(cmd)* Wire wiki nav auto-update into docz create
- *(cmd)* Add verbose output and edge case handling to wiki commands

### Documentation

- *(impl)* Add implementation plan for wiki command (DESIGN-0002)
- Add wiki command documentation to README and DEVELOPMENT
- *(impl)* Mark IMPL-0002 as completed

### Testing

- *(config)* Add wiki config default and round-trip tests
- *(wiki)* Add unit tests for title extraction functions
- *(wiki)* Add unit tests for nav tree scanning and sorting
- *(wiki)* Add unit tests for MkDocs YAML I/O and nav merging
- *(cmd)* Add integration tests for wiki init, update, and create
- *(wiki)* Add golden file test for nav output

## [0.0.6] - 2026-03-11

### Documentation

- *(design)* Add wiki command design doc for MkDocs TechDocs integration
- *(design)* Resolve open questions in wiki command design

## [0.0.5] - 2026-03-08

### Features

- *(cmd)* Add type aliases and fix help text for all commands

## [0.0.4] - 2026-03-08

### Bug Fixes

- *(config)* Wire plan type into config and fix docs

## [0.0.3] - 2026-03-07

### Features

- *(docs)* Add investigation document type

## [0.0.2] - 2026-03-07

### Features

- *(docs)* Add plan template, update impl template, and add project docs

### Bug Fixes

- *(templates)* Suppress MD025/MD041 lint errors and add frontmatter to design doc

## [0.0.1] - 2026-02-24

### Features

- *(template)* Add embedded default templates for all document types
- Implement core internal packages for template, config, and document
- *(cmd)* Implement init, create, and version commands
- *(index)* Implement index generation and update command
- *(cmd)* Add list command and fix all lint issues
- *(cmd)* Add template and config commands with tests
- Add Phase 5 polish - verbose flag, config validation, Makefile updates

### Bug Fixes

- *(deps)* Move cobra and viper to direct dependencies
- *(cmd)* Extract json format string to constant

### Refactor

- Move main.go to cmd/docz/main.go

### Documentation

- Add design document and example scripts
- Mark implementation plan as completed

### Testing

- Add unit tests for template, config, and document packages
- Add integration and golden file tests for create and templates

