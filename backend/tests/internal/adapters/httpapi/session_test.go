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
	"time"

	"riso-clube-checkout/internal/adapters/httpapi"
	"riso-clube-checkout/internal/adapters/postgres"
	"riso-clube-checkout/internal/domain/auth"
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
			req := httptest.NewRequest(http.MethodPost, origin+"/api/v1/auth/session", strings.NewReader(test.body))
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

func TestSessionLifecycleWithPostgres(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	db := newPostgresTestDB(t, ctx)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	sessions := auth.New(postgres.NewAuthStore(db, logger))
	const (
		origin   = "https://riso.example"
		email    = "avaliacao@example.invalid"
		password = "test-only-password"
	)
	if err := sessions.ProvisionDemo(ctx, email, password); err != nil {
		t.Fatal(err)
	}
	handler := httpapi.New(logger, db.PingContext, sessions, origin, nil, netip.Addr{})

	send := func(method, sourceOrigin, body string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, origin+"/api/v1/auth/session", strings.NewReader(body))
		if sourceOrigin != "" {
			req.Header.Set("Origin", sourceOrigin)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s sessão: HTTP %d; esperado %d e Cache-Control: no-store", method, res.Code, want)
		}
		return res
	}

	send(http.MethodGet, "", "", nil, http.StatusUnauthorized)
	send(http.MethodPost, origin, `{"email":"`+email+`","password":"senha-incorreta"}`, nil, http.StatusUnauthorized)
	login := send(http.MethodPost, origin, `{"email":"`+email+`","password":"`+password+`"}`, nil, http.StatusOK)
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "riso_session" || cookies[0].Value == "" ||
		!cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode ||
		cookies[0].Path != "/" || cookies[0].MaxAge != int(auth.SessionTTL/time.Second) {
		t.Fatal("cookie de sessão HTTPS não tem os atributos esperados")
	}
	cookie := cookies[0]
	send(http.MethodGet, "", "", cookie, http.StatusOK)
	send(http.MethodDelete, "https://other.example", "", cookie, http.StatusForbidden)
	send(http.MethodGet, "", "", cookie, http.StatusOK)
	logout := send(http.MethodDelete, origin, "", cookie, http.StatusNoContent)
	cleared := logout.Result().Cookies()
	if len(cleared) != 1 || cleared[0].Name != cookie.Name || cleared[0].Path != cookie.Path ||
		cleared[0].Value != "" || cleared[0].MaxAge >= 0 {
		t.Fatal("logout não removeu o cookie de sessão")
	}
	send(http.MethodGet, "", "", cookie, http.StatusUnauthorized)
	send(http.MethodDelete, origin, "", cookie, http.StatusNoContent)
}
