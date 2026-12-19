-- +goose Up
ALTER TABLE user_sessions
    ALTER COLUMN session_id TYPE CHAR(26);

-- +goose Down
SELECT 'down SQL query';