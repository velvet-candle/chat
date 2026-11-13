-- name: CreateConversation :one
INSERT INTO conversations (title) VALUES (@title)
RETURNING id, title, created_at, updated_at;

-- name: GetConversation :one
SELECT id, title, created_at, updated_at FROM conversations WHERE id = @id;

-- name: TouchConversation :exec
UPDATE conversations SET updated_at = now() WHERE id = @id;

-- name: ListConversations :many
SELECT id, title, created_at, updated_at FROM conversations
ORDER BY updated_at DESC
LIMIT @lim OFFSET @off;

-- name: InsertMessage :exec
INSERT INTO messages (conversation_id, role, content, tool_calls, tool_call_id, created_at)
VALUES (@conversation_id, @role, @content, @tool_calls, sqlc.narg(tool_call_id), @created_at);

-- name: ListMessages :many
SELECT role, content, tool_calls, tool_call_id, created_at FROM messages
WHERE conversation_id = @conversation_id
ORDER BY id;
