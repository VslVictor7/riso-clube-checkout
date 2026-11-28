package main

import (
	"database/sql"
	"log/slog"

	"riso-clube-checkout/internal/adapters/localpix"
	"riso-clube-checkout/internal/adapters/pagsmile"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/config"
	"riso-clube-checkout/internal/domain/payments"
)

func newPayments(db *sql.DB, logger *slog.Logger, cfg config.Config) *payments.Service {
	store := postgres.NewPaymentStore(db, logger)
	if cfg.PaymentMode == "local" {
		return payments.New(store, cfg.PaymentMode, localpix.Create, nil)
	}

	client := pagsmile.NewClient(cfg.PagsmileAppID, cfg.PagsmileSecurityKey, cfg.PagsmileNotifyURL, logger, nil)
	return payments.New(store, payments.SourcePagsmile, client.Create, client.Query)
}
