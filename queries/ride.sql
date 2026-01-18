-- name: CreateRide :one
insert into rides (
    ride_number,
    passenger_id,
    vehicle_type,
    status,
    estimated_fare,
    pickup_coordinate_id,
    destination_coordinate_id,
    estimated_distance_km,
    estimated_duration_minutes
) values (
    $1,
    $2,
    $3,
    'REQUESTED',
    $4,
    $5,
    $6,
    $7,
    $8
)
returning 
id,
    ride_number,
    passenger_id,
    status,
    estimated_fare,
    estimated_distance_km,
    estimated_duration_minutes;

-- name: CreateCoordinate :one
insert into coordinates (
    entity_id,
    entity_type,
    address,
    latitude,
    longitude,
    is_current
) values (
    $1, $2, $3, $4, $5, false
)
returning *;


-- name: CreateRideEvent :exec
insert into ride_events (
    ride_id,
    event_type,
    event_data
) values (
    $1, $2, $3
);

-- name: GetRideByID :one
select
    id,
    ride_number,
    passenger_id,
    driver_id,
    vehicle_type,
    status,
    estimated_fare,
    estimated_distance_km,
    estimated_duration_minutes,
    created_at,
    updated_at
from rides
where id = $1
limit 1;

-- name: CancelRide :one
update rides
set
    status = 'CANCELLED',
    cancellation_reason = $2,
    cancelled_at = now(),
    updated_at = now()
where id = $1
  and status != 'COMPLETED'
  and status != 'CANCELLED'
returning
    id,
    ride_number,
    passenger_id,
    vehicle_type,
    status,
    estimated_fare,
    estimated_distance_km,
    estimated_duration_minutes,
    cancelled_at,
    updated_at;


-- name: CancelRidesByTimeout :exec
UPDATE rides
SET
    status = 'CANCELLED',
    cancellation_reason = 'TIMEOUT',
    cancelled_at = NOW(),
    updated_at = NOW()
WHERE status = 'REQUESTED'
  AND created_at < NOW() - INTERVAL '2 minutes';

-- name: IncrementRideCounter :one
INSERT INTO ride_counters (day, counter)
VALUES (@date::date, 1)
ON CONFLICT (day) DO UPDATE
  SET counter = ride_counters.counter + 1
RETURNING day,counter;

-- name: UpdateRideDriver :exec
UPDATE rides
SET
    driver_id = $2,
    status = $3,
    matched_at = CASE WHEN $3 = 'MATCHED' THEN now() ELSE matched_at END,
    updated_at = now()
WHERE id = $1;
