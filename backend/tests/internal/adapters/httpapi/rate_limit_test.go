package httpapi_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"riso-clube-checkout/internal/adapters/httpapi"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/domain/payments"
)

func TestAPIRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const proxy = "192.0.2.10"
		const firstIP = "198.51.100.10"
		const secondIP = "198.51.100.11"
		logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
		handler := httpapi.New(logger, func(context.Context) error { return nil }, auth.New(nil),
			"http://localhost:8080", payments.New(nil, "local", nil, nil), netip.MustParseAddr(proxy))
		send := func(method, path, peer, client string, want int) *httptest.ResponseRecorder {
			t.Helper()
			req := httptest.NewRequest(method, path, strings.NewReader("{"))
			req.RemoteAddr = peer + ":1234"
			req.Header.Set("CF-Connecting-IP", client)
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != want {
				t.Fatalf("%s %s: HTTP %d; esperado %d", method, path, res.Code, want)
			}
			return res
		}

		paths := [...]string{"/api/v1/products", "/api/v1/payments/config"}
		for i := range 30 {
			send("GET", paths[i%len(paths)], proxy, firstIP, 200)
		}
		blocked := send("GET", paths[0], proxy, firstIP, 429)
		if headers := blocked.Header(); headers.Get("Retry-After") != "1" ||
			headers.Get("Cache-Control") != "no-store" || headers.Get("X-Request-ID") == "" ||
			!strings.HasPrefix(headers.Get("Content-Type"), "application/problem+json") {
			t.Errorf("headers de rate limit inesperados: %v", headers)
		}
		send("GET", paths[0], proxy, secondIP, 200)
		send("GET", "/health", proxy, firstIP, 200)
		send("GET", "/docs", proxy, firstIP, 200)
		spec := send("GET", "/openapi.json", proxy, firstIP, 200)
		if !strings.Contains(spec.Body.String(), `"Retry-After"`) {
			t.Error("o OpenAPI deve documentar o cabeçalho Retry-After")
		}
		time.Sleep(500 * time.Millisecond)
		send("GET", paths[1], proxy, firstIP, 200)

		const directPeer = "192.0.2.20"
		for i := range 30 {
			send("GET", paths[0], directPeer, fmt.Sprintf("203.0.113.%d", i+1), 200)
		}
		send("GET", paths[0], directPeer, secondIP, 429)

		for i := range 5 {
			send("POST", "/api/v1/auth/session", proxy, secondIP, 400)
			send("POST", fmt.Sprintf("/api/v1/payments/%d/refresh", i), proxy, secondIP, 401)
		}
		login := send("POST", "/api/v1/auth/session", proxy, secondIP, 429)
		refresh := send("POST", "/api/v1/payments/another/refresh", proxy, secondIP, 429)
		if login.Header().Get("Retry-After") != "10" || refresh.Header().Get("Retry-After") != "5" {
			t.Error("login e atualização devem informar a espera da própria cota")
		}
		send("GET", paths[0], proxy, secondIP, 200)
	})
}

func TestPaymentCreationRateLimitStopsGateway(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	db := newPostgresTestDB(t, ctx)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	sessions := auth.New(postgres.NewAuthStore(db, logger))
	const (
		email    = "rate-limit@example.invalid"
		password = "test-only-password"
	)
	if err := sessions.ProvisionDemo(ctx, email, password); err != nil {
		t.Fatal(err)
	}
	_, token, err := sessions.Login(ctx, email, password)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	checkout := payments.New(postgres.NewPaymentStore(db, logger), payments.SourcePagsmile,
		func(_ context.Context, _, _ int64, ref, _ string) (payments.GatewayResult, error) {
			calls++
			return payments.GatewayResult{ID: "trade-" + ref, Status: payments.Pending}, nil
		}, nil)
	handler := httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", checkout, netip.Addr{})

	for i := range 5 {
		req := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/payments", strings.NewReader(`{"productId":"ruido-de-papel"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", fmt.Sprintf("pedido-%d", i))
		req.AddCookie(&http.Cookie{Name: "riso_session", Value: token})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		want := http.StatusCreated
		if i == 4 {
			want = http.StatusTooManyRequests
		}
		if res.Code != want {
			t.Fatalf("pedido %d: HTTP %d; esperado %d", i+1, res.Code, want)
		}
	}
	if calls != 4 {
		t.Fatalf("o gateway simulado recebeu %d chamadas; esperado 4", calls)
	}
}
