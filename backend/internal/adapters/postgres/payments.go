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
	start = time.Now()
	row, err = s.queries.FindPaymentByKey(ctx, dbsql.FindPaymentByKeyParams{UserID: userID, IdempotencyKey: key})
	logQuery(ctx, s.logger, "find_payment_by_key", start, &err)
	return paymentFromRow(row), false, err
}

func (s *PaymentStore) Finish(ctx context.Context, id string, result payments.GatewayResult) (_ payments.Payment, err error) {
	defer logQuery(ctx, s.logger, "finish_payment", time.Now(), &err)
	row, err := s.queries.FinishPayment(ctx, dbsql.FinishPaymentParams{
		ID: id, Status: result.Status, ProviderID: result.ID, PixCode: result.PixCode,
	})
	return paymentFromRow(row), err
}

func paymentFromRow(row dbsql.Payment) payments.Payment {
	return payments.Payment{
		ID: row.ID, ProductID: row.ProductID, AmountCents: row.AmountCents,
		Scenario: row.Scenario, Source: row.Source, Status: row.Status,
		ProviderID: row.ProviderID, PixCode: row.PixCode, CreatedAt: row.CreatedAt,
	}
}
