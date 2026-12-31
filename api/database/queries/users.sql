-- name: GetAllUsers :many
SELECT u.user_id, u.username, COALESCE(COUNT(v.*), 0) AS "num_visits"
FROM users u
         LEFT JOIN visits v ON v.user_id = u.user_id
GROUP BY u.username, u.user_id
ORDER BY u.user_id;


-- name: GetUserById :one
SELECT u.user_id,
       u.username,
       COALESCE(ROUND(AVG(v.rating), 2), 0) AS avg_rating, -- COALESCE as sqlc has trouble converting NULL to go types,
       COUNT(v.*) as num_ratings
FROM users u
         -- left join for users that have no visits
         LEFT JOIN visits v ON v.user_id = u.user_id
WHERE u.user_id = $1
GROUP BY u.username, u.user_id;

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
