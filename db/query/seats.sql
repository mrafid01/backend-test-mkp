-- name: ListSeatsByStudio :many
SELECT * FROM seats
WHERE studio_id = $1
ORDER BY seat_code;
