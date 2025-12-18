-- name: CreateSchedule :exec
INSERT INTO schedules (
  id, movie_id, studio_id, start_time, price
) VALUES (
  $1, $2, $3, $4, $5
);

-- name: GetScheduleByID :one
SELECT * FROM schedules WHERE id = $1;

-- name: ListSchedules :many
SELECT * FROM schedules
WHERE start_time >= NOW()
ORDER BY start_time;

-- name: UpdateSchedule :one
UPDATE schedules
SET 
  movie_id = COALESCE(sqlc.narg(movie_id), movie_id),
  studio_id = COALESCE(sqlc.narg(studio_id), studio_id),
  start_time = COALESCE(sqlc.narg(start_time), start_time),
  price = COALESCE(sqlc.narg(price), price),
  updated_at = COALESCE(sqlc.narg(updated_at), updated_at)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteSchedule :exec
DELETE FROM schedules WHERE id = $1;
