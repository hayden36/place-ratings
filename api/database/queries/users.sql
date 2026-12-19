-- name: GetAllUsers :many
SELECT user_id, username
FROM users
ORDER BY user_id;

-- name: GetUserById :one
SELECT user_id, username
FROM users
WHERE user_id = $1;

-- name: GetUserByUsername :one
SELECT user_id, username, password_hash
FROM users
WHERE username = $1;

-- name: InsertUser :exec
INSERT INTO users (username, password_hash)
VALUES ($1, $2);

-- name: GetUserBySessionId :one
SELECT u.user_id, u.username
FROM users u
         JOIN user_sessions us ON us.user_id = u.user_id
WHERE us.session_id = $1
  AND us.expires_at > NOW();

