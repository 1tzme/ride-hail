-- name: CreateRide :one
INSERT INTO rides (ride_number, passenger_id, vehicle_type, status, pickup_coordinate_id, destination_coordinate_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: GetRideByID :one
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE id = $1;

-- name: GetRideByNumber :one
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE ride_number = $1;

-- name: ListRidesByPassenger :many
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE passenger_id = $1
ORDER BY created_at DESC;

-- name: ListRidesByDriver :many
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE driver_id = $1
ORDER BY created_at DESC;

-- name: ListRidesByStatus :many
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE status = $1
ORDER BY priority DESC, created_at ASC
LIMIT $2;

-- name: ListActiveRides :many
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE status IN ('REQUESTED', 'MATCHED', 'EN_ROUTE', 'ARRIVED', 'IN_PROGRESS')
ORDER BY priority DESC, created_at ASC;

-- name: MatchRideWithDriver :one
UPDATE rides
SET driver_id = $2, status = 'MATCHED', matched_at = now(), updated_at = now()
WHERE id = $1 AND driver_id IS NULL
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: UpdateRideStatus :one
UPDATE rides
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: MarkRideArrivedAtPickup :one
UPDATE rides
SET status = 'ARRIVED', arrived_at = now(), updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: StartRide :one
UPDATE rides
SET status = 'IN_PROGRESS', started_at = now(), updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: CompleteRide :one
UPDATE rides
SET status = 'COMPLETED', final_fare = $2, completed_at = now(), updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: CancelRide :one
UPDATE rides
SET status = 'CANCELLED', cancelled_at = now(), cancellation_reason = $2, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: UpdateRideEstimatedFare :one
UPDATE rides
SET estimated_fare = $2, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id;

-- name: DeleteRide :exec
DELETE FROM rides
WHERE id = $1;
