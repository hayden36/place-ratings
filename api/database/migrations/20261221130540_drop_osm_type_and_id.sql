-- +goose Up
ALTER TABLE places
    ALTER COLUMN feature_id DROP EXPRESSION;
ALTER TABLE places
    ALTER COLUMN feature_id TYPE VARCHAR(100),
    ALTER COLUMN feature_id SET NOT NULL,
    ADD CONSTRAINT places_id_unique_feature_id UNIQUE (feature_id);

UPDATE places
SET feature_id = (osm_type::TEXT || osm_id::TEXT);

ALTER TABLE places
    DROP COLUMN osm_type;
ALTER TABLE places
    DROP COLUMN osm_id;

CREATE INDEX ON places (feature_id);

SELECT *
FROM places;
