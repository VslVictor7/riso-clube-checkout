package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"riso-clube-checkout/internal/adapters/httpapi"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/domain/payments"
)

func TestPublicCheckoutConfig(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for _, mode := range []string{"local", payments.SourcePagsmile} {
		handler := httpapi.New(logger, nil, nil, "http://localhost:8080", payments.New(nil, mode, nil, nil), netip.Addr{})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/payments/config", nil))
		var body map[string]string
		if err := json.Unmarshal(res.Body.Bytes(), &body); res.Code != http.StatusOK || err != nil ||
			body["mode"] != mode || res.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("modo %s: HTTP %d, corpo %s, erro %v", mode, res.Code, res.Body, err)
		}
		delete(body, "$schema")
		if len(body) != 1 {
			t.Errorf("a configuração pública deve expor apenas mode: %v", body)
		}
	}
}

func TestPaymentsWithPostgres(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	db := newPostgresTestDB(t, ctx)

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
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
	store := postgres.NewPaymentStore(db, logger)
	checkout := payments.New(store, "local",
		func(ctx context.Context, _, cents int64, ref, scenario string) (payments.GatewayResult, error) {
			if cents != 4000 || ref == "" {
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
		}, nil)
	handler := httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", checkout, netip.Addr{})
	// Cada cenário independente usa um IP próprio para não disputar a cota.
	ownerAddr := "192.0.2.10:1234"
	respond := func(req *http.Request, token string) *httptest.ResponseRecorder {
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "riso_session", Value: token})
		}
		switch token {
		case tokens[0]:
			req.RemoteAddr = ownerAddr
		case tokens[1]:
			req.RemoteAddr = "192.0.2.20:1234"
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	send := func(token, key, scenario string) *httptest.ResponseRecorder {
		body := `{"productId":"ruido-de-papel"}`
		if scenario != "" {
			body = `{"productId":"ruido-de-papel","scenario":"` + scenario + `"}`
		}
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/payments",
			strings.NewReader(body))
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
			if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || p.Status != status || p.AmountCents != 4000 || p.Source != "local" {
				t.Errorf("pagamento inesperado: %s", res.Body)
			}
		}
		return p
	}

	expectPayment(get("", "/api/v1/payments"), 401, "")
	expectPayment(get("", "/api/v1/payments/sem-pagamento"), 401, "")
	empty := get(tokens[0], "/api/v1/payments")
	if empty.Code != 200 || strings.TrimSpace(empty.Body.String()) != "[]" {
		t.Fatalf("histórico vazio: HTTP %d %s; esperado 200 []", empty.Code, empty.Body)
	}
	expectPayment(send("", "compra-01", "approved"), 401, "")
	if res := send(tokens[0], "", "approved"); res.Code < 400 || res.Code >= 500 {
		t.Fatalf("requisição sem chave deveria ser rejeitada: HTTP %d", res.Code)
	}
	ownerAddr = "192.0.2.11:1234"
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
	inProgress := expectPayment(get(tokens[0], "/api/v1/payments/"+pending.ID), 200, "processing")
	close(resume)
	created := expectPayment(<-first, 201, "approved")
	replayed := expectPayment(send(tokens[0], "compra-01", "approved"), 200, "approved")
	expectPayment(send(tokens[0], "compra-01", "declined"), 409, "")
	if pending.ID == "" || pending.ID != inProgress.ID || pending.ID != created.ID || created.ID != replayed.ID || calls.Load() != 1 {
		t.Fatalf("a tentativa foi duplicada: %q, %q, %q; %d chamadas", pending.ID, created.ID, replayed.ID, calls.Load())
	}

	other := expectPayment(send(tokens[1], "compra-01", "declined"), 201, "declined")
	ownerAddr = "192.0.2.12:1234"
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

	detail := expectPayment(get(tokens[0], "/api/v1/payments/"+created.ID), 200, "approved")
	if detail.ID != created.ID || detail.PixCode != created.PixCode {
		t.Fatalf("detalhes diferentes da tentativa criada: %+v", detail)
	}
	expectPayment(get(tokens[1], "/api/v1/payments/"+created.ID), 404, "")
	expectPayment(get(tokens[0], "/api/v1/payments/sem-pagamento"), 404, "")
	for i, want := range [][]string{{unconfirmed.ID, unknown.ID, created.ID}, {other.ID}} {
		res := get(tokens[i], "/api/v1/payments")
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

	t.Run("Pagsmile", func(t *testing.T) {
		const checkoutURL = "https://checkout-testv2.pagsmile.com/?prepay_id=example"
		var creates, queries atomic.Int32
		staleStarted := make(chan struct{})
		releaseStale := make(chan struct{})
		pagsmile := payments.New(store, payments.SourcePagsmile,
			func(_ context.Context, userID, cents int64, ref, scenario string) (payments.GatewayResult, error) {
				if userID <= 0 || cents != 4000 || ref == "" || scenario != "" {
					t.Error("dados incorretos na criação")
				}
				if creates.Add(1) == 2 {
					return payments.GatewayResult{}, context.DeadlineExceeded
				}
				return payments.GatewayResult{ID: "trade-" + ref, Status: "pending", CheckoutURL: checkoutURL}, nil
			},
			func(ctx context.Context, cents int64, ref string) (payments.GatewayStatus, error) {
				if cents != 4000 || ref == "" {
					t.Error("consulta deve usar a referência e o preço salvos")
				}
				switch queries.Add(1) {
				case 1:
					return payments.GatewayStatus{ID: "wrong-trade", Status: "approved"}, nil
				case 2:
					close(staleStarted)
					select {
					case <-releaseStale:
					case <-ctx.Done():
						return payments.GatewayStatus{}, ctx.Err()
					}
					return payments.GatewayStatus{ID: "trade-" + ref, Status: "pending"}, nil
				default:
					return payments.GatewayStatus{ID: "trade-" + ref, Status: "approved"}, nil
				}
			},
		)
		handler = httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", pagsmile, netip.Addr{})
		expect := func(res *httptest.ResponseRecorder, code int) {
			t.Helper()
			if res.Code != code {
				t.Fatalf("HTTP %d; esperado %d: %s", res.Code, code, res.Body)
			}
		}
		read := func(res *httptest.ResponseRecorder, code int, status string) httpapi.Payment {
			t.Helper()
			expect(res, code)
			var p httpapi.Payment
			if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || p.ID == "" || p.Source != "pagsmile" ||
				p.Status != status || p.Scenario != "" || p.PixCode != "" || p.AmountCents != 4000 {
				t.Fatalf("pagamento inesperado: %s", res.Body)
			}
			return p
		}
		refresh := func(token, id, origin string) *httptest.ResponseRecorder {
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/payments/"+id+"/refresh", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			return respond(req, token)
		}

		expect(send(tokens[0], "pagsmile-invalid", "approved"), 422)
		if replayed := expectPayment(send(tokens[0], "compra-01", "approved"), 200, "approved"); replayed.ID != created.ID {
			t.Fatal("trocar o gateway não deve invalidar uma tentativa local")
		}
		expect(refresh(tokens[0], created.ID, ""), 200)
		payment := read(send(tokens[0], "pagsmile-01", ""), 201, "pending")
		replayed := read(send(tokens[0], "pagsmile-01", ""), 200, "pending")
		if payment != replayed || payment.CheckoutURL != checkoutURL || payment.ProviderID != "trade-"+payment.ID || creates.Load() != 1 {
			t.Fatal("checkout deve preservar URL e referência sem recriar o pedido")
		}
		expect(refresh("", payment.ID, ""), 401)
		expect(refresh(tokens[1], payment.ID, ""), 404)
		expect(refresh(tokens[0], payment.ID, "https://example.invalid"), 403)
		expect(get(tokens[0], "/api/v1/payments"), 200)
		path := "/api/v1/payments/" + payment.ID
		read(get(tokens[0], path), 200, "pending")
		if queries.Load() != 0 {
			t.Fatal("somente o titular pode disparar a consulta explícita no gateway")
		}
		ownerAddr = "192.0.2.13:1234"
		res := refresh(tokens[0], payment.ID, "")
		expect(res, 502)
		if !strings.HasPrefix(res.Header().Get("Content-Type"), "application/problem+json") {
			t.Fatal("502 deve retornar Problem Details")
		}
		read(get(tokens[0], path), 200, "pending")

		stale := make(chan *httptest.ResponseRecorder, 1)
		go func() { stale <- refresh(tokens[0], payment.ID, "") }()
		select {
		case <-staleStarted:
		case <-time.After(5 * time.Second):
			close(releaseStale)
			res := <-stale
			t.Fatalf("a primeira consulta não chegou ao provedor: HTTP %d %s", res.Code, res.Body)
		}
		confirmed := refresh(tokens[0], payment.ID, "")
		close(releaseStale)
		staleResponse := <-stale
		latest := read(confirmed, 200, "approved")
		if got := read(staleResponse, 200, "approved"); got != latest || got.CheckoutURL != checkoutURL {
			t.Fatal("uma consulta atrasada não deve regredir o estado salvo nem remover o link")
		}
		read(refresh(tokens[0], payment.ID, ""), 200, "approved")
		read(get(tokens[0], path), 200, "approved")
		if queries.Load() != 3 {
			t.Fatal("um pagamento finalizado não deve ser consultado novamente")
		}

		timeout := read(send(tokens[0], "pagsmile-02", ""), 202, "unconfirmed")
		read(send(tokens[0], "pagsmile-02", ""), 202, "unconfirmed")
		handler = httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", checkout, netip.Addr{})
		expect(refresh(tokens[0], timeout.ID, ""), 503)
		read(send(tokens[0], "pagsmile-02", ""), 202, "unconfirmed")
		handler = httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", pagsmile, netip.Addr{})
		recovered := read(refresh(tokens[0], timeout.ID, ""), 200, "approved")
		if recovered.ProviderID != "trade-"+timeout.ID || creates.Load() != 2 || queries.Load() != 4 {
			t.Fatal("uma criação não confirmada deve ser reconciliável sem criar outro pedido")
		}
	})

	t.Run("preserva o preço anterior", func(t *testing.T) {
		user, err := sessions.CurrentUser(ctx, tokens[0])
		if err != nil {
			t.Fatal(err)
		}
		saved, reserved, err := store.Reserve(ctx, user.ID, "preco-anterior", payments.Payment{
			ID: "OLDPRICE", ProductID: "cidade-em-risco", AmountCents: 1890, Scenario: "approved", Source: "local",
		})
		if err != nil || !reserved {
			t.Fatalf("reserva do pedido antigo: sucesso = %v, erro = %v", reserved, err)
		}
		if _, err := store.Finish(ctx, saved.ID, payments.GatewayResult{Status: "approved"}); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/payments",
			strings.NewReader(`{"productId":"cidade-em-risco","scenario":"approved"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "preco-anterior")
		res := respond(req, tokens[0])
		var p httpapi.Payment
		if err := json.Unmarshal(res.Body.Bytes(), &p); res.Code != 200 || err != nil || p.ID != saved.ID || p.AmountCents != 1890 {
			t.Fatalf("preço histórico alterado: HTTP %d, corpo %s, erro %v", res.Code, res.Body, err)
		}
	})

	t.Run("registra só falhas inesperadas do banco", func(t *testing.T) {
		if strings.Contains(logs.String(), `"msg":"db.query"`) {
			t.Fatal("consultas bem-sucedidas e ausências esperadas devem ficar fora do log")
		}
		logs.Reset()
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		res := respond(httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil), tokens[0])
		if res.Code != http.StatusInternalServerError {
			t.Fatalf("falha do banco: HTTP %d; esperado 500", res.Code)
		}
		id := res.Header().Get("X-Request-ID")
		if id == "" || strings.Count(logs.String(), `"request_id":"`+id+`"`) != 2 ||
			!strings.Contains(logs.String(), `"msg":"db.query","operation":"find_session_user","outcome":"error"`) {
			t.Errorf("esperados logs HTTP e de erro do banco correlacionados: %s", logs.String())
		}
	})
}

func TestCheckoutPersistsAfterRequestCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	db := newPostgresTestDB(t, ctx)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	sessions := auth.New(postgres.NewAuthStore(db, logger))
	const email = "checkout@example.invalid"
	const password = "test-only-password"
	if err := sessions.ProvisionDemo(ctx, email, password); err != nil {
		t.Fatal(err)
	}
	_, token, err := sessions.Login(ctx, email, password)
	if err != nil {
		t.Fatal(err)
	}

	requestCtx, cancelRequest := context.WithCancel(ctx)
	defer cancelRequest()
	const checkoutURL = "https://checkout.example.invalid/pix"
	var refs []string
	checkout := payments.New(postgres.NewPaymentStore(db, logger), payments.SourcePagsmile,
		func(gatewayCtx context.Context, _, _ int64, ref, _ string) (payments.GatewayResult, error) {
			refs = append(refs, ref)
			cancelRequest()
			if !errors.Is(gatewayCtx.Err(), context.Canceled) {
				t.Error("o contexto do gateway deveria refletir o cancelamento da requisição")
			}
			// O cliente desconectou, mas a resposta da criação já chegou ao adaptador.
			return payments.GatewayResult{ID: "trade-ficticio", Status: payments.Pending, CheckoutURL: checkoutURL}, nil
		}, nil)
	handler := httpapi.New(logger, db.PingContext, sessions, "http://localhost:8080", checkout, netip.Addr{})
	send := func(ctx context.Context) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/payments", strings.NewReader(`{"productId":"ruido-de-papel"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "checkout-interrompido")
		req.AddCookie(&http.Cookie{Name: "riso_session", Value: token})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}

	send(requestCtx) // O comprador perdeu esta resposta e repete com a mesma chave.
	recovered := send(ctx)
	if recovered.Code != http.StatusOK {
		t.Fatalf("repetição após cancelamento: HTTP %d; esperado 200: %s", recovered.Code, recovered.Body)
	}
	var payment httpapi.Payment
	if err := json.Unmarshal(recovered.Body.Bytes(), &payment); err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 || payment.ID == "" || payment.ID != refs[0] {
		t.Fatalf("a repetição deve recuperar a mesma tentativa com uma chamada ao gateway: chamadas = %d, id retornado = %q", len(refs), payment.ID)
	}
	if payment.Source != payments.SourcePagsmile || payment.Status != payments.Pending ||
		payment.ProviderID != "trade-ficticio" || payment.CheckoutURL != checkoutURL {
		t.Fatalf("o resultado do gateway não foi preservado: %+v", payment)
	}
}
