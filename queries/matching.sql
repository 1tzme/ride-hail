-- name: FindAvailableDriversForRide :many
SELECT 
    u.id,
    u.email,
    u.attrs,
    d.license_number,
    d.vehicle_type,
    d.vehicle_attrs,
    d.rating,
    d.total_rides,
    d.total_earnings,
    d.status as driver_status,
    d.is_verified,
    (SELECT location_history.latitude FROM location_history WHERE location_history.driver_id = u.id ORDER BY location_history.recorded_at DESC LIMIT 1) as driver_latitude,
    (SELECT location_history.longitude FROM location_history WHERE location_history.driver_id = u.id ORDER BY location_history.recorded_at DESC LIMIT 1) as driver_longitude,
    SQRT(
        POWER((SELECT location_history.latitude FROM location_history WHERE location_history.driver_id = u.id ORDER BY location_history.recorded_at DESC LIMIT 1) - $2, 2) + 
        POWER((SELECT location_history.longitude FROM location_history WHERE location_history.driver_id = u.id ORDER BY location_history.recorded_at DESC LIMIT 1) - $3, 2)
    ) as distance
FROM users u
JOIN drivers d ON u.id = d.id
WHERE u.role = 'DRIVER' 
  AND u.status = 'ACTIVE'
  AND d.status = 'AVAILABLE'
  AND d.vehicle_type = $1
  AND d.is_verified = true
ORDER BY SQRT(
        POWER((SELECT location_history.latitude FROM location_history WHERE location_history.driver_id = u.id ORDER BY location_history.recorded_at DESC LIMIT 1) - $2, 2) + 
        POWER((SELECT location_history.longitude FROM location_history WHERE location_history.driver_id = u.id ORDER BY location_history.recorded_at DESC LIMIT 1) - $3, 2)
    ) ASC, d.rating DESC
LIMIT $4;

-- name: GetPendingRideRequests :many
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE status = 'REQUESTED' AND driver_id IS NULL
ORDER BY priority DESC, requested_at ASC;

-- name: AssignDriverToRide :one
UPDATE rides
SET 
    driver_id = $2, 
    status = 'MATCHED', 
    matched_at = now(), 
    updated_at = now()
WHERE id = $1 
  AND status = 'REQUESTED' 
  AND driver_id IS NULL
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;