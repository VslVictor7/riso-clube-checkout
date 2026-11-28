package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"riso-clube-checkout/internal/adapters/postgres/dbsql"
	"riso-clube-checkout/internal/domain/payments"
)

// PaymentStore usa o PostgreSQL para arbitrar tentativas concorrentes.
type PaymentStore struct {
	queries *dbsql.Queries
	logger  *slog.Logger
}

func NewPaymentStore(db *sql.DB, logger *slog.Logger) *PaymentStore {
	return &PaymentStore{queries: dbsql.New(db), logger: logger}
}

func (s *PaymentStore) Reserve(ctx context.Context, userID int64, key string, p payments.Payment) (payments.Payment, bool, error) {
	start := time.Now()
	row, err := s.queries.ReservePayment(ctx, dbsql.ReservePaymentParams{
		ID: p.ID, UserID: userID, IdempotencyKey: key, ProductID: p.ProductID,
		AmountCents: p.AmountCents, Scenario: p.Scenario, Source: p.Source,
	})
	logQuery(ctx, s.logger, "reserve_payment", start, &err)
	if !errors.Is(err, sql.ErrNoRows) {
		return paymentFromRow(row), err == nil, err
	}

	// A restrição única aguarda a transação concorrente. Outra consulta enxerga o registro confirmado.
	saved, err := s.FindByKey(ctx, userID, key)
	return saved, false, err
}

func (s *PaymentStore) FindByKey(ctx context.Context, userID int64, key string) (payments.Payment, error) {
	start := time.Now()
	row, err := s.queries.FindPaymentByKey(ctx, dbsql.FindPaymentByKeyParams{UserID: userID, IdempotencyKey: key})
	logQuery(ctx, s.logger, "find_payment_by_key", start, &err)
	if errors.Is(err, sql.ErrNoRows) {
		return payments.Payment{}, payments.ErrNotFound
	}
	return paymentFromRow(row), err
}

func (s *PaymentStore) Finish(ctx context.Context, id string, result payments.GatewayResult) (_ payments.Payment, err error) {
	defer logQuery(ctx, s.logger, "finish_payment", time.Now(), &err)
	row, err := s.queries.FinishPayment(ctx, dbsql.FinishPaymentParams{
		ID: id, ResultStatus: result.Status, ResultProviderID: result.ID,
		PixCode: result.PixCode, CheckoutUrl: result.CheckoutURL,
	})
	return paymentFromRow(row), err
}

func (s *PaymentStore) ListByUser(ctx context.Context, userID int64) (_ []payments.Payment, err error) {
	defer logQuery(ctx, s.logger, "list_payments_by_user", time.Now(), &err)
	// ponytail: histórico completo para a demo; paginar quando o volume por conta crescer.
	rows, err := s.queries.ListPaymentsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	history := make([]payments.Payment, len(rows))
	for i, row := range rows {
		history[i] = paymentFromRow(row)
	}
	return history, nil
}

func (s *PaymentStore) FindByUser(ctx context.Context, userID int64, id string) (payments.Payment, error) {
	start := time.Now()
	row, err := s.queries.FindPaymentByUser(ctx, dbsql.FindPaymentByUserParams{UserID: userID, ID: id})
	logQuery(ctx, s.logger, "find_payment_by_user", start, &err)
	if errors.Is(err, sql.ErrNoRows) {
		return payments.Payment{}, payments.ErrNotFound
	}
	return paymentFromRow(row), err
}

func (s *PaymentStore) ApplyStatus(ctx context.Context, userID int64, id string, result payments.GatewayStatus) (payments.Payment, error) {
	start := time.Now()
	row, err := s.queries.UpdatePagsmileStatus(ctx, dbsql.UpdatePagsmileStatusParams{
		UserID: userID, ID: id, Status: result.Status, ProviderID: result.ID,
	})
	logQuery(ctx, s.logger, "update_pagsmile_status", start, &err)
	if errors.Is(err, sql.ErrNoRows) {
		// O UPDATE preserva estados finais e vínculos que outra requisição gravou primeiro.
		return s.FindByUser(ctx, userID, id)
	}
	return paymentFromRow(row), err
}

func paymentFromRow(row dbsql.Payment) payments.Payment {
	return payments.Payment{
		ID: row.ID, ProductID: row.ProductID, AmountCents: row.AmountCents,
		Scenario: row.Scenario, Source: row.Source, Status: row.Status,
		ProviderID: row.ProviderID, PixCode: row.PixCode, CheckoutURL: row.CheckoutUrl, CreatedAt: row.CreatedAt,
	}
}
