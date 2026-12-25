-- +goose Up
SELECT 'up SQL query';

ALTER TABLE places
    ADD COLUMN feature_id TEXT GENERATED ALWAYS AS ( osm_type::TEXT || osm_id::TEXT ) STORED NOT NULL;

-- +goose Down
SELECT 'down SQL query';
ALTER TABLE places
    DROP COLUMN feature_id;