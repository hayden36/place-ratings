-- name: GetAllUsers :many
select user_id, username from users order by user_id;

-- name: GetUserById :one
select user_id, username from users where user_id = $1;

-- name: GetUserByUsername :one
select user_id, username, password_hash from users where username = $1;

-- name: InsertUser :exec
insert into users (username, password_hash) values ($1, $2);

-- name: GetUserBySessionId :one
select u.user_id,u.username from users u where u.user_id in (select us.user_id from user_sessions us where us.session_id = $1);
