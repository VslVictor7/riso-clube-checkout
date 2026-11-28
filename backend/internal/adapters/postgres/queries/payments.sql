-- name: ReservePayment :one
INSERT INTO payments (id, user_id, idempotency_key, product_id, amount_cents, scenario, source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, idempotency_key) DO NOTHING
RETURNING *;

-- name: FindPaymentByKey :one
SELECT * FROM payments WHERE user_id = $1 AND idempotency_key = $2;

-- name: FinishPayment :one
UPDATE payments
SET status = $2, provider_id = $3, pix_code = $4
WHERE id = $1 AND status = 'processing'
RETURNING *;

-- name: ListPaymentsByUser :many
SELECT * FROM payments
WHERE user_id = $1
ORDER BY created_at DESC, id DESC;

-- name: FindPaymentByUser :one
SELECT * FROM payments WHERE user_id = $1 AND id = $2;
