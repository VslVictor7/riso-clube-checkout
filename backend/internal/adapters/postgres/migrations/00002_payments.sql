-- +goose Up
CREATE TABLE payments (
    id text PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id),
    idempotency_key text NOT NULL,
    product_id text NOT NULL,
    amount_cents bigint NOT NULL CHECK (amount_cents > 0),
    scenario text NOT NULL CHECK (scenario IN ('pending', 'approved', 'declined', 'failed')),
    source text NOT NULL CHECK (source IN ('local', 'sandbox')),
    status text NOT NULL DEFAULT 'processing'
        CHECK (status IN ('processing', 'unconfirmed', 'pending', 'approved', 'declined', 'failed')),
    provider_id text NOT NULL DEFAULT '',
    pix_code text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, idempotency_key)
);

-- +goose Down
DROP TABLE payments;
