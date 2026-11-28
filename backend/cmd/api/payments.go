package main

import (
	"database/sql"
	"log/slog"

	"riso-clube-checkout/internal/adapters/juntosefaz"
	"riso-clube-checkout/internal/adapters/localpix"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/config"
	"riso-clube-checkout/internal/domain/payments"
)

func newPayments(db *sql.DB, logger *slog.Logger, cfg config.Config) (*payments.Service, error) {
	store := postgres.NewPaymentStore(db, logger)
	if cfg.PaymentMode == "local" {
		return payments.New(store, cfg.PaymentMode, localpix.Create), nil
	}

	client, err := juntosefaz.NewClient(cfg.GatewayToken, logger, nil)
	if err != nil {
		return nil, err
	}
	return payments.New(store, cfg.PaymentMode, client.CreatePayment), nil
}
