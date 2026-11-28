-- name: ReservePayment :one
INSERT INTO payments (id, user_id, idempotency_key, product_id, amount_cents, scenario, source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, idempotency_key) DO NOTHING
RETURNING *;

-- name: FindPaymentByKey :one
SELECT * FROM payments WHERE user_id = $1 AND idempotency_key = $2;

-- name: FinishPayment :one
UPDATE payments
SET status = CASE WHEN status = 'processing' THEN sqlc.arg(result_status)::text ELSE status END,
    provider_id = COALESCE(NULLIF(provider_id, ''), sqlc.arg(result_provider_id)::text),
    pix_code = sqlc.arg(pix_code),
    checkout_url = COALESCE(NULLIF(sqlc.arg(checkout_url)::text, ''), checkout_url)
WHERE id = sqlc.arg(id)
    AND (status = 'processing' OR
         -- A consulta pode ter confirmado o pedido primeiro; nesse caso só complete os dados da criação.
         (source = 'pagsmile' AND provider_id <> ''
          AND (provider_id = sqlc.arg(result_provider_id) OR sqlc.arg(result_provider_id) = '')))
RETURNING *;

-- name: ListPaymentsByUser :many
SELECT * FROM payments
WHERE user_id = $1
ORDER BY created_at DESC, id DESC;

-- name: FindPaymentByUser :one
SELECT * FROM payments WHERE user_id = $1 AND id = $2;

-- name: UpdatePagsmileStatus :one
UPDATE payments
SET status = sqlc.arg(status), provider_id = sqlc.arg(provider_id)
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id) AND source = 'pagsmile'
    AND status IN ('processing', 'unconfirmed', 'pending')
    AND (provider_id = '' OR provider_id = sqlc.arg(provider_id))
RETURNING *;
