-- name: StartDriverSession :one
INSERT INTO driver_sessions (driver_id)
VALUES ($1)
RETURNING id, driver_id, started_at, ended_at, total_rides, total_earnings;

-- name: EndDriverSession :one
UPDATE driver_sessions
SET ended_at = now(),
    total_rides = $2,
    total_earnings = $3
WHERE id = $1 AND ended_at IS NULL
RETURNING id, driver_id, started_at, ended_at, total_rides, total_earnings;

-- name: GetActiveDriverSession :one
SELECT id, driver_id, started_at, ended_at, total_rides, total_earnings
FROM driver_sessions
WHERE driver_id = $1 AND ended_at IS NULL
ORDER BY started_at DESC
LIMIT 1;

-- name: UpdateDriverSessionStats :exec
UPDATE driver_sessions
SET total_rides = $2,
    total_earnings = $3
WHERE id = $1 AND ended_at IS NULL;