-- name: ListRoles :many
SELECT value
FROM "roles"
ORDER BY value;

-- name: ListUserStatuses :many
SELECT value
FROM "user_status"
ORDER BY value;

-- name: ListRideStatuses :many
SELECT value
FROM "ride_status"
ORDER BY value;

-- name: ListVehicleTypes :many
SELECT value
FROM "vehicle_type"
ORDER BY value;

-- name: ListRideEventTypes :many
SELECT value
FROM "ride_event_type"
ORDER BY value;
