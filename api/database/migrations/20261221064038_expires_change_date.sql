-- +goose Up
ALTER TABLE places
    ALTER COLUMN expires_at TYPE DATE;

-- +goose Down
ALTER TABLE places
    ALTER COLUMN expires_at TYPE timestamptz;
