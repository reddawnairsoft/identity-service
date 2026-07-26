-- name: BindChat :one
INSERT INTO chats (id, telegram_id, chat_type, title, created_at)
VALUES (1, $1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE
SET telegram_id = $1, chat_type = $2, title = $3, created_at = $4,
    active = true, thread_id = NULL
RETURNING *;

-- name: GetBoundChat :one
SELECT * FROM chats WHERE id = 1 AND active;

-- name: UnbindChat :execrows
UPDATE chats SET active = false WHERE id = 1 AND active;

-- name: SetThread :one
UPDATE chats SET thread_id = $1 WHERE id = 1 AND active RETURNING *;

-- name: ClearThread :one
UPDATE chats SET thread_id = NULL WHERE id = 1 AND active RETURNING *;

-- name: UpdateChatDetails :one
UPDATE chats SET chat_type = $1, title = $2 WHERE id = 1 RETURNING *;
