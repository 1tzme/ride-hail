-- name: CreateCoordinate :one
INSERT INTO coordinates (entity_id, entity_type, address, latitude, longitude, fare_amount, distance_km, duration_minutes)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, created_at, updated_at, entity_id, entity_type, address, latitude, longitude, fare_amount, distance_km, duration_minutes, is_current;

-- name: GetCoordinateByID :one
SELECT id, created_at, updated_at, entity_id, entity_type, address, latitude, longitude, fare_amount, distance_km, duration_minutes, is_current
FROM coordinates
WHERE id = $1;

-- name: GetCurrentLocationByEntity :one
SELECT id, created_at, updated_at, entity_id, entity_type, address, latitude, longitude, fare_amount, distance_km, duration_minutes, is_current
FROM coordinates
WHERE entity_id = $1 AND entity_type = $2 AND is_current = true;

-- name: ListLocationHistoryByEntity :many
SELECT id, created_at, updated_at, entity_id, entity_type, address, latitude, longitude, fare_amount, distance_km, duration_minutes, is_current
FROM coordinates
WHERE entity_id = $1 AND entity_type = $2
ORDER BY created_at DESC;

-- name: UpdateCurrentLocationFlag :exec
UPDATE coordinates
SET is_current = false
WHERE entity_id = $1 AND entity_type = $2 AND is_current = true;

-- name: MarkCoordinateAsCurrent :exec
UPDATE coordinates
SET is_current = true
WHERE id = $1;

-- name: UpdateCoordinate :one
UPDATE coordinates
SET address = $2, latitude = $3, longitude = $4, fare_amount = $5, distance_km = $6, duration_minutes = $7, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, entity_id, entity_type, address, latitude, longitude, fare_amount, distance_km, duration_minutes, is_current;

-- name: DeleteCoordinate :exec
DELETE FROM coordinates
WHERE id = $1;
