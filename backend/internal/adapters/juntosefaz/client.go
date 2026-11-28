package juntosefaz

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"riso-clube-checkout/internal/domain/payments"
	"riso-clube-checkout/internal/requestlog"
)

const (
	sandboxURL       = "https://www.juntosefaz.com.br/gateway/api/v1"
	maxResponseBytes = 64 << 10
)

var (
	ErrInvalidInput    = errors.New("dados inválidos para o Juntos Se Faz")
	ErrInvalidResponse = errors.New("resposta inválida do Juntos Se Faz")
	ErrTransport       = errors.New("falha de comunicação com o Juntos Se Faz")
)

// HTTPError guarda o código devolvido pelo provedor sem expor o corpo da resposta.
type HTTPError struct {
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("Juntos Se Faz respondeu HTTP %d", e.StatusCode)
}

// Status é o resultado simulado de um pagamento no staging.
type Status string

const (
	Pending  Status = "pending"
	Approved Status = "approved"
	Declined Status = "declined"
	Failed   Status = "failed"
)

func (s Status) valid() bool {
	switch s {
	case Pending, Approved, Declined, Failed:
		return true
	}
	return false
}

// Payment representa os dados devolvidos pelo sandbox. PixCode não é pagável.
type Payment struct {
	ID      string `json:"id"`
	Status  Status `json:"status"`
	PixCode string `json:"pix_code"`
}

// Client cria e consulta pagamentos no staging do Juntos Se Faz.
type Client struct {
	token  string
	http   http.Client
	logger *slog.Logger
}

// NewClient configura o cliente. Um transporte nil usa o padrão do net/http.
// A conexão só ocorre em CreatePix ou GetPayment.
func NewClient(token string, logger *slog.Logger, transport http.RoundTripper) (*Client, error) {
	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return nil, fmt.Errorf("%w: token Bearer ausente ou inválido", ErrInvalidInput)
	}
	return &Client{
		token: token,
		http: http.Client{
			Timeout:   8 * time.Second,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		logger: logger,
	}, nil
}

// CreatePayment adapta o contrato de criação do checkout para a API do sandbox.
func (c *Client) CreatePayment(ctx context.Context, amountCents int64, reference, scenario string) (payments.GatewayResult, error) {
	result, err := c.CreatePix(ctx, amountCents, reference, Status(scenario))
	return payments.GatewayResult{ID: result.ID, Status: string(result.Status), PixCode: result.PixCode}, err
}

// CreatePix solicita um Pix simulado para uma referência definida pela aplicação.
func (c *Client) CreatePix(ctx context.Context, amountCents int64, reference string, scenario Status) (Payment, error) {
	if amountCents <= 0 || strings.TrimSpace(reference) == "" || !scenario.valid() {
		return Payment{}, ErrInvalidInput
	}

	var body bytes.Buffer
	err := json.NewEncoder(&body).Encode(struct {
		Amount    json.Number `json:"amount"`
		Currency  string      `json:"currency"`
		Reference string      `json:"reference"`
		Method    string      `json:"method"`
		Status    Status      `json:"status"`
	}{
		// O sandbox espera um número em reais. Formatar os centavos evita arredondamento em ponto flutuante.
		Amount:    json.Number(fmt.Sprintf("%d.%02d", amountCents/100, amountCents%100)),
		Currency:  "BRL",
		Reference: reference,
		Method:    "pix",
		Status:    scenario,
	})
	if err != nil {
		return Payment{}, err
	}
	return c.request(ctx, http.MethodPost, "", &body)
}

// GetPayment consulta a resposta simulada para um ID externo salvo pela aplicação.
// O staging não persiste o estado do pagamento.
func (c *Client) GetPayment(ctx context.Context, id string) (Payment, error) {
	if strings.TrimSpace(id) == "" || id == "." || id == ".." {
		return Payment{}, ErrInvalidInput
	}
	return c.request(ctx, http.MethodGet, id, nil)
}

func (c *Client) request(ctx context.Context, method, id string, body io.Reader) (_ Payment, resultErr error) {
	endpoint := sandboxURL + "/payments"
	wantStatus := http.StatusCreated
	if method == http.MethodGet {
		endpoint += "/" + url.PathEscape(id)
		wantStatus = http.StatusOK
	}

	status := 0
	start := time.Now()
	defer func() {
		fields := []slog.Attr{
			slog.String("gateway", "juntos_se_faz"),
			slog.String("method", method),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			slog.String("request_id", requestlog.ID(ctx)),
		}
		if status != 0 {
			fields = append(fields, slog.Int("provider_status", status))
		}
		level := slog.LevelInfo
		if resultErr != nil {
			level = slog.LevelWarn
			fields = append(fields, slog.String("error", resultErr.Error()))
		}
		c.logger.LogAttrs(ctx, level, "gateway.request", fields...)
	}()

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return Payment{}, ErrTransport
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
		// A criação não oferece idempotência no provedor; não disponibilize o corpo para reenvio.
		req.GetBody = nil
	}

	res, err := c.http.Do(req)
	if err != nil {
		return Payment{}, transportError(err)
	}
	defer res.Body.Close()
	status = res.StatusCode
	if status != wantStatus {
		return Payment{}, &HTTPError{StatusCode: status}
	}

	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return Payment{}, transportError(err)
	}
	var result struct {
		Payment
		Environment string `json:"environment"`
		Simulated   bool   `json:"simulated"`
	}
	if len(data) > maxResponseBytes || json.Unmarshal(data, &result) != nil {
		return Payment{}, ErrInvalidResponse
	}
	if result.Environment != "staging" || !result.Simulated || !result.Status.valid() || strings.TrimSpace(result.ID) == "" {
		return Payment{}, ErrInvalidResponse
	}
	if (method == http.MethodGet && result.ID != id) ||
		(method == http.MethodPost && strings.TrimSpace(result.PixCode) == "") {
		return Payment{}, ErrInvalidResponse
	}
	return result.Payment, nil
}

func transportError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, context.Canceled):
		return context.Canceled
	}
	return ErrTransport
}
