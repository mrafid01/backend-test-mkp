-- name: CreateMovie :exec
INSERT INTO movies (
  id, title, duration_minutes
) VALUES (
  $1, $2, $3
);

-- name: ListMovies :many
SELECT * FROM movies ORDER BY created_at DESC;
