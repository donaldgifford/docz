-- +goose Up

-- When a repository was hidden from readers: GitHub said it left the App, or a
-- check could no longer find it (DESIGN-0031 §5). Nothing else about the row
-- changes, and its next successful ingest clears it.
ALTER TABLE repos ADD COLUMN hidden_at TIMESTAMPTZ;
CREATE INDEX repos_hidden ON repos (id) WHERE hidden_at IS NOT NULL;

-- The latest known state of each repository that has a docz config, whether or
-- not it was ever ingested. It joins repos on owner and name and holds no
-- foreign key to it, since most rows are here because there is no repos row. A
-- registered repository with no row reads as ingested. It is a report: nothing
-- decides who may read what from it.
CREATE TABLE repo_ingests (
    owner           TEXT        NOT NULL,
    name            TEXT        NOT NULL,
    installation_id BIGINT      NOT NULL REFERENCES installations (id) ON DELETE CASCADE,
    state           TEXT        NOT NULL,
    reason          TEXT        NOT NULL DEFAULT '',
    message         TEXT        NOT NULL DEFAULT '',
    warnings        JSONB       NOT NULL DEFAULT '[]',
    private         BOOLEAN,                     -- as GitHub last answered
    archived        BOOLEAN,
    visible         BOOLEAN,
    public_read     BOOLEAN,                     -- access.scopes holds public:read
    config_sha      TEXT        NOT NULL DEFAULT '',
    requested_by    TEXT        NOT NULL DEFAULT '',
    missing_since   TIMESTAMPTZ,                 -- when a check first missed it
    checked_at      TIMESTAMPTZ,
    last_attempt_at TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (owner, name)
);

CREATE INDEX repo_ingests_installation ON repo_ingests (installation_id);

-- One row per check an admin asked for.
CREATE TABLE repo_checks (
    id           BIGSERIAL   PRIMARY KEY,
    status       TEXT        NOT NULL,
    message      TEXT        NOT NULL DEFAULT '',
    requested_by TEXT        NOT NULL DEFAULT '',
    visible      INTEGER     NOT NULL DEFAULT 0,
    registered   INTEGER     NOT NULL DEFAULT 0,
    probed       INTEGER     NOT NULL DEFAULT 0,
    with_config  INTEGER     NOT NULL DEFAULT 0,
    errors       INTEGER     NOT NULL DEFAULT 0,
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at  TIMESTAMPTZ
);

-- One unfinished check at a time, whichever replica is asked.
CREATE UNIQUE INDEX repo_checks_one_unfinished ON repo_checks ((true)) WHERE finished_at IS NULL;

-- +goose Down

DROP TABLE repo_checks;
DROP TABLE repo_ingests;
-- Without the column an older docz-api would serve these again.
DELETE FROM repos WHERE hidden_at IS NOT NULL;
DROP INDEX repos_hidden;
ALTER TABLE repos DROP COLUMN hidden_at;
