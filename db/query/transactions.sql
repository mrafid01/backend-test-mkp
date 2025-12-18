-- name: CreateTransaction :exec
INSERT INTO transactions (
  id, user_id, schedule_id, status, total_price
) VALUES (
  $1, $2, $3, $4, $5
);

-- name: GetTransactionByID :one
SELECT * FROM transactions WHERE id = $1;

-- name: ListTransactionsByUser :many
SELECT * FROM transactions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateTransactionStatus :exec
UPDATE transactions
SET status = $2
WHERE id = $1;

-- name: DeleteTransaction :exec
DELETE FROM transactions WHERE id = $1;
