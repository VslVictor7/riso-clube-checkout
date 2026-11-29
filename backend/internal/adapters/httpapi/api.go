package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/domain/payments"
)

const apiV1 = "/api/v1"

type healthResponse struct {
	Body struct {
		Status string `json:"status" doc:"Estado da conexão com o PostgreSQL." example:"ok" enum:"ok"`
	}
}

// New registra a API e instrumenta o roteador para também registrar os erros de roteamento.
func New(logger *slog.Logger, pingDatabase func(context.Context) error, sessions *auth.Service, publicOrigin string, checkout *payments.Service, trustedProxyIP netip.Addr) http.Handler {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Riso Clube", "0.1.0")
	config.DocsRenderer = huma.DocsRendererSwaggerUI
	config.Info.Description = "Documentação da API do Riso Clube, loja de zines independentes. " +
		"Consulte o catálogo, gerencie a sessão e acompanhe pedidos Pix no histórico da conta. " +
		"O checkout usa o sandbox da Pagsmile ou o simulador local, conforme a configuração da instância."
	api := humago.New(mux, config)

	huma.Register(api, huma.Operation{
		OperationID: "getHealth",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "Verificar a disponibilidade da API e do banco",
		Description: "Confirma uma conexão com o PostgreSQL em até dois segundos. " +
			"Retorna 503 se o banco não responder ou a conexão falhar.",
		Tags:   []string{"Operação"},
		Errors: []int{http.StatusServiceUnavailable, http.StatusInternalServerError},
	}, func(ctx context.Context, _ *struct{}) (*healthResponse, error) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := pingDatabase(ctx); err != nil {
			return nil, huma.Error503ServiceUnavailable("Não foi possível confirmar a conexão com o banco.")
		}
		response := &healthResponse{}
		response.Body.Status = "ok"
		return response, nil
	})

	version := huma.NewGroup(api, apiV1)
	configureRateLimits(version, trustedProxyIP)
	registerSessionRoutes(version, sessions, publicOrigin)
	registerProductRoutes(version)
	registerPaymentRoutes(version, sessions, publicOrigin, checkout)
	return accessLog(logger, trustedProxyIP, mux)
}
