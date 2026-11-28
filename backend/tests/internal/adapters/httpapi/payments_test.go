package httpapi_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"riso-clube-checkout/internal/adapters/httpapi"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/domain/payments"
)

func TestPaymentsWithPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("defina TEST_POSTGRES_DSN para executar o teste com PostgreSQL")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("TEST_POSTGRES_DSN inválido")
	}
	admin := stdlib.OpenDB(*cfg)
	defer admin.Close()
	schema := pgx.Identifier{"payment_test_" + strings.ToLower(rand.Text())}.Sanitize()
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	cfg.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*cfg)
	defer db.Close()
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	sessions := auth.New(postgres.NewAuthStore(db, logger))
	const password = "test-only-password"
	tokens := make([]string, 0, 2)
	for _, email := range []string{"one@example.com", "two@example.com"} {
		if err := sessions.ProvisionDemo(ctx, email, password); err != nil {
			t.Fatal(err)
		}
		_, token, err := sessions.Login(ctx, email, password)
		if err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, token)
	}

	var calls atomic.Int32
	started := make(chan struct{})
	resume := make(chan struct{})
	checkout := payments.New(postgres.NewPaymentStore(db, logger), "local",
		func(ctx context.Context, cents int64, ref, scenario string) (payments.GatewayResult, error) {
			if cents != 3990 || ref == "" {
				t.Error("o provedor deve receber o preço do catálogo e a referência local")
			}
			if calls.Add(1) == 1 {
				close(started)
				select {
				case <-resume:
				case <-ctx.Done():
					return payments.GatewayResult{}, ctx.Err()
				}
			}
			if scenario == "failed" {
				return payments.GatewayResult{}, context.DeadlineExceeded
			}
			if scenario == "pending" {
				return payments.GatewayResult{}, errors.New("resposta inválida no teste")
			}
			return payments.GatewayResult{ID: "local-" + ref, Status: scenario, PixCode: "não pagável"}, nil
		})
	handler := httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", checkout)
	respond := func(req *http.Request, token string) *httptest.ResponseRecorder {
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "riso_session", Value: token})
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	send := func(token, key, scenario string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/payments",
			strings.NewReader(`{"productId":"ruido-de-papel","scenario":"`+scenario+`"}`))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		return respond(req, token)
	}
	get := func(token, path string) *httptest.ResponseRecorder {
		return respond(httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil), token)
	}
	expectPayment := func(res *httptest.ResponseRecorder, code int, status string) httpapi.Payment {
		t.Helper()
		var p httpapi.Payment
		if res.Code != code {
			t.Errorf("HTTP %d; esperado %d: %s", res.Code, code, res.Body)
		} else if status != "" {
			if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || p.Status != status || p.AmountCents != 3990 || p.Source != "local" {
				t.Errorf("pagamento inesperado: %s", res.Body)
			}
		}
		return p
	}

	expectPayment(get("", "/api/payments"), 401, "")
	expectPayment(get("", "/api/payments/sem-pagamento"), 401, "")
	empty := get(tokens[0], "/api/payments")
	if empty.Code != 200 || strings.TrimSpace(empty.Body.String()) != "[]" {
		t.Fatalf("histórico vazio: HTTP %d %s; esperado 200 []", empty.Code, empty.Body)
	}
	expectPayment(send("", "compra-01", "approved"), 401, "")
	if res := send(tokens[0], "", "approved"); res.Code < 400 || res.Code >= 500 {
		t.Fatalf("requisição sem chave deveria ser rejeitada: HTTP %d", res.Code)
	}
	first := make(chan *httptest.ResponseRecorder, 1)
	go func() { first <- send(tokens[0], "compra-01", "approved") }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(resume)
		res := <-first
		t.Fatalf("o primeiro pedido não chegou ao provedor: HTTP %d %s", res.Code, res.Body)
	}
	pending := expectPayment(send(tokens[0], "compra-01", "approved"), 202, "processing")
	inProgress := expectPayment(get(tokens[0], "/api/payments/"+pending.ID), 200, "processing")
	close(resume)
	created := expectPayment(<-first, 201, "approved")
	replayed := expectPayment(send(tokens[0], "compra-01", "approved"), 200, "approved")
	expectPayment(send(tokens[0], "compra-01", "declined"), 409, "")
	if pending.ID == "" || pending.ID != inProgress.ID || pending.ID != created.ID || created.ID != replayed.ID || calls.Load() != 1 {
		t.Fatalf("a tentativa foi duplicada: %q, %q, %q; %d chamadas", pending.ID, created.ID, replayed.ID, calls.Load())
	}

	other := expectPayment(send(tokens[1], "compra-01", "declined"), 201, "declined")
	unknown := expectPayment(send(tokens[0], "compra-02", "failed"), 202, "unconfirmed")
	repeated := expectPayment(send(tokens[0], "compra-02", "failed"), 202, "unconfirmed")
	if other.ID == "" || other.ID == created.ID || unknown.ID == "" || unknown.ID != repeated.ID || calls.Load() != 3 {
		t.Fatalf("isolamento ou retry incorreto; %d chamadas", calls.Load())
	}

	badGateway := send(tokens[0], "compra-03", "pending")
	expectPayment(badGateway, 502, "")
	if !strings.HasPrefix(badGateway.Header().Get("Content-Type"), "application/problem+json") ||
		strings.Contains(badGateway.Body.String(), "resposta inválida no teste") {
		t.Fatal("erro do provedor deve ser um Problem Details sem detalhes internos")
	}
	unconfirmed := expectPayment(send(tokens[0], "compra-03", "pending"), 202, "unconfirmed")
	if calls.Load() != 4 {
		t.Fatal("uma falha do provedor não deve gerar outra chamada com a mesma chave")
	}

	detail := expectPayment(get(tokens[0], "/api/payments/"+created.ID), 200, "approved")
	if detail.ID != created.ID || detail.PixCode != created.PixCode {
		t.Fatalf("detalhes diferentes da tentativa criada: %+v", detail)
	}
	expectPayment(get(tokens[1], "/api/payments/"+created.ID), 404, "")
	expectPayment(get(tokens[0], "/api/payments/sem-pagamento"), 404, "")
	for i, want := range [][]string{{unconfirmed.ID, unknown.ID, created.ID}, {other.ID}} {
		res := get(tokens[i], "/api/payments")
		var history []httpapi.Payment
		if err := json.Unmarshal(res.Body.Bytes(), &history); res.Code != 200 || err != nil || len(history) != len(want) {
			t.Fatalf("histórico da conta %d: HTTP %d %s", i, res.Code, res.Body)
		}
		for j, id := range want {
			if history[j].ID != id {
				t.Errorf("histórico da conta %d: na posição %d, esperado %q, recebido %q", i, j, id, history[j].ID)
			}
		}
	}
	if calls.Load() != 4 {
		t.Fatal("consultar o histórico ou um pagamento não deve chamar o provedor")
	}
}
