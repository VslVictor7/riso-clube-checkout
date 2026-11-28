package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"riso-clube-checkout/internal/adapters/httpapi"
)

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
			handler := httpapi.New(logger, func(context.Context) error { return test.dbError }, nil, "http://localhost:8080", nil)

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
