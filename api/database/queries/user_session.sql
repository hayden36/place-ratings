-- name: InsertUserSession :exec
insert into user_sessions(session_id, user_id, user_agent, expires_at) VALUES ($1, $2, $3, $4);