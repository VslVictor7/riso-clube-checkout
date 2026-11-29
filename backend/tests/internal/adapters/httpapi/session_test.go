package httpapi_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"riso-clube-checkout/internal/adapters/httpapi"
)

func TestLoginRejectsUnsafeRequestsWithoutEchoingPassword(t *testing.T) {
	const origin = "https://riso.example"
	const secret = "private-password-fixture"
	handler := httpapi.New(slog.New(slog.NewJSONHandler(io.Discard, nil)),
		func(context.Context) error { return nil }, nil, origin, nil, netip.Addr{})

	for _, test := range []struct {
		name, origin, contentType, body string
		status                          int
	}{
		{"JSON truncado", origin, "application/json", `{"password":"` + secret + `"`, 400},
		{"tipo incorreto", origin, "application/json", `{"password":["` + secret + `"]}`, 400},
		{"origem externa", "https://other.example", "application/json", `{"password":"` + secret + `"}`, 403},
		{"tipo de mídia incorreto", origin, "text/plain", secret, 415},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, origin+"/api/auth/session", strings.NewReader(test.body))
			req.Header.Set("Content-Type", test.contentType)
			req.Header.Set("Origin", test.origin)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)

			if res.Code != test.status {
				t.Fatalf("status = %d; esperado %d", res.Code, test.status)
			}
			if !strings.HasPrefix(res.Header().Get("Content-Type"), "application/problem+json") ||
				res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("headers inesperados: %v", res.Header())
			}
			if strings.Contains(res.Body.String(), secret) {
				t.Fatal("a resposta expôs uma senha recebida")
			}
		})
	}
}
