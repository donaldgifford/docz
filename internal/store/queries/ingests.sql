-- name: UpsertRepoIngest :exec
-- Records where one repository's ingest stands. A repository nobody has seen a
-- docz config in gets no row: without config facts, only one that is already
-- tracked or registered is written, so the table holds docz repositories only.
-- What the config said is kept when this attempt never read it.
INSERT INTO repo_ingests AS i (
    owner, name, installation_id, state, reason, message, warnings,
    private, public_read, visible, config_sha, last_attempt_at
)
SELECT @owner::text, @name::text, @installation_id::bigint, @state::text, @reason::text, @message::text,
       COALESCE(sqlc.narg('warnings')::jsonb, '[]'), sqlc.narg('private')::boolean, sqlc.narg('public_read')::boolean,
       sqlc.narg('visible')::boolean, COALESCE(sqlc.narg('config_sha')::text, ''), now()
WHERE sqlc.narg('config_sha')::text IS NOT NULL
   OR EXISTS (SELECT 1 FROM repos r WHERE r.owner = @owner AND r.name = @name)
   OR EXISTS (SELECT 1 FROM repo_ingests t WHERE t.owner = @owner AND t.name = @name)
ON CONFLICT (owner, name) DO UPDATE SET
    installation_id = EXCLUDED.installation_id,
    state           = EXCLUDED.state,
    reason          = EXCLUDED.reason,
    message         = EXCLUDED.message,
    warnings        = COALESCE(sqlc.narg('warnings')::jsonb, i.warnings),
    private         = COALESCE(EXCLUDED.private, i.private),
    public_read     = COALESCE(EXCLUDED.public_read, i.public_read),
    visible         = COALESCE(EXCLUDED.visible, i.visible),
    config_sha      = COALESCE(sqlc.narg('config_sha')::text, i.config_sha),
    missing_since   = CASE WHEN EXCLUDED.visible THEN NULL ELSE i.missing_since END,
    last_attempt_at = now(),
    updated_at      = now();

-- name: DeleteUnregisteredIngest :execrows
-- Drops the row of a repository that was never ingested, which has nothing to
-- keep. A registered one is left alone.
DELETE FROM repo_ingests i
WHERE i.owner = $1 AND i.name = $2
  AND NOT EXISTS (SELECT 1 FROM repos r WHERE r.owner = i.owner AND r.name = i.name);

-- name: DeleteUnregisteredIngestsByInstallation :execrows
DELETE FROM repo_ingests i
WHERE i.installation_id = $1
  AND NOT EXISTS (SELECT 1 FROM repos r WHERE r.owner = i.owner AND r.name = i.name);

-- name: HideRepoByOwnerName :many
-- Hides a repository from readers and keeps its content (DESIGN-0031 §5).
UPDATE repos SET hidden_at = COALESCE(hidden_at, now()) WHERE owner = $1 AND name = $2 RETURNING id;

-- name: HidePrivatizedRepo :execrows
-- Hides a repository that was last recorded as public. It runs before the row is
-- written with what GitHub says now. One that was private when it was first
-- recorded, or that has no row, is left alone.
UPDATE repos r SET hidden_at = now()
FROM repo_ingests i
WHERE r.owner = $1 AND r.name = $2 AND r.hidden_at IS NULL
  AND i.owner = r.owner AND i.name = r.name AND i.private = false;

-- name: HideReposByInstallation :many
UPDATE repos SET hidden_at = COALESCE(hidden_at, now()) WHERE installation_id = $1 RETURNING id;

-- name: MarkReposNotVisible :exec
-- Records why registered repositories cannot be seen any more.
INSERT INTO repo_ingests AS i (owner, name, installation_id, state, reason, message, visible)
SELECT r.owner, r.name, r.installation_id, 'not_visible', @reason::text, @message::text, false
FROM repos r
WHERE r.id = ANY (@ids::bigint[])
ON CONFLICT (owner, name) DO UPDATE SET
    state      = EXCLUDED.state,
    reason     = EXCLUDED.reason,
    message    = EXCLUDED.message,
    visible    = false,
    updated_at = now();

-- name: ListHiddenRepoIDs :many
SELECT id FROM repos WHERE hidden_at IS NOT NULL ORDER BY id;

-- name: ListTrackedRepos :many
-- Every repository with a docz config that docz-api knows of: the registered
-- ones, the ones a check or an ingest recorded, and those that are both. A
-- registered repository with no row of its own was ingested before rows were
-- kept, or its last one could not be written, and reads as ingested. With an
-- owner and a name, only that one.
SELECT COALESCE(r.id, 0)::bigint                              AS repo_id,
       COALESCE(r.owner, i.owner)::text                       AS owner,
       COALESCE(r.name, i.name)::text                         AS name,
       COALESCE(i.installation_id, r.installation_id)::bigint AS installation_id,
       COALESCE(i.state, 'ingested')::text                    AS state,
       COALESCE(i.reason, '')::text                           AS reason,
       COALESCE(i.message, '')::text                          AS message,
       COALESCE(i.warnings, '[]')::jsonb                      AS warnings,
       (r.id IS NOT NULL)::boolean                            AS registered,
       (r.hidden_at IS NOT NULL)::boolean                     AS hidden,
       COALESCE(i.visible, true)::boolean                     AS visible,
       COALESCE(i.private, false)::boolean                    AS private,
       COALESCE(i.archived, false)::boolean                   AS archived,
       COALESCE(r.access_scopes ? 'public:read', i.public_read, false)::boolean AS public_read,
       (SELECT count(*) FROM documents d WHERE d.repo_id = r.id)::bigint AS doc_count,
       r.last_synced_at                                       AS last_ingested_at,
       i.last_attempt_at,
       i.checked_at,
       i.missing_since,
       i.updated_at
FROM repos r
FULL OUTER JOIN repo_ingests i ON i.owner = r.owner AND i.name = r.name
WHERE (sqlc.narg('owner')::text IS NULL OR COALESCE(r.owner, i.owner) = sqlc.narg('owner')::text)
  AND (sqlc.narg('name')::text IS NULL OR COALESCE(r.name, i.name) = sqlc.narg('name')::text)
ORDER BY 2, 3;

-- name: MarkIngestQueued :one
-- An admin asked for an ingest. One that is waiting or running already says so,
-- and returns no row.
INSERT INTO repo_ingests AS i (owner, name, installation_id, state)
VALUES ($1, $2, $3, 'queued')
ON CONFLICT (owner, name) DO UPDATE SET
    state      = 'queued',
    reason     = '',
    message    = '',
    updated_at = now()
WHERE i.state NOT IN ('queued', 'running')
RETURNING i.updated_at;

-- name: UnmarkIngestQueued :exec
-- Puts back what MarkIngestQueued replaced, unless something was written since.
UPDATE repo_ingests
SET state = @state, reason = @reason, message = @message, updated_at = now()
WHERE owner = @owner AND name = @name AND state = 'queued' AND updated_at = @marked_at;

-- name: LockIngestState :one
SELECT state FROM repo_ingests WHERE owner = $1 AND name = $2 FOR UPDATE;

-- name: DeleteRepoIngest :exec
DELETE FROM repo_ingests WHERE owner = $1 AND name = $2;

-- name: InsertRepoCheck :one
-- Starts a check, or returns no row when one is unfinished: the partial unique
-- index decides, whichever replica asks.
INSERT INTO repo_checks (status, requested_by) VALUES ('running', $1)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: GetUnfinishedCheck :one
SELECT * FROM repo_checks WHERE finished_at IS NULL;

-- name: GetLatestCheck :one
SELECT * FROM repo_checks ORDER BY id DESC LIMIT 1;

-- name: FailInterruptedChecks :exec
-- A check whose process died never ends. The job may run ten minutes, so one
-- this old has nobody working on it.
UPDATE repo_checks
SET status = 'failed', message = 'interrupted', finished_at = now()
WHERE finished_at IS NULL AND started_at < now() - INTERVAL '15 minutes';

-- name: PruneRepoChecks :exec
DELETE FROM repo_checks WHERE id NOT IN (SELECT id FROM repo_checks ORDER BY id DESC LIMIT 20);

-- name: UpdateRepoCheck :exec
UPDATE repo_checks
SET visible = $2, registered = $3, probed = $4, with_config = $5, errors = $6
WHERE id = $1 AND finished_at IS NULL;

-- name: FinishRepoCheck :exec
UPDATE repo_checks
SET status = $2, message = $3, visible = $4, registered = $5, probed = $6, with_config = $7, errors = $8,
    finished_at = now()
WHERE id = $1 AND finished_at IS NULL;

-- name: UpsertCheckedRepo :exec
-- What a check found in a repository docz-api does not serve. In one statement,
-- so nothing that happened since the check began is lost: a repository
-- registered meanwhile is left out, a row written meanwhile is kept, and so is
-- one of an ingest in progress unless it has not moved for an hour. A failed ingest keeps its reason until
-- the config it failed on changes.
INSERT INTO repo_ingests AS i (
    owner, name, installation_id, state, reason, message, warnings,
    private, archived, visible, public_read, config_sha, checked_at
)
SELECT @owner::text, @name::text, @installation_id::bigint, @state::text, @reason::text, @message::text, @warnings::jsonb,
       @private::boolean, @archived::boolean, true, @public_read::boolean, @config_sha::text, now()
WHERE NOT EXISTS (
    SELECT 1 FROM repos r WHERE lower(r.owner) = lower(@owner) AND lower(r.name) = lower(@name)
)
ON CONFLICT (owner, name) DO UPDATE SET
    installation_id = EXCLUDED.installation_id,
    state           = CASE WHEN i.state = 'failed' AND i.config_sha = EXCLUDED.config_sha THEN i.state ELSE EXCLUDED.state END,
    reason          = CASE WHEN i.state = 'failed' AND i.config_sha = EXCLUDED.config_sha THEN i.reason ELSE EXCLUDED.reason END,
    message         = CASE WHEN i.state = 'failed' AND i.config_sha = EXCLUDED.config_sha THEN i.message ELSE EXCLUDED.message END,
    warnings        = EXCLUDED.warnings,
    private         = EXCLUDED.private,
    archived        = EXCLUDED.archived,
    visible         = true,
    public_read     = EXCLUDED.public_read,
    config_sha      = EXCLUDED.config_sha,
    missing_since   = NULL,
    checked_at      = now(),
    updated_at      = now()
WHERE i.updated_at < @check_started::timestamptz
  AND (i.state NOT IN ('queued', 'running') OR i.updated_at < now() - INTERVAL '1 hour');

-- name: DropCheckedRepo :execrows
-- Drops the row of a repository a check found no config in, or could not see,
-- unless it is registered or an ingest is in progress.
DELETE FROM repo_ingests i
WHERE i.owner = @owner AND i.name = @name AND i.updated_at < @check_started::timestamptz
  AND (i.state NOT IN ('queued', 'running') OR i.updated_at < now() - INTERVAL '1 hour')
  AND NOT EXISTS (SELECT 1 FROM repos r WHERE r.owner = i.owner AND r.name = i.name);

-- name: ListVisibilityChanges :many
-- The registered repositories among @ids that are private now and were recorded
-- as public, or the other way round, unless an ingest since the check began
-- knows better.
SELECT r.owner, r.name, r.installation_id
FROM (SELECT unnest(@ids::bigint[]) AS id, unnest(@private::boolean[]) AS private) s
JOIN repos r ON r.id = s.id
JOIN repo_ingests i ON i.owner = r.owner AND i.name = r.name
WHERE i.private <> s.private AND i.updated_at < @check_started::timestamptz
ORDER BY r.owner, r.name;

-- name: MarkReposSeen :exec
-- Registered repositories a check saw. A recorded visibility is kept: the ingest
-- that ListVisibilityChanges leads to has to see what it was. The state of an
-- ingest is the ingest's to write, so only not_visible gives way: to ingested
-- when the repository was still served, and to not_ingested when it was hidden,
-- because it takes an ingest to show it again.
INSERT INTO repo_ingests AS i (
    owner, name, installation_id, state, reason, message, private, archived, visible, checked_at
)
SELECT r.owner, r.name, r.installation_id,
       CASE WHEN r.hidden_at IS NULL THEN 'ingested' ELSE 'not_ingested' END,
       CASE WHEN r.hidden_at IS NULL THEN '' ELSE 'visible_again' END,
       CASE WHEN r.hidden_at IS NULL THEN '' ELSE @hidden_message::text END,
       s.private, s.archived, true, now()
FROM (SELECT unnest(@ids::bigint[]) AS id, unnest(@private::boolean[]) AS private, unnest(@archived::boolean[]) AS archived) s
JOIN repos r ON r.id = s.id
ON CONFLICT (owner, name) DO UPDATE SET
    state         = CASE WHEN i.state = 'not_visible' THEN EXCLUDED.state ELSE i.state END,
    reason        = CASE WHEN i.state = 'not_visible' THEN EXCLUDED.reason ELSE i.reason END,
    message       = CASE WHEN i.state = 'not_visible' THEN EXCLUDED.message ELSE i.message END,
    updated_at    = CASE WHEN i.state = 'not_visible' THEN now() ELSE i.updated_at END,
    private       = COALESCE(i.private, EXCLUDED.private),
    archived      = EXCLUDED.archived,
    visible       = true,
    missing_since = NULL,
    checked_at    = now()
WHERE i.updated_at < @check_started::timestamptz;

-- name: MarkRepoMissing :many
-- A registered repository a check could not see. missing_since is when that
-- first happened, and is set only when this look counts as evidence. No row
-- comes back when an ingest is in progress, which knows better.
INSERT INTO repo_ingests AS i (
    owner, name, installation_id, state, reason, message, visible, missing_since, checked_at
)
SELECT r.owner, r.name, r.installation_id, 'not_visible', 'unreachable', @message::text, false,
       CASE WHEN @evidence::boolean THEN @seen_at::timestamptz END, now()
FROM repos r
WHERE r.id = @id
ON CONFLICT (owner, name) DO UPDATE SET
    state         = 'not_visible',
    reason        = 'unreachable',
    message       = EXCLUDED.message,
    visible       = false,
    missing_since = COALESCE(i.missing_since, EXCLUDED.missing_since),
    checked_at    = now(),
    updated_at    = now()
WHERE i.updated_at < @check_started::timestamptz
  AND (i.state NOT IN ('queued', 'running') OR i.updated_at < now() - INTERVAL '1 hour')
RETURNING missing_since;
