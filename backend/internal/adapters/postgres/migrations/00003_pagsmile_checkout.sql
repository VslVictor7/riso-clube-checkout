-- +goose Up
ALTER TABLE payments
    DROP CONSTRAINT payments_source_check,
    DROP CONSTRAINT payments_scenario_check,
    ADD CONSTRAINT payments_source_check CHECK (source IN ('local', 'sandbox', 'pagsmile')),
    ADD CONSTRAINT payments_scenario_check CHECK (
        (source = 'pagsmile' AND scenario = '') OR
        (source IN ('local', 'sandbox') AND scenario IN ('pending', 'approved', 'declined', 'failed'))
    ),
    ADD COLUMN checkout_url text NOT NULL DEFAULT '';

-- +goose Down
-- Se já houver pedidos Pagsmile, a restrição anterior impede o rollback sem apagar o histórico.
ALTER TABLE payments
    DROP COLUMN checkout_url,
    DROP CONSTRAINT payments_source_check,
    DROP CONSTRAINT payments_scenario_check,
    ADD CONSTRAINT payments_source_check CHECK (source IN ('local', 'sandbox')),
    ADD CONSTRAINT payments_scenario_check CHECK (scenario IN ('pending', 'approved', 'declined', 'failed'));
