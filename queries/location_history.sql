-- name: CreateLocationHistory :one
INSERT INTO location_history (driver_id, latitude, longitude, accuracy_meters, speed_kmh, heading_degrees, recorded_at, ride_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, coordinate_id, driver_id, latitude, longitude, accuracy_meters, speed_kmh, heading_degrees, recorded_at, ride_id;

-- name: GetDriverLastLocation :one
SELECT id, coordinate_id, driver_id, latitude, longitude, accuracy_meters, speed_kmh, heading_degrees, recorded_at, ride_id
FROM location_history
WHERE driver_id = $1
ORDER BY recorded_at DESC
LIMIT 1;