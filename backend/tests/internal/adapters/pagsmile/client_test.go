package pagsmile_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"riso-clube-checkout/internal/adapters/pagsmile"
	"riso-clube-checkout/internal/domain/payments"
)

const (
	testAppID   = "app-id-ficticio"
	testKey     = "chave-ficticia"
	testNotify  = "https://example.invalid/notify"
	testRef     = "tentativa-1"
	testTrade   = "202611280001"
	testWebURL  = "https://checkout-testv2.pagsmile.com/?prepay_id=exemplo"
	createReply = `{"code":"10000","out_trade_no":"` + testRef + `","trade_no":"` + testTrade + `","web_url":"http://checkout-testv2.pagsmile.com/?prepay_id=exemplo"}`
	queryReply  = `{"code":"10000","out_trade_no":"` + testRef + `","trade_no":"` + testTrade + `","trade_status":"SUCCESS","order_amount":"39.9","order_currency":"BRL"}`
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func testClient(t *testing.T, handler http.HandlerFunc, logOutput io.Writer) *pagsmile.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	// Exercita a requisição real conectando exclusivamente ao servidor de teste.
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Scheme != "https" || req.URL.Host != "gateway-test.pagsmile.com" || req.GetBody != nil {
			t.Error("destino deve ser o sandbox HTTPS, sem reenvio automático do corpo")
		}
		local := req.Clone(req.Context())
		local.URL.Scheme = "http"
		local.URL.Host = server.Listener.Addr().String()
		local.Host = local.URL.Host
		return server.Client().Transport.RoundTrip(local)
	})
	return pagsmile.NewClient(testAppID, testKey, testNotify, slog.New(slog.NewJSONHandler(logOutput, nil)), transport)
}

func TestCreateAndQuery(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		app, key, ok := r.BasicAuth()
		if !ok || app != testAppID || key != testKey || r.Method != http.MethodPost ||
			r.Header.Get("Content-Type") != "application/json" {
			t.Error("método, autenticação Basic ou Content-Type inválidos")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		timestamp, _ := body["timestamp"].(string)
		if _, err := time.Parse(time.DateTime, timestamp); err != nil {
			t.Error("timestamp não segue o formato documentado")
		}
		delete(body, "timestamp")
		want := map[string]any{"app_id": testAppID, "out_trade_no": testRef}
		switch r.URL.Path {
		case "/trade/create":
			want["method"] = "PIX"
			want["trade_type"] = "WEB"
			want["order_amount"] = "39.90"
			want["order_currency"] = "BRL"
			want["subject"] = "Zine do Riso Clube"
			want["content"] = "Compra de zine independente"
			want["buyer_id"] = "riso-17"
			want["notify_url"] = testNotify
			want["regions"] = []any{"BRA"}
			io.WriteString(w, createReply)
		case "/trade/query":
			io.WriteString(w, queryReply)
		default:
			t.Errorf("rota inesperada: %s", r.URL.Path)
			http.NotFound(w, r)
		}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("corpo = %v; esperado %v", body, want)
		}
	}, io.Discard)

	created, err := client.Create(t.Context(), 17, 3990, testRef, "")
	if want := (payments.GatewayResult{ID: testTrade, Status: payments.Pending, CheckoutURL: testWebURL}); err != nil || created != want {
		t.Fatalf("criação = %+v, erro = %v; esperado %+v", created, err, want)
	}
	status, err := client.Query(t.Context(), 3990, testRef)
	if want := (payments.GatewayStatus{ID: testTrade, Status: "approved"}); err != nil || status != want {
		t.Fatalf("consulta = %+v, erro = %v; esperado %+v", status, err, want)
	}
}

func TestQueryStatus(t *testing.T) {
	for _, test := range []struct{ provider, want string }{
		{"INITIAL", "pending"}, {"PROCESSING", "pending"}, {"REFUSED", "declined"},
		{"CANCEL", "failed"}, {"EXPIRED", "failed"},
	} {
		t.Run(test.provider, func(t *testing.T) {
			client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				io.WriteString(w, strings.Replace(queryReply, "SUCCESS", test.provider, 1))
			}, io.Discard)
			if got, err := client.Query(t.Context(), 3990, testRef); err != nil || got.Status != test.want {
				t.Fatalf("consulta = %+v, erro = %v; esperado %s", got, err, test.want)
			}
		})
	}
}

func TestQueryAcceptsNumericAmount(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		body := strings.Replace(queryReply, `"39.9"`, `39.90`, 1)
		io.WriteString(w, strings.Replace(body, "SUCCESS", "INITIAL", 1))
	}, io.Discard)

	got, err := client.Query(t.Context(), 3990, testRef)
	if want := (payments.GatewayStatus{ID: testTrade, Status: payments.Pending}); err != nil || got != want {
		t.Fatalf("consulta com valor numérico = %+v, erro = %v; esperado %+v", got, err, want)
	}
}

func TestRejectsInvalidResponse(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
		create bool
		reason string
		field  string
		sub    string
	}{
		{name: "falha HTTP", status: 401, body: "corpo-privado", create: true, reason: "unexpected_http_status"},
		{name: "redirect", status: 307, body: "corpo-privado", create: true, reason: "unexpected_http_status"},
		{name: "erro de negócio em HTTP 200", status: 200, body: `{"code":"40002","sub_code":"not-exist","sub_msg":"corpo-privado"}`, reason: "provider_rejected", sub: "not-exist"},
		{name: "subcódigo desconhecido", status: 200, body: `{"code":"40002","sub_code":"corpo-privado"}`, reason: "provider_rejected"},
		{name: "checkout fora do sandbox", status: 200, body: strings.Replace(createReply, "pagsmile.com", "pagsmile.com.example.invalid", 1), create: true},
		{name: "JSON truncado", status: 200, body: `{"code":`, reason: "invalid_json"},
		{name: "tipo de campo inesperado", status: 200, body: strings.Replace(queryReply, `"SUCCESS"`, `true`, 1), reason: "invalid_json_type", field: "trade_status"},
		{name: "corpo acima do limite", status: 200, body: createReply + strings.Repeat(" ", 64<<10), create: true, reason: "response_too_large"},
		{name: "referência divergente", status: 200, body: strings.Replace(queryReply, testRef, "corpo-privado", 1), reason: "reference_mismatch"},
		{name: "trade_no ausente", status: 200, body: strings.Replace(queryReply, testTrade, "", 1), reason: "missing_trade_no"},
		{name: "valor divergente", status: 200, body: strings.Replace(queryReply, "39.9", "39.91", 1)},
		{name: "valor numérico divergente", status: 200, body: strings.Replace(queryReply, `"39.9"`, `39.91`, 1)},
		{name: "moeda divergente", status: 200, body: strings.Replace(queryReply, "BRL", "USD", 1)},
		{name: "status desconhecido", status: 200, body: strings.Replace(queryReply, "SUCCESS", "UNKNOWN", 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			var logs bytes.Buffer
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				if test.status == 307 {
					w.Header().Set("Location", "/nao-seguir")
				}
				w.WriteHeader(test.status)
				io.WriteString(w, test.body)
			}, &logs)
			var err error
			if test.create {
				_, err = client.Create(t.Context(), 17, 3990, testRef, "")
			} else {
				_, err = client.Query(t.Context(), 3990, testRef)
			}
			if err == nil || calls.Load() != 1 {
				t.Fatalf("erro = %v, chamadas = %d; esperada uma falha sem reenvio", err, calls.Load())
			}
			var entry struct {
				Status int    `json:"provider_status"`
				Reason string `json:"failure_reason"`
				Field  string `json:"response_field"`
				Sub    string `json:"provider_sub_code"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil || entry.Status != test.status ||
				entry.Reason != test.reason || entry.Field != test.field || entry.Sub != test.sub {
				t.Errorf("campos de diagnóstico inesperados: %+v; erro: %v", entry, err)
			}
			for _, value := range []string{testAppID, testKey, testRef, testTrade, "corpo-privado", "prepay_id"} {
				if strings.Contains(err.Error(), value) || strings.Contains(logs.String(), value) {
					t.Fatal("erro ou log expôs dados da requisição ou do provedor")
				}
			}
		})
	}
}

func TestCreateTimeoutAfterHeaders(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	defer close(release)
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-release
	}, io.Discard)
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()

	_, err := client.Create(ctx, 17, 3990, testRef, "")
	if !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 1 {
		t.Fatalf("erro = %v, chamadas = %d; esperado timeout sem reenvio", err, calls.Load())
	}
}
