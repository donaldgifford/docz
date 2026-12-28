# CLAUDE.md: `internal/repocheck`

Loaded when a session works under this directory. The repository's map is the root `CLAUDE.md`.

## The check for missed repositories

`internal/repocheck` (DESIGN-0031 §2, IMPL-0035 Phase 5) compares what the App
can see with what docz-api serves, reads the `.docz.yaml` of the rest in batches
of 50, and records what it finds in `repo_ingests`. **It runs only when an admin
asks**: nothing starts one at boot, on a timer, or from a webhook, and it
enqueues no ingest of what it finds. The exception is a registered repository
that was made private or public (`reingest`), since only an ingest reads the
config that says who may read it (INV-0042).

- **The rules about not writing over newer rows are in the SQL**
  (`UpsertCheckedRepo`, `DropCheckedRepo`, `MarkReposSeen`, `MarkRepoMissing`),
  each one statement, comparing `updated_at` with the check's `started_at`, both
  the database's clock. Do not read first and write after.
- **Hiding a registered repository takes two looks ten minutes apart**
  (`gone.go`), and only a 404 for the repository itself, behind a complete
  listing of an installation that is not suspended, is a look. An error means
  "not known" everywhere: it never drops a row.
- `ListRepositories` returns everything or an error, so a caller cannot mistake
  half a listing for all of it.
- The job (`internal/queue/check.go`) names no check: `Run` takes the unfinished
  row, and the partial unique index `repo_checks_one_unfinished` keeps that to
  one across replicas.
- **`internal/githubapp/githubtest`** is a GitHub for tests, over real HTTP: App
  installations, paged listings, renames, both GraphQL queries, and failures by
  path. Use it rather than a new stub transport.
