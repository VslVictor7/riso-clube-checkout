package juntosefaz_test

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

	"riso-clube-checkout/internal/adapters/juntosefaz"
	"riso-clube-checkout/internal/domain/payments"
)

const (
	testToken        = "token-ficticio"
	testPaymentsPath = "/gateway/api/v1/payments"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func testClient(t *testing.T, handler http.HandlerFunc, logOutput io.Writer) *juntosefaz.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	// Mantém o método, o caminho e os headers reais, mas conecta só ao servidor local.
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		local := req.Clone(req.Context())
		local.URL.Scheme = "http"
		local.URL.Host = server.Listener.Addr().String()
		local.Host = local.URL.Host
		return server.Client().Transport.RoundTrip(local)
	})
	client, err := juntosefaz.NewClient(testToken, slog.New(slog.NewJSONHandler(logOutput, nil)), transport)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestCreatePixAndGetPayment(t *testing.T) {
	const id = "payments_demo"
	const pix = "SIMULATED_PIX_NOT_PAYABLE_payments_demo"
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Error("header Bearer ausente ou inválido")
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == testPaymentsPath:
			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("Content-Type deveria ser application/json")
			}
			decoder := json.NewDecoder(r.Body)
			decoder.UseNumber()
			var body map[string]any
			want := map[string]any{
				"amount":    json.Number("39.90"),
				"currency":  "BRL",
				"reference": "tentativa-1",
				"method":    "pix",
				"status":    "declined",
			}
			if err := decoder.Decode(&body); err != nil || !reflect.DeepEqual(body, want) {
				t.Errorf("corpo = %v, erro = %v; esperado %v", body, err, want)
			}
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"id":"`+id+`","status":"declined","pix_code":"`+pix+`","environment":"staging","simulated":true}`)
		case r.Method == http.MethodGet && r.URL.Path == testPaymentsPath+"/"+id:
			io.WriteString(w, `{"id":"`+id+`","status":"pending","environment":"staging","simulated":true}`)
		default:
			t.Errorf("requisição inesperada: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	}, io.Discard)

	created, err := client.CreatePayment(t.Context(), 3990, "tentativa-1", "declined")
	if want := (payments.GatewayResult{ID: id, Status: "declined", PixCode: pix}); err != nil || created != want {
		t.Fatalf("criação = %+v, erro = %v; esperado %+v", created, err, want)
	}
	got, err := client.GetPayment(t.Context(), created.ID)
	if want := (juntosefaz.Payment{ID: id, Status: juntosefaz.Pending}); err != nil || got != want {
		t.Fatalf("consulta = %+v, erro = %v; esperado %+v", got, err, want)
	}
}

func TestHTTPFailureAndRedirect(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusSeeOther} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var logs bytes.Buffer
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != testPaymentsPath {
					t.Errorf("requisição inesperada: %s %s", r.Method, r.URL)
					http.NotFound(w, r)
					return
				}
				if status == http.StatusSeeOther {
					w.Header().Set("Location", "/nao-seguir")
				}
				w.WriteHeader(status)
				io.WriteString(w, "conteudo-privado")
			}, &logs)

			_, err := client.CreatePix(t.Context(), 3990, "tentativa-1", juntosefaz.Pending)
			var httpErr *juntosefaz.HTTPError
			if !errors.As(err, &httpErr) || httpErr.StatusCode != status {
				t.Fatalf("erro = %v; esperado HTTP %d", err, status)
			}
			var entry struct {
				Status   int    `json:"provider_status"`
				Duration *int   `json:"duration_ms"`
				Method   string `json:"method"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil || entry.Status != status ||
				entry.Duration == nil || entry.Method != http.MethodPost {
				t.Fatalf("log inesperado: %s", logs.String())
			}
			for _, secret := range []string{testToken, "conteudo-privado", "tentativa-1"} {
				if strings.Contains(logs.String(), secret) || strings.Contains(err.Error(), secret) {
					t.Fatal("erro ou log expôs dado privado")
				}
			}
		})
	}
}

func TestRejectsInvalidResponse(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{"JSON inválido", `{"id":`},
		{"ID diferente", `{"id":"payments_outro","status":"pending","environment":"staging","simulated":true}`},
		{"fora do sandbox", `{"id":"payments_demo","status":"approved","environment":"production","simulated":false}`},
		{"status desconhecido", `{"id":"payments_demo","status":"outro","environment":"staging","simulated":true}`},
		{"corpo maior que 64 KiB", strings.Repeat(" ", 64<<10) +
			`{"id":"payments_demo","status":"pending","environment":"staging","simulated":true}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				io.WriteString(w, test.body)
			}, io.Discard)
			if _, err := client.GetPayment(t.Context(), "payments_demo"); !errors.Is(err, juntosefaz.ErrInvalidResponse) {
				t.Fatalf("erro = %v; esperado ErrInvalidResponse", err)
			}
		})
	}
}

func TestCreatePixTimeoutAfterHeaders(t *testing.T) {
	var calls atomic.Int32
	var logs bytes.Buffer
	release := make(chan struct{})
	defer close(release)
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusCreated)
		w.(http.Flusher).Flush()
		<-release
	}, &logs)
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()

	_, err := client.CreatePix(ctx, 3990, "tentativa-1", juntosefaz.Pending)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("erro = %v; esperado timeout", err)
	}
	if calls.Load() != 1 || !strings.Contains(logs.String(), `"provider_status":201`) {
		t.Fatalf("requisições = %d, log = %s", calls.Load(), logs.String())
	}
}

func TestRejectsInvalidInput(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("entrada inválida não deveria gerar requisição")
		http.NotFound(w, r)
	}, io.Discard)
	if _, err := client.CreatePix(t.Context(), 0, "tentativa-1", juntosefaz.Pending); !errors.Is(err, juntosefaz.ErrInvalidInput) {
		t.Fatalf("criação: erro = %v; esperado ErrInvalidInput", err)
	}
	if _, err := client.GetPayment(t.Context(), ".."); !errors.Is(err, juntosefaz.ErrInvalidInput) {
		t.Fatalf("consulta: erro = %v; esperado ErrInvalidInput", err)
	}
}
