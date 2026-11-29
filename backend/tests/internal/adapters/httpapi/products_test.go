package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"testing"

	"riso-clube-checkout/internal/adapters/httpapi"
)

func TestPublicCatalog(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	handler := httpapi.New(logger, nil, nil, "http://localhost:8080", nil, netip.Addr{})
	get := func(path string, dest any) {
		t.Helper()
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusOK {
			t.Fatalf("GET %s: HTTP %d; esperado 200", path, res.Code)
		}
		if err := json.Unmarshal(res.Body.Bytes(), dest); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}

	var products []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		PriceCents  int64  `json:"priceCents"`
		CoverURL    string `json:"coverUrl"`
	}
	get("/api/v1/products", &products)
	wantIDs := []string{"cidade-em-risco", "jardim-noturno", "ruido-de-papel"}
	wantPrices := []int64{1900, 2500, 4000}
	if len(products) != len(wantIDs) {
		t.Fatalf("catálogo veio com %d produtos; esperado %d", len(products), len(wantIDs))
	}
	for i, product := range products {
		if product.ID != wantIDs[i] || product.PriceCents != wantPrices[i] || product.Name == "" || product.Description == "" ||
			product.CoverURL != "/covers/"+wantIDs[i]+".svg" {
			t.Errorf("produto na posição %d: %+v", i, product)
		}
	}

	var spec struct {
		Paths map[string]struct {
			Get struct {
				OperationID string `json:"operationId"`
				Responses   map[string]struct {
					Content map[string]struct {
						Schema struct {
							Type  string `json:"type"`
							Items struct {
								Ref string `json:"$ref"`
							} `json:"items"`
						} `json:"schema"`
					} `json:"content"`
				} `json:"responses"`
			} `json:"get"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct {
					Enum []string `json:"enum"`
					Type any      `json:"type"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	get("/openapi.json", &spec)
	op := spec.Paths["/api/v1/products"].Get
	schema := op.Responses["200"].Content["application/json"].Schema
	if op.OperationID != "listProducts" || schema.Type != "array" || schema.Items.Ref != "#/components/schemas/Product" {
		t.Fatalf("contrato inesperado para listProducts: %+v", op)
	}
	if ids := spec.Components.Schemas["CreatePaymentInputBody"].Properties["productId"].Enum; !slices.Equal(ids, wantIDs) {
		t.Fatalf("IDs documentados para o checkout = %v; esperado %v", ids, wantIDs)
	}
	if field := spec.Components.Schemas["Product"].Properties["coverUrl"]; field.Type != "string" {
		t.Fatalf("coverUrl ausente ou com tipo inesperado no OpenAPI: %+v", field)
	}
}
