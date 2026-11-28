package pagsmile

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
	sandboxURL       = "https://gateway-test.pagsmile.com"
	maxResponseBytes = 64 << 10
)

var (
	errTransport       = errors.New("falha de comunicação com a Pagsmile")
	errInvalidResponse = errors.New("resposta inválida da Pagsmile")
	errRejected        = errors.New("operação rejeitada pela Pagsmile")
)

// Client integra o checkout hospedado da Pagsmile no sandbox.
type Client struct {
	appID       string
	securityKey string
	notifyURL   string
	http        http.Client
	logger      *slog.Logger
}

// NewClient usa credenciais já validadas pela configuração. Um transporte nil usa o padrão do net/http.
func NewClient(appID, securityKey, notifyURL string, logger *slog.Logger, transport http.RoundTripper) *Client {
	return &Client{
		appID: appID, securityKey: securityKey, notifyURL: notifyURL, logger: logger,
		http: http.Client{
			Timeout:   8 * time.Second,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

type request struct {
	AppID     string `json:"app_id"`
	Reference string `json:"out_trade_no"`
	Timestamp string `json:"timestamp"`
}

type createRequest struct {
	request
	Method    string   `json:"method"`
	TradeType string   `json:"trade_type"`
	Amount    string   `json:"order_amount"`
	Currency  string   `json:"order_currency"`
	Subject   string   `json:"subject"`
	Content   string   `json:"content"`
	BuyerID   string   `json:"buyer_id"`
	NotifyURL string   `json:"notify_url"`
	Regions   []string `json:"regions"`
}

type reply struct {
	Code      string      `json:"code"`
	SubCode   string      `json:"sub_code"`
	ID        string      `json:"trade_no"`
	Reference string      `json:"out_trade_no"`
	Checkout  string      `json:"web_url"`
	Status    string      `json:"trade_status"`
	Amount    json.Number `json:"order_amount"` // Aceita decimal com ou sem aspas, sem arredondamento.
	Currency  string      `json:"order_currency"`
}

// Create abre um checkout Pix sem enviar dados pessoais do comprador.
func (c *Client) Create(ctx context.Context, userID, amountCents int64, reference, _ string) (payments.GatewayResult, error) {
	result, err := c.post(ctx, "/trade/create", reference, createRequest{
		request: c.requestFor(reference), Method: "PIX", TradeType: "WEB",
		Amount: fmt.Sprintf("%d.%02d", amountCents/100, amountCents%100), Currency: "BRL",
		Subject: "Zine do Riso Clube", Content: "Compra de zine independente",
		BuyerID: fmt.Sprintf("riso-%d", userID), NotifyURL: c.notifyURL, Regions: []string{"BRA"},
	})
	if err != nil {
		return payments.GatewayResult{}, err
	}
	checkout, err := url.Parse(result.Checkout)
	if err != nil || checkout.User != nil || (checkout.Scheme != "https" && checkout.Scheme != "http") {
		return payments.GatewayResult{}, errInvalidResponse
	}
	switch strings.ToLower(checkout.Host) {
	case "checkout-testv2.pagsmile.com", "checkout-test.pagsmile.com":
		// O exemplo de web_url na documentação usa HTTP; só encaminhamos o navegador por HTTPS.
		checkout.Scheme = "https"
	default:
		return payments.GatewayResult{}, errInvalidResponse
	}
	return payments.GatewayResult{ID: result.ID, Status: payments.Pending, CheckoutURL: checkout.String()}, nil
}

// Query consulta a mesma referência e valida o preço salvo pelo Riso Clube.
func (c *Client) Query(ctx context.Context, amountCents int64, reference string) (payments.GatewayStatus, error) {
	result, err := c.post(ctx, "/trade/query", reference, c.requestFor(reference))
	if err != nil {
		return payments.GatewayStatus{}, err
	}
	whole, fraction, decimal := strings.Cut(result.Amount.String(), ".")
	if result.Currency != "BRL" || whole != fmt.Sprint(amountCents/100) || (decimal && fraction == "") ||
		strings.TrimRight(fraction, "0") != strings.TrimRight(fmt.Sprintf("%02d", amountCents%100), "0") {
		return payments.GatewayStatus{}, errInvalidResponse
	}

	var status string
	switch result.Status {
	case "INITIAL", "PROCESSING":
		status = payments.Pending
	case "SUCCESS":
		status = "approved"
	case "REFUSED":
		status = "declined"
	case "CANCEL", "EXPIRED":
		status = "failed"
	default:
		return payments.GatewayStatus{}, errInvalidResponse
	}
	return payments.GatewayStatus{ID: result.ID, Status: status}, nil
}

func (c *Client) requestFor(reference string) request {
	return request{AppID: c.appID, Reference: reference, Timestamp: time.Now().UTC().Format(time.DateTime)}
}

func (c *Client) post(ctx context.Context, path, reference string, body any) (reply, error) {
	status := 0
	var failureReason, providerSubCode, responseField string
	start := time.Now()
	defer func() {
		fields := []slog.Attr{
			slog.String("gateway", "pagsmile"),
			slog.String("operation", path),
			slog.Int("provider_status", status),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			slog.String("request_id", requestlog.ID(ctx)),
		}
		level := slog.LevelInfo
		if failureReason != "" {
			level = slog.LevelWarn
			fields = append(fields, slog.String("failure_reason", failureReason))
		}
		if providerSubCode != "" {
			fields = append(fields, slog.String("provider_sub_code", providerSubCode))
		}
		if responseField != "" {
			fields = append(fields, slog.String("response_field", responseField))
		}
		c.logger.LogAttrs(ctx, level, "gateway.request", fields...)
	}()

	var payload bytes.Buffer
	if err := json.NewEncoder(&payload).Encode(body); err != nil {
		failureReason = "request_encoding_failed"
		return reply{}, errTransport
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sandboxURL+path, &payload)
	if err != nil {
		failureReason = "request_build_failed"
		return reply{}, errTransport
	}
	req.SetBasicAuth(c.appID, c.securityKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.GetBody = nil // Não permita reenvio automático do POST da criação.

	res, err := c.http.Do(req)
	if err != nil {
		failureReason = "request_failed"
		return reply{}, transportError(err)
	}
	defer res.Body.Close()
	status = res.StatusCode
	if status != http.StatusOK {
		failureReason = "unexpected_http_status"
		return reply{}, errRejected
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		failureReason = "response_read_failed"
		return reply{}, transportError(err)
	}
	if len(data) > maxResponseBytes {
		failureReason = "response_too_large"
		return reply{}, errInvalidResponse
	}
	var result reply
	if err := json.Unmarshal(data, &result); err != nil {
		failureReason = "invalid_json"
		var fieldErr *json.UnmarshalTypeError
		if errors.As(err, &fieldErr) {
			failureReason = "invalid_json_type"
			// Só registra nomes conhecidos do schema, sem valores nem mensagens do decoder.
			switch fieldErr.Field {
			case "code", "sub_code", "trade_no", "out_trade_no", "web_url", "trade_status", "order_amount", "order_currency":
				responseField = fieldErr.Field
			}
		}
		return reply{}, errInvalidResponse
	}
	if result.Code != "10000" {
		failureReason = "provider_rejected"
		// Não escreva valores arbitrários devolvidos pelo provedor.
		switch result.SubCode {
		case "not-exist", "invalid-signature", "duplicate-out_trade_no", "incorrect-credentials", "app-not-match":
			providerSubCode = result.SubCode
		}
		return reply{}, errRejected
	}
	if result.Reference != reference {
		failureReason = "reference_mismatch"
		return reply{}, errInvalidResponse
	}
	if strings.TrimSpace(result.ID) == "" {
		failureReason = "missing_trade_no"
		return reply{}, errInvalidResponse
	}
	return result, nil
}

func transportError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, context.Canceled):
		return context.Canceled
	default:
		return errTransport
	}
}
