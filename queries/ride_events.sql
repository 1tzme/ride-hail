-- name: CreateRideEvent :one
INSERT INTO ride_events (ride_id, event_type, event_data)
VALUES ($1, $2, $3)
RETURNING id, created_at, ride_id, event_type, event_data;

-- name: GetRideEventByID :one
SELECT id, created_at, ride_id, event_type, event_data
FROM ride_events
WHERE id = $1;

-- name: ListRideEventsByRideID :many
SELECT id, created_at, ride_id, event_type, event_data
FROM ride_events
WHERE ride_id = $1
ORDER BY created_at ASC;

-- name: ListRideEventsByType :many
SELECT id, created_at, ride_id, event_type, event_data
FROM ride_events
WHERE event_type = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: ListRecentRideEvents :many
SELECT id, created_at, ride_id, event_type, event_data
FROM ride_events
WHERE created_at > $1
ORDER BY created_at DESC;

-- name: DeleteRideEvent :exec
DELETE FROM ride_events
WHERE id = $1;

-- name: DeleteRideEventsByRide :exec
DELETE FROM ride_events
WHERE ride_id = $1;
