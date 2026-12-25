-- name: InsertUserSession :exec
INSERT INTO user_sessions(session_id, user_id, user_agent, expires_at)
VALUES ($1, $2, $3, $4);

-- name: DeleteUserSession :exec
DELETE
FROM user_sessions
WHERE session_id = $1
  AND user_id = $2;