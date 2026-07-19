-- name: UpsertMember :one
INSERT INTO members (telegram_id, callsign, callsign_normalized, role,
                     first_name, last_name, username, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
ON CONFLICT (telegram_id) DO UPDATE
SET callsign = $2, callsign_normalized = $3, first_name = $5, last_name = $6,
    username = $7, active = true, deactivated_at = NULL, updated_at = $8
RETURNING *;

-- name: GetMemberByTelegramID :one
SELECT * FROM members WHERE telegram_id = $1;

-- name: GetMemberByCallsign :one
SELECT * FROM members WHERE callsign_normalized = $1;

-- name: ListMembers :many
SELECT * FROM members
WHERE (sqlc.narg('role')::smallint IS NULL OR role = sqlc.narg('role'))
  AND (sqlc.narg('active')::boolean IS NULL OR active = sqlc.narg('active'))
  AND (sqlc.narg('reserved')::boolean IS NULL OR reserved = sqlc.narg('reserved'))
  AND (sqlc.arg('exclude_creator')::boolean = false
       OR telegram_id <> sqlc.arg('creator_id'))
ORDER BY callsign_normalized NULLS LAST, telegram_id;

-- name: SetRole :one
UPDATE members SET role = $2, updated_at = $3
WHERE telegram_id = $1 RETURNING *;

-- name: SetReserved :one
UPDATE members SET reserved = $2, updated_at = $3
WHERE telegram_id = $1 RETURNING *;

-- name: SetCallsign :one
UPDATE members SET callsign = $2, callsign_normalized = $3, updated_at = $4
WHERE telegram_id = $1 AND active RETURNING *;

-- name: UpdateProfile :one
UPDATE members SET first_name = $2, last_name = $3, username = $4, updated_at = $5
WHERE telegram_id = $1 RETURNING *;

-- name: DeactivateMember :one
UPDATE members
SET active = false, callsign = NULL, callsign_normalized = NULL,
    deactivated_at = $2, updated_at = $2
WHERE telegram_id = $1 AND active RETURNING *;

-- name: DeactivateAllMembers :execrows
UPDATE members
SET active = false, callsign = NULL, callsign_normalized = NULL,
    deactivated_at = sqlc.arg('stamped_at'), updated_at = sqlc.arg('stamped_at')
WHERE active AND (sqlc.arg('exclude_creator')::boolean = false
                  OR telegram_id <> sqlc.arg('creator_id'));
