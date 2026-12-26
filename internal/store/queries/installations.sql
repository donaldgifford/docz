-- name: UpsertInstallation :exec
INSERT INTO installations (id, account_login, account_type)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE SET
    account_login = EXCLUDED.account_login,
    account_type  = EXCLUDED.account_type,
    updated_at    = now();

-- name: EnsureInstallation :exec
-- Inserts an installation only when it is missing. A push payload names the
-- installation but not its account, so what it can supply must never overwrite
-- what an installation event recorded (INV-0041).
INSERT INTO installations (id, account_login, account_type)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO NOTHING;

-- name: GetInstallation :one
SELECT * FROM installations WHERE id = $1;

-- name: DeleteInstallation :exec
-- Removes an installation; ON DELETE CASCADE on repos wipes every subordinate
-- repo, doc_type, and document. Used to offboard on app uninstall.
DELETE FROM installations WHERE id = $1;
