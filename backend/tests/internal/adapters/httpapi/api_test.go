package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"testing/fstest"

	"riso-clube-checkout/internal/adapters/httpapi"
)

func TestStorefrontWithAPI(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	api := httpapi.New(logger, nil, nil, "http://localhost:8080", nil, netip.Addr{})
	handler := httpapi.WithStorefront(api, fstest.MapFS{
		"index.html":                {Data: []byte("<h1>Riso Clube</h1>")},
		"assets/index.js":           {Data: []byte("export {}")},
		"covers/ruido-de-papel.svg": {Data: []byte("<svg/>")},
	})
	for _, test := range []struct {
		path, content string
		status        int
	}{
		{"/", "<h1>Riso Clube</h1>", http.StatusOK},
		{"/pedidos", "<h1>Riso Clube</h1>", http.StatusOK},
		{"/assets/index.js", "export {}", http.StatusOK},
		{"/covers/ruido-de-papel.svg", "<svg/>", http.StatusOK},
		{"/api/v1/products", `"ruido-de-papel"`, http.StatusOK},
		{"/api/products", "404", http.StatusNotFound},
		{"/openapi.json", `"listProducts"`, http.StatusOK},
		{"/api/v1/inexistente", "404", http.StatusNotFound},
		{"/assets/inexistente.js", "404", http.StatusNotFound},
		{"/covers/inexistente.svg", "404", http.StatusNotFound},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.content) {
			t.Errorf("GET %s: HTTP %d; esperado %d com %q", test.path, response.Code, test.status, test.content)
		}
	}
}

func TestHealthAndAccessLog(t *testing.T) {
	for _, test := range []struct {
		name        string
		path        string
		dbError     error
		status      int
		contentType string
	}{
		{"ready", "/health", nil, http.StatusOK, "application/json"},
		{"unavailable", "/health", errors.New("private db details"), http.StatusServiceUnavailable, "application/problem+json"},
		{"unknown route", "/missing", nil, http.StatusNotFound, "text/plain"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			handler := httpapi.New(logger, func(context.Context) error { return test.dbError }, nil, "http://localhost:8080", nil, netip.Addr{})

			request := httptest.NewRequest(http.MethodGet, test.path+"?secret=private-query", nil)
			request.Header.Set("Authorization", "Bearer private-token")
			request.Header.Set("Content-Type", "application/json; profile=private-profile")
			request.Header.Set("CF-Ray", "1234567890abcdef-GRU")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Fatalf("status = %d; want %d", response.Code, test.status)
			}
			if mediaType := response.Header().Get("Content-Type"); !strings.HasPrefix(mediaType, test.contentType) {
				t.Errorf("Content-Type = %q; want %q", mediaType, test.contentType)
			}
			if strings.Contains(response.Body.String(), "private db details") {
				t.Error("response leaked database error")
			}

			var entry struct {
				Status      int    `json:"status"`
				RequestID   string `json:"request_id"`
				RequestType string `json:"request_content_type"`
				CFRay       string `json:"cf_ray"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatalf("decode access log: %v", err)
			}
			if id := response.Header().Get("X-Request-ID"); id == "" || entry.RequestID != id {
				t.Errorf("log request_id = %q; response X-Request-ID = %q", entry.RequestID, id)
			}
			if entry.Status != test.status || entry.RequestType != "application/json" || entry.CFRay != "1234567890abcdef-GRU" {
				t.Errorf("unexpected access log: %s", logs.String())
			}
			if strings.Contains(logs.String(), "private") {
				t.Error("access log leaked a query value, credential, or header parameter")
			}
		})
	}
}

func TestAccessLogClientIP(t *testing.T) {
	proxy := netip.MustParseAddr("192.0.2.10")
	for _, test := range []struct {
		name, remote, want string
		trusted            netip.Addr
		forwarded          []string
	}{
		{"direto IPv6", "[2001:db8::1]:1234", "2001:db8::1", netip.Addr{}, nil},
		{"proxy não configurado", "192.0.2.10:1234", "192.0.2.10", netip.Addr{}, []string{"198.51.100.1"}},
		{"origem não confiável", "192.0.2.20:1234", "192.0.2.20", proxy, []string{"198.51.100.1"}},
		{"proxy confiável", "[::ffff:192.0.2.10]:1234", "2001:db8::2", proxy, []string{"2001:db8::2"}},
		{"proxy sem cabeçalho válido", "192.0.2.10:1234", "192.0.2.10", proxy, []string{"198.51.100.1, 198.51.100.2"}},
		{"cabeçalho duplicado", "192.0.2.10:1234", "192.0.2.10", proxy, []string{"198.51.100.1", "198.51.100.2"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			handler := httpapi.New(logger, nil, nil, "http://localhost:8080", nil, test.trusted)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
			request.RemoteAddr = test.remote
			request.Header["Cf-Connecting-Ip"] = test.forwarded
			handler.ServeHTTP(httptest.NewRecorder(), request)

			var entry struct {
				ClientIP string `json:"client_ip"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if entry.ClientIP != test.want {
				t.Errorf("client_ip = %q; esperado %q", entry.ClientIP, test.want)
			}
		})
	}
}
