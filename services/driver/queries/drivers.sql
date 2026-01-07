-- name: GetDriverByID :one
SELECT 
    u.id, u.created_at, u.updated_at, u.email, u.role, u.status as user_status, u.password_hash, u.attrs,
    d.license_number, d.vehicle_type, d.vehicle_attrs, d.rating, d.total_rides, d.total_earnings, d.status as driver_status, d.is_verified
FROM users u
LEFT JOIN drivers d ON u.id = d.id
WHERE u.id = $1 AND u.role = 'DRIVER';

-- name: CreateDriver :one
INSERT INTO drivers (id, license_number, vehicle_type, vehicle_attrs, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified;

-- name: GetDriverDetails :one
SELECT id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified
FROM drivers
WHERE id = $1;

-- name: UpdateDriverStatus :one
UPDATE drivers
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified;

-- name: UpdateDriverRating :one
UPDATE drivers
SET rating = $2, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified;

-- name: IncrementDriverStats :one
UPDATE drivers
SET total_rides = total_rides + 1,
    total_earnings = total_earnings + $2,
    updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified;

-- name: SetDriverVerified :one
UPDATE drivers
SET is_verified = $2, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified;

-- name: UpdateDriverVehicle :one
UPDATE drivers
SET vehicle_type = $2,
    vehicle_attrs = $3,
    updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, license_number, vehicle_type, vehicle_attrs, rating, total_rides, total_earnings, status, is_verified;

-- name: ListAvailableDrivers :many
SELECT 
    u.id, u.created_at, u.updated_at, u.email, u.role, u.status as user_status, u.password_hash, u.attrs,
    d.license_number, d.vehicle_type, d.vehicle_attrs, d.rating, d.total_rides, d.total_earnings, d.status as driver_status, d.is_verified
FROM users u
JOIN drivers d ON u.id = d.id
WHERE u.role = 'DRIVER' 
  AND u.status = 'ACTIVE' 
  AND d.status = 'AVAILABLE'
  AND d.is_verified = true
ORDER BY d.rating DESC, u.created_at DESC;

-- name: GetDriverCurrentRide :one
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE driver_id = $1 AND status IN ('MATCHED', 'EN_ROUTE', 'ARRIVED', 'IN_PROGRESS')
ORDER BY created_at DESC
LIMIT 1;

-- name: ListNearbyDrivers :many
SELECT 
    u.id, u.created_at, u.updated_at, u.email, u.role, u.status as user_status, u.password_hash, u.attrs,
    d.license_number, d.vehicle_type, d.vehicle_attrs, d.rating, d.total_rides, d.total_earnings, d.status as driver_status, d.is_verified,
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
    ) ASC
LIMIT $4;