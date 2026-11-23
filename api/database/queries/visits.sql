-- name: GetAllVisits :many
SELECT visit_id, user_id, rating, content, created_at, visited_at
FROM visits
ORDER BY visited_at DESC;

-- name: GetVisitById :one
SELECT visit_id,
       user_id,
       rating,
       content,
       created_at,
       visited_at,
       (SELECT username FROM users WHERE users.user_id = v.user_id),
       (SELECT CONCAT(p.osm_type, p.osm_id) FROM places p WHERE p.place_id = v.place_id) AS feature_id
FROM visits v
WHERE visit_id = $1;

-- name: GetVisitsByPlaceId :many
SELECT v.visit_id,
       user_id,
       rating,
       content,
       created_at,
       visited_at,
       (SELECT username FROM users WHERE users.user_id = v.user_id),
       (SELECT CONCAT(p.osm_type, p.osm_id) FROM places p WHERE p.place_id = v.place_id) AS feature_id
FROM visits v
WHERE v.place_id = $1;

-- name: InsertVisits :exec
INSERT INTO visits (place_id, user_id, rating, content, created_at, visited_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteVisit :exec
DELETE
FROM visits
WHERE visit_id = $1;