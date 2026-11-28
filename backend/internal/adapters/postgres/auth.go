package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"riso-clube-checkout/internal/adapters/postgres/dbsql"
	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/requestlog"
)

// AuthStore persiste usuários e sessões com as consultas geradas pelo sqlc.
type AuthStore struct {
	queries *dbsql.Queries
	logger  *slog.Logger
}

// NewAuthStore usa o mesmo pool SQL da aplicação.
func NewAuthStore(db *sql.DB, logger *slog.Logger) *AuthStore {
	return &AuthStore{queries: dbsql.New(db), logger: logger}
}

func (s *AuthStore) InsertDemoUser(ctx context.Context, email string, salt, hash []byte) (err error) {
	defer logQuery(ctx, s.logger, "insert_demo_user", time.Now(), &err)
	return s.queries.InsertDemoUser(ctx, dbsql.InsertDemoUserParams{
		Email: email, PasswordSalt: salt, PasswordHash: hash,
	})
}

func (s *AuthStore) FindCredentials(ctx context.Context, email string) (_ auth.Credentials, err error) {
	defer logQuery(ctx, s.logger, "find_credentials", time.Now(), &err)
	row, err := s.queries.FindCredentials(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.Credentials{}, auth.ErrUnauthorized
	}
	return auth.Credentials{UserID: row.ID, Salt: row.PasswordSalt, Hash: row.PasswordHash}, err
}

func (s *AuthStore) InsertSession(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time) (err error) {
	defer logQuery(ctx, s.logger, "insert_session", time.Now(), &err)
	return s.queries.InsertSession(ctx, dbsql.InsertSessionParams{
		TokenHash: tokenHash, UserID: userID, ExpiresAt: expiresAt,
	})
}

func (s *AuthStore) FindSessionUser(ctx context.Context, tokenHash []byte) (_ auth.User, err error) {
	defer logQuery(ctx, s.logger, "find_session_user", time.Now(), &err)
	row, err := s.queries.FindSessionUser(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, auth.ErrUnauthorized
	}
	return auth.User{ID: row.ID, Email: row.Email}, err
}

func (s *AuthStore) DeleteSession(ctx context.Context, tokenHash []byte) (err error) {
	defer logQuery(ctx, s.logger, "delete_session", time.Now(), &err)
	return s.queries.DeleteSession(ctx, tokenHash)
}

func logQuery(ctx context.Context, logger *slog.Logger, operation string, start time.Time, err *error) {
	outcome := "ok"
	level := slog.LevelInfo
	switch {
	case errors.Is(*err, auth.ErrUnauthorized), errors.Is(*err, sql.ErrNoRows):
		outcome = "not_found"
	case *err != nil:
		outcome = "error"
		level = slog.LevelError
	}
	logger.Log(ctx, level, "db.query", "operation", operation, "outcome", outcome,
		"duration_ms", time.Since(start).Milliseconds(), "request_id", requestlog.ID(ctx))
}
