package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"riso-clube-checkout/internal/domain/auth"
	"riso-clube-checkout/internal/domain/catalog"
	"riso-clube-checkout/internal/domain/payments"
)

const (
	paymentsPath      = "/payments"
	paymentDetailPath = paymentsPath + "/{id}"
	paymentStatusPath = paymentDetailPath + "/refresh"
)

type catalogProductID string

func (catalogProductID) Schema(_ huma.Registry) *huma.Schema {
	products := catalog.List()
	ids := make([]any, len(products))
	for i, product := range products {
		ids[i] = product.ID
	}
	return &huma.Schema{Type: huma.TypeString, Enum: ids}
}

type createPaymentInput struct {
	Token string `cookie:"riso_session" required:"false" hidden:"true"`
	Key   string `header:"Idempotency-Key" required:"true" pattern:"^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$" example:"compra-01" doc:"Use a mesma chave ao repetir a mesma tentativa."`
	Body  struct {
		ProductID catalogProductID `json:"productId" example:"ruido-de-papel" doc:"ID retornado em GET /api/v1/products."`
		Scenario  string           `json:"scenario,omitempty" enum:"pending,approved,declined,failed" doc:"Obrigatório no modo local; omita para criar um checkout Pagsmile."`
	}
}

// Payment é a representação HTTP da tentativa de checkout.
type Payment struct {
	ID          string    `json:"id" doc:"Referência local do pagamento."`
	ProductID   string    `json:"productId" example:"ruido-de-papel"`
	AmountCents int64     `json:"amountCents" doc:"Preço em centavos de real." example:"4000"`
	Scenario    string    `json:"scenario,omitempty" enum:"pending,approved,declined,failed" doc:"Cenário das simulações local e legada."`
	Source      string    `json:"source" enum:"local,sandbox,pagsmile" doc:"Origem do pagamento; sandbox identifica simulações legadas."`
	Status      string    `json:"status" enum:"processing,unconfirmed,pending,approved,declined,failed"`
	ProviderID  string    `json:"providerId,omitempty" doc:"ID retornado pelo provedor; na Pagsmile, corresponde a trade_no."`
	PixCode     string    `json:"pixCode,omitempty" doc:"Código das simulações local e legada. Não pode ser pago."`
	CheckoutURL string    `json:"checkoutUrl,omitempty" format:"uri" doc:"Link HTTPS do checkout hospedado no sandbox da Pagsmile, quando retornado na criação."`
	CreatedAt   time.Time `json:"createdAt" format:"date-time"`
}

type paymentDetailInput struct {
	Token string `cookie:"riso_session" required:"false" hidden:"true"`
	ID    string `path:"id" doc:"Referência local retornada na criação ou no histórico." example:"SAMPLEPAYMENT"`
}

type paymentDetailOutput struct {
	Body Payment
}

type createPaymentOutput struct {
	Status int
	Body   Payment
}

type paymentHistoryOutput struct {
	Body []Payment `nullable:"false"`
}

type checkoutConfigOutput struct {
	Body struct {
		Mode string `json:"mode" enum:"local,pagsmile" example:"local" doc:"Modo ativo para novos pagamentos Pix."`
	}
}

func registerPaymentRoutes(api huma.API, sessions *auth.Service, publicOrigin string, checkout *payments.Service) {
	huma.Register(api, huma.Operation{
		OperationID: "getCheckoutConfig",
		Method:      http.MethodGet,
		Path:        paymentsPath + "/config",
		Summary:     "Consultar o modo do checkout",
		Description: "Informa se novos pagamentos devem usar um cenário de simulação local ou o checkout hospedado da Pagsmile.",
		Tags:        []string{"Pagamentos"},
		Middlewares: huma.Middlewares{noStore},
	}, func(_ context.Context, _ *struct{}) (*checkoutConfigOutput, error) {
		response := &checkoutConfigOutput{}
		response.Body.Mode = checkout.Mode()
		return response, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "createPayment",
		Method:        http.MethodPost,
		Path:          paymentsPath,
		Summary:       "Criar checkout Pix",
		Description:   "O servidor define o preço pelo produto. Repetir a chave com os mesmos dados devolve a tentativa existente. No modo local, informe um cenário para gerar um Pix não pagável; no modo Pagsmile, omita o cenário para abrir um checkout hospedado no sandbox. O link do checkout não confirma o pagamento.",
		Tags:          []string{"Pagamentos"},
		Security:      []map[string][]string{{"sessionCookie": {}}},
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  4 << 10,
		Errors:        []int{400, 401, 403, 406, 408, 409, 413, 415, 422, 500, 502},
		Responses: map[string]*huma.Response{
			"200": {Description: "Resultado de uma tentativa já registrada."},
			"201": {Description: "Nova tentativa com o resultado da simulação ou o link do checkout Pagsmile."},
			"202": {Description: "Tentativa registrada, em processamento ou sem confirmação. Repetir a chave consulta o registro local."},
		},
		Middlewares: huma.Middlewares{noStore, sameOrigin(api, publicOrigin), requireJSON(api)},
	}, func(ctx context.Context, input *createPaymentInput) (*createPaymentOutput, error) {
		user, err := sessions.CurrentUser(ctx, input.Token)
		if err != nil {
			return nil, sessionError(err)
		}

		payment, created, err := checkout.Create(ctx, user.ID, input.Key, string(input.Body.ProductID), input.Body.Scenario)
		switch {
		case errors.Is(err, payments.ErrInvalidInput):
			return nil, huma.Error422UnprocessableEntity("Informe um produto válido. Inclua scenario no modo local e omita no modo Pagsmile.")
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

	createSpec := api.OpenAPI().Paths[apiV1+paymentsPath].Post
	createSpec.RequestBody.Content["application/json"].Examples = map[string]*huma.Example{
		"local":    {Summary: "Simulação local aprovada", Value: map[string]string{"productId": "ruido-de-papel", "scenario": "approved"}},
		"pagsmile": {Summary: "Checkout hospedado no sandbox", Value: map[string]string{"productId": "ruido-de-papel"}},
	}
	responses := createSpec.Responses
	localExample := map[string]any{
		"id": "SAMPLEPAYMENT", "productId": "ruido-de-papel", "amountCents": 4000,
		"scenario": "approved", "source": "local", "status": "approved", "providerId": "local-SAMPLEPAYMENT",
		"pixCode": "SIMULACAO_LOCAL_NAO_PAGAVEL_SAMPLEPAYMENT", "createdAt": "2026-11-28T12:00:00Z",
	}
	pagsmileExample := map[string]any{
		"id": "SAMPLEPAYMENT", "productId": "ruido-de-papel", "amountCents": 4000,
		"source": "pagsmile", "status": "pending", "providerId": "202611281200001",
		"checkoutUrl": "https://checkout-testv2.pagsmile.com/?prepay_id=example", "createdAt": "2026-11-28T12:00:00Z",
	}
	confirmed := responses["201"].Content["application/json"]
	confirmed.Examples = map[string]*huma.Example{
		"local":    {Summary: "Simulação local aprovada", Value: localExample},
		"pagsmile": {Summary: "Aguardando pagamento no checkout hospedado", Value: pagsmileExample},
	}
	responses["200"].Content = responses["201"].Content
	responses["202"].Content = map[string]*huma.MediaType{
		"application/json": {Schema: confirmed.Schema, Example: map[string]any{
			"id": "SAMPLEPAYMENT", "productId": "ruido-de-papel", "amountCents": 4000,
			"source": "pagsmile", "status": "unconfirmed", "createdAt": "2026-11-28T12:00:00Z",
		}},
	}

	huma.Register(api, huma.Operation{
		OperationID: "listPayments",
		Method:      http.MethodGet,
		Path:        paymentsPath,
		Summary:     "Listar histórico de pagamentos",
		Description: "Retorna apenas os pagamentos da conta autenticada, do mais recente ao mais antigo. Uma conta sem pagamentos recebe uma lista vazia.",
		Tags:        []string{"Pagamentos"},
		Security:    []map[string][]string{{"sessionCookie": {}}},
		Errors:      []int{401, 406, 500},
		Middlewares: huma.Middlewares{noStore},
	}, func(ctx context.Context, input *sessionInput) (*paymentHistoryOutput, error) {
		user, err := sessions.CurrentUser(ctx, input.Token)
		if err != nil {
			return nil, sessionError(err)
		}
		history, err := checkout.List(ctx, user.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("Não foi possível listar os pagamentos.")
		}
		body := make([]Payment, len(history))
		for i, payment := range history {
			body[i] = Payment(payment)
		}
		return &paymentHistoryOutput{Body: body}, nil
	})
	api.OpenAPI().Paths[apiV1+paymentsPath].Get.Responses["200"].Content["application/json"].Examples = map[string]*huma.Example{
		"com-pagamentos": {Summary: "Histórico com pagamentos", Value: []any{pagsmileExample}},
		"sem-pagamentos": {Summary: "Conta sem pagamentos", Value: []Payment{}},
	}

	huma.Register(api, huma.Operation{
		OperationID: "getPayment",
		Method:      http.MethodGet,
		Path:        paymentDetailPath,
		Summary:     "Consultar pagamento da conta",
		Description: "Retorna a tentativa salva localmente, sem chamar o gateway. IDs inexistentes e pagamentos de outra conta retornam 404.",
		Tags:        []string{"Pagamentos"},
		Security:    []map[string][]string{{"sessionCookie": {}}},
		Errors:      []int{401, 404, 406, 500},
		Middlewares: huma.Middlewares{noStore},
	}, func(ctx context.Context, input *paymentDetailInput) (*paymentDetailOutput, error) {
		user, err := sessions.CurrentUser(ctx, input.Token)
		if err != nil {
			return nil, sessionError(err)
		}
		payment, err := checkout.Get(ctx, user.ID, input.ID)
		if errors.Is(err, payments.ErrNotFound) {
			return nil, huma.Error404NotFound("Pagamento não encontrado.")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Não foi possível consultar o pagamento.")
		}
		return &paymentDetailOutput{Body: Payment(payment)}, nil
	})
	api.OpenAPI().Paths[apiV1+paymentDetailPath].Get.Responses["200"].Content["application/json"].Examples = confirmed.Examples

	huma.Register(api, huma.Operation{
		OperationID: "refreshPayment",
		Method:      http.MethodPost,
		Path:        paymentStatusPath,
		Summary:     "Atualizar status do pagamento Pagsmile",
		Description: "Consulta o sandbox para um pagamento pendente ou sem confirmação da própria conta e salva o status confirmado. " +
			"Para simulações, pagamentos finalizados e criações ainda em andamento, apenas devolve o estado local. " +
			"Em caso de falha na consulta, preserva o estado salvo.",
		Tags:        []string{"Pagamentos"},
		Security:    []map[string][]string{{"sessionCookie": {}}},
		Errors:      []int{401, 403, 404, 406, 500, 502, 503},
		Middlewares: huma.Middlewares{noStore, sameOrigin(api, publicOrigin)},
	}, func(ctx context.Context, input *paymentDetailInput) (*paymentDetailOutput, error) {
		user, err := sessions.CurrentUser(ctx, input.Token)
		if err != nil {
			return nil, sessionError(err)
		}
		payment, err := checkout.Refresh(ctx, user.ID, input.ID)
		switch {
		case errors.Is(err, payments.ErrNotFound):
			return nil, huma.Error404NotFound("Pagamento não encontrado.")
		case errors.Is(err, payments.ErrGateway):
			return nil, huma.Error502BadGateway("A Pagsmile não confirmou o status. Tente consultar novamente mais tarde.")
		case errors.Is(err, payments.ErrUnavailable):
			return nil, huma.Error503ServiceUnavailable("Este ambiente não está configurado para consultar a Pagsmile.")
		case err != nil:
			return nil, huma.Error500InternalServerError("Não foi possível atualizar o pagamento.")
		}
		return &paymentDetailOutput{Body: Payment(payment)}, nil
	})
	api.OpenAPI().Paths[apiV1+paymentStatusPath].Post.Responses["200"].Content["application/json"].Example = pagsmileExample
}
