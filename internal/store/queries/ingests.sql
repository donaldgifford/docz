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
-- kept, or its last one could not be written, and reads as ingested.
SELECT COALESCE(r.owner, i.owner)::text                       AS owner,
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
ORDER BY 1, 2;
