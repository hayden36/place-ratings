-- name: GetAllPlaces :many
SELECT *
FROM places
ORDER BY place_id;

-- name: GetPlaceByFeatureId :one
SELECT *
FROM places
WHERE osm_type = $1
  AND osm_id = $2
LIMIT 1;

-- name: GetPlaceIdFromFeatureId :one
SELECT place_id
FROM places
WHERE osm_type = $1
  AND osm_id = $2;

-- name: InsertPlace :one
INSERT INTO places(osm_type, osm_id, type, name, display_name, address, lon, lat, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;