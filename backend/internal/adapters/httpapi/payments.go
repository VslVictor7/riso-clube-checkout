package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/domain/payments"
)

const paymentsPath = "/api/payments"

type createPaymentInput struct {
	Token string `cookie:"riso_session" required:"false" hidden:"true"`
	Key   string `header:"Idempotency-Key" required:"true" pattern:"^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$" example:"compra-01" doc:"Use a mesma chave ao repetir a mesma tentativa."`
	Body  struct {
		ProductID string `json:"productId" enum:"cidade-em-risco,jardim-noturno,ruido-de-papel" example:"ruido-de-papel"`
		Scenario  string `json:"scenario" enum:"pending,approved,declined,failed" example:"approved" doc:"Cenário que o provedor deve simular."`
	}
}

// Payment é a representação HTTP da tentativa de checkout.
type Payment struct {
	ID          string    `json:"id" doc:"Referência local do pagamento."`
	ProductID   string    `json:"productId" example:"ruido-de-papel"`
	AmountCents int64     `json:"amountCents" doc:"Preço em centavos de real." example:"3990"`
	Scenario    string    `json:"scenario" enum:"pending,approved,declined,failed"`
	Source      string    `json:"source" enum:"local,sandbox" doc:"Origem da resposta simulada."`
	Status      string    `json:"status" enum:"processing,unconfirmed,pending,approved,declined,failed"`
	ProviderID  string    `json:"providerId,omitempty" doc:"ID retornado pelo provedor de simulação."`
	PixCode     string    `json:"pixCode,omitempty" doc:"Código simulado. Não pode ser pago."`
	CreatedAt   time.Time `json:"createdAt" format:"date-time"`
}

type createPaymentOutput struct {
	Status int
	Body   Payment
}

func registerPaymentRoutes(api huma.API, sessions *auth.Service, publicOrigin string, checkout *payments.Service) {
	huma.Register(api, huma.Operation{
		OperationID:   "createPayment",
		Method:        http.MethodPost,
		Path:          paymentsPath,
		Summary:       "Criar pagamento Pix simulado",
		Description:   "O servidor consulta o preço pelo produto. Repetir a chave com os mesmos dados devolve a tentativa existente. O Pix simulado não pode ser pago.",
		Tags:          []string{"Pagamentos"},
		Security:      []map[string][]string{{"sessionCookie": {}}},
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  4 << 10,
		Errors:        []int{400, 401, 403, 406, 408, 409, 413, 415, 422, 500, 502},
		Responses: map[string]*huma.Response{
			"200": {Description: "Resultado de uma tentativa já registrada."},
			"201": {Description: "Nova tentativa registrada com resultado do provedor, inclusive recusa."},
			"202": {Description: "Tentativa registrada, em processamento ou sem confirmação. Repetir a chave consulta o registro local."},
		},
		Middlewares: huma.Middlewares{noStore, sameOrigin(api, publicOrigin), requireJSON(api)},
	}, func(ctx context.Context, input *createPaymentInput) (*createPaymentOutput, error) {
		user, err := sessions.CurrentUser(ctx, input.Token)
		if err != nil {
			return nil, sessionError(err)
		}

		payment, created, err := checkout.Create(ctx, user.ID, input.Key, input.Body.ProductID, input.Body.Scenario)
		switch {
		case errors.Is(err, payments.ErrInvalidInput):
			return nil, huma.Error422UnprocessableEntity("Informe um produto e um cenário válidos.")
		case errors.Is(err, payments.ErrConflict):
			return nil, huma.Error409Conflict("Esta chave de idempotência já foi usada com outros dados.")
		case errors.Is(err, payments.ErrGateway):
			return nil, huma.Error502BadGateway("O gateway não confirmou o resultado. Reutilize a mesma chave para consultar a tentativa.")
		case err != nil:
			return nil, huma.Error500InternalServerError("Não foi possível registrar ou recuperar a tentativa.")
		}

		status := http.StatusOK
		switch {
		case payment.Status == payments.Processing || payment.Status == payments.Unconfirmed:
			status = http.StatusAccepted
		case created:
			status = http.StatusCreated
		}
		return &createPaymentOutput{Status: status, Body: Payment(payment)}, nil
	})

	responses := api.OpenAPI().Paths[paymentsPath].Post.Responses
	confirmed := responses["201"].Content["application/json"]
	confirmed.Example = map[string]any{
		"id": "SAMPLEPAYMENT", "productId": "ruido-de-papel", "amountCents": 3990,
		"scenario": "approved", "source": "local", "status": "approved", "providerId": "local-SAMPLEPAYMENT",
		"pixCode": "SIMULACAO_LOCAL_NAO_PAGAVEL_SAMPLEPAYMENT", "createdAt": "2026-11-28T12:00:00Z",
	}
	responses["200"].Content = responses["201"].Content
	responses["202"].Content = map[string]*huma.MediaType{
		"application/json": {Schema: confirmed.Schema, Example: map[string]any{
			"id": "SAMPLEPAYMENT", "productId": "ruido-de-papel", "amountCents": 3990,
			"scenario": "approved", "source": "sandbox", "status": "unconfirmed", "createdAt": "2026-11-28T12:00:00Z",
		}},
	}
}
