-- name: CreateTicket :exec
INSERT INTO tickets (
  id, transaction_id, seat_id, schedule_id
) VALUES (
  $1, $2, $3, $4
);

-- name: ListBookedSeats :many
SELECT seat_id
FROM tickets
WHERE schedule_id = $1;

-- name: ListTicketsByTransaction :many
SELECT * FROM tickets
WHERE transaction_id = $1;
