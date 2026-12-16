-- name: GetVisits :many
SELECT v.visit_id,
       v.user_id,
       v.rating,
       v.content,
       v.created_at,
       v.visited_at,
       v.place_id,
       u.username,
       p.name
FROM visits v
         JOIN users u ON u.user_id = v.user_id
         JOIN places p ON v.place_id = p.place_id
ORDER BY v.visited_at
LIMIT sqlc.arg('limit')::INT OFFSET sqlc.arg('offset')::INT;

-- name: GetVisitByVisitId :one
SELECT v.visit_id,
       v.user_id,
       v.rating,
       v.content,
       v.created_at,
       v.visited_at,
       u.username,
       CONCAT(p.osm_type, p.osm_id) AS feature_id,
       p.name,
       v.place_id
FROM visits v
         JOIN places p ON v.place_id = p.place_id
         JOIN users u ON v.user_id = u.user_id
WHERE v.visit_id = $1;

-- name: GetVisitsByPlaceId :many
SELECT v.visit_id,
       v.user_id,
       v.rating,
       v.content,
       v.created_at,
       v.visited_at,
       (SELECT username FROM users WHERE users.user_id = v.user_id),
       CONCAT(p.osm_type, p.osm_id) AS feature_id,
       v.place_id
FROM visits v
         JOIN places p ON v.place_id = p.place_id
WHERE v.place_id = $1;

-- name: InsertVisit :exec
INSERT INTO visits (place_id, user_id, rating, content, created_at, visited_at)
VALUES ((SELECT place_id FROM places WHERE feature_id = $1), $2, $3, $4, $5, $6);

-- name: DeleteVisit :exec
DELETE
FROM visits
WHERE visit_id = $1;

-- name: GetVisitsByUserId :many
SELECT v.visit_id,
       v.place_id,
       v.user_id,
       v.rating,
       v.content,
       v.created_at,
       v.visited_at,
       p.feature_id,
       p.name
FROM visits v
         JOIN places p ON v.place_id = p.place_id
WHERE v.user_id = $1
ORDER BY v.visit_id DESC;