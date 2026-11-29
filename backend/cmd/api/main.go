package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/stdlib"

	"riso-clube-checkout/internal/adapters/httpapi"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/config"
	"riso-clube-checkout/internal/domain/auth"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("server.failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db := stdlib.OpenDB(*cfg.Database)
	defer db.Close()

	authService := auth.New(postgres.NewAuthStore(db, logger))
	paymentService := newPayments(db, logger, cfg)
	if err := prepareDatabase(ctx, db, authService, cfg); err != nil {
		return err
	}

	handler := httpapi.New(logger, db.PingContext, authService, cfg.PublicOrigin, paymentService, cfg.TrustedProxyIP)
	if cfg.FrontendDir != "" {
		dist, err := os.OpenRoot(cfg.FrontendDir)
		if err != nil {
			return errors.New("não foi possível abrir FRONTEND_DIR")
		}
		defer dist.Close()
		handler = httpapi.WithStorefront(handler, dist.FS())
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	logger.Info("server.starting", "addr", server.Addr)

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func prepareDatabase(ctx context.Context, db *sql.DB, sessions *auth.Service, cfg config.Config) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := postgres.Migrate(ctx, db); err != nil {
		return errors.New("não foi possível aplicar as migrações do PostgreSQL")
	}
	if cfg.DemoEmail != "" {
		if err := sessions.ProvisionDemo(ctx, cfg.DemoEmail, cfg.DemoPassword); err != nil {
			if errors.Is(err, auth.ErrInvalidInput) {
				return errors.New("DEMO_EMAIL inválido ou DEMO_PASSWORD fora do intervalo de 12 a 128 bytes")
			}
			return errors.New("não foi possível provisionar a conta demo")
		}
	}
	return nil
}
