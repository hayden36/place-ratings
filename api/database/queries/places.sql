-- name: GetAllPlaces :many
SELECT p.feature_id, p.name, p.address, p.lat, p.lon, COALESCE(COUNT(v.*), 0) AS "num_visits"
FROM places p
         LEFT JOIN visits v ON p.place_id = v.place_id
GROUP BY p.feature_id, p.name, p.address, p.lat, p.lon
ORDER BY p.name
LIMIT $1 OFFSET $2;

-- name: GetPlacesSortByNumberOfRatings :many
SELECT p.feature_id, p.name, p.address, p.lat, p.lon, COALESCE(COUNT(v.*), 0) AS "num_visits"
FROM places p
         JOIN visits v ON p.place_id = v.place_id
GROUP BY p.feature_id, p.name, p.address, p.lat, p.lon
ORDER BY "num_visits" DESC
LIMIT $1;


-- name: GetPlaceByFeatureId :one
SELECT p.place_id,
       p.display_name,
       p.name,
       p.feature_id,
       p.address,
       p.lat,
       p.lon,
       p.expires_at,
       COALESCE(ROUND(AVG(v.rating), 2), 0) AS avg_rating -- COALESCE as sqlc has trouble converting NULL to go types,
FROM places p
         LEFT JOIN visits v ON v.place_id = p.place_id
WHERE feature_id = $1
GROUP BY p.place_id, type, name, display_name, address, lon, lat,
         feature_id;

-- name: GetPlaceIdFromFeatureId :one
SELECT place_id
FROM places
WHERE feature_id = $1;

-- name: InsertPlace :one
INSERT INTO places(feature_id, type, name, display_name, address, lon, lat, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (feature_id) DO UPDATE SET type         = excluded.type,
                                       display_name = excluded.display_name,
                                       address      = excluded.address,
                                       lat          = excluded.lat,
                                       lon          = excluded.lon,
                                       expires_at   = NOW() + '7 days'
RETURNING display_name, feature_id, address, lat, lon, name, 0 AS avg_rating;
