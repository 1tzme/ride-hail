-- name: GetSystemStats :one
SELECT 
    (SELECT COUNT(*) FROM users WHERE role = 'PASSENGER') as total_passengers,
    (SELECT COUNT(*) FROM users WHERE role = 'DRIVER') as total_drivers,
    (SELECT COUNT(*) FROM drivers WHERE status IN ('AVAILABLE', 'BUSY', 'EN_ROUTE')) as online_drivers,
    (SELECT COUNT(*) FROM drivers WHERE status = 'BUSY') as busy_drivers;

-- name: GetRideStats :one
SELECT 
    COUNT(*) as total_rides,
    COUNT(*) FILTER (WHERE status = 'REQUESTED') as requested_rides,
    COUNT(*) FILTER (WHERE status = 'MATCHED') as matched_rides,
    COUNT(*) FILTER (WHERE status = 'EN_ROUTE') as en_route_rides,
    COUNT(*) FILTER (WHERE status = 'ARRIVED') as arrived_rides,
    COUNT(*) FILTER (WHERE status = 'IN_PROGRESS') as in_progress_rides,
    COUNT(*) FILTER (WHERE status = 'COMPLETED') as completed_rides,
    COUNT(*) FILTER (WHERE status = 'CANCELLED') as cancelled_rides,
    COALESCE(SUM(final_fare) FILTER (WHERE status = 'COMPLETED'), 0) as total_revenue,
    COALESCE(AVG(final_fare) FILTER (WHERE status = 'COMPLETED'), 0) as avg_fare
FROM rides;

-- name: ListAllActiveRides :many
SELECT id, created_at, updated_at, ride_number, passenger_id, driver_id, vehicle_type, status, priority, requested_at, matched_at, arrived_at, started_at, completed_at, cancelled_at, cancellation_reason, estimated_fare, final_fare, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE status IN ('REQUESTED', 'MATCHED', 'EN_ROUTE', 'ARRIVED', 'IN_PROGRESS')
ORDER BY created_at DESC;

-- name: GetRideWithDetails :one
SELECT 
    r.id,
    r.created_at,
    r.updated_at,
    r.ride_number,
    r.passenger_id,
    r.driver_id,
    r.vehicle_type,
    r.status,
    r.priority,
    r.requested_at,
    r.matched_at,
    r.arrived_at,
    r.started_at,
    r.completed_at,
    r.cancelled_at,
    r.cancellation_reason,
    r.estimated_fare,
    r.final_fare,
    r.pickup_coordinate_id,
    r.destination_coordinate_id,
    p.email as passenger_email,
    d.email as driver_email,
    pc.address as pickup_address,
    pc.latitude as pickup_latitude,
    pc.longitude as pickup_longitude,
    dc.address as destination_address,
    dc.latitude as destination_latitude,
    dc.longitude as destination_longitude
FROM rides r
LEFT JOIN users p ON r.passenger_id = p.id
LEFT JOIN users d ON r.driver_id = d.id
LEFT JOIN coordinates pc ON r.pickup_coordinate_id = pc.id
LEFT JOIN coordinates dc ON r.destination_coordinate_id = dc.id
WHERE r.id = $1;