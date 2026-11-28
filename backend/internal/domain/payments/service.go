package payments

import (
	"context"
	"crypto/rand"
	"errors"
	"time"
)

var (
	ErrInvalidInput = errors.New("produto ou cenário inválido")
	ErrConflict     = errors.New("chave de idempotência usada com outros dados")
	ErrGateway      = errors.New("não foi possível obter uma resposta válida do gateway")
	ErrNotFound     = errors.New("pagamento não encontrado")
)

const (
	Processing  = "processing"
	Unconfirmed = "unconfirmed"
)

var catalogPrices = map[string]int64{
	"cidade-em-risco": 1890,
	"jardim-noturno":  2490,
	"ruido-de-papel":  3990,
}

// Payment é o resultado persistido da tentativa de checkout.
type Payment struct {
	ID          string
	ProductID   string
	AmountCents int64
	Scenario    string
	Source      string
	Status      string
	ProviderID  string
	PixCode     string
	CreatedAt   time.Time
}

// EffectiveStatus sinaliza tentativas interrompidas antes de gravar um resultado.
func (p Payment) EffectiveStatus() string {
	// ponytail: sem reconciliação automática; o sandbox não confirma a criação pela referência.
	if p.Status == Processing && time.Since(p.CreatedAt) >= 30*time.Second {
		return Unconfirmed
	}
	return p.Status
}

// GatewayResult contém os dados retornados pela simulação.
type GatewayResult struct {
	ID      string
	Status  string
	PixCode string
}

// Store persiste tentativas e consulta os pagamentos de uma conta.
type Store interface {
	Reserve(ctx context.Context, userID int64, key string, payment Payment) (saved Payment, reserved bool, err error)
	Finish(ctx context.Context, id string, result GatewayResult) (Payment, error)
	ListByUser(ctx context.Context, userID int64) ([]Payment, error)
	FindByUser(ctx context.Context, userID int64, id string) (Payment, error)
}

// Service coordena o checkout entre o catálogo, o banco e o gateway.
type Service struct {
	store  Store
	source string
	create func(ctx context.Context, amountCents int64, reference, scenario string) (GatewayResult, error)
}

// New conecta o fluxo de checkout aos adaptadores.
func New(store Store, source string, create func(context.Context, int64, string, string) (GatewayResult, error)) *Service {
	return &Service{store: store, source: source, create: create}
}

// Create só chama o gateway se este pedido conseguiu a reserva no banco.
func (s *Service) Create(ctx context.Context, userID int64, key, productID, scenario string) (Payment, bool, error) {
	price, ok := catalogPrices[productID]
	if !ok || !validScenario(scenario) {
		return Payment{}, false, ErrInvalidInput
	}

	payment, reserved, err := s.store.Reserve(ctx, userID, key, Payment{
		ID: rand.Text(), ProductID: productID, AmountCents: price,
		Scenario: scenario, Source: s.source,
	})
	if err != nil {
		return Payment{}, false, err
	}
	if !reserved {
		if payment.ProductID != productID || payment.Scenario != scenario {
			return Payment{}, false, ErrConflict
		}
		payment.Status = payment.EffectiveStatus()
		return payment, false, nil
	}

	result, gatewayErr := s.create(ctx, payment.AmountCents, payment.ID, payment.Scenario)
	if gatewayErr != nil {
		result = GatewayResult{Status: Unconfirmed}
	}

	// Persiste o resultado mesmo se o navegador fechar a conexão durante a chamada.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	payment, err = s.store.Finish(saveCtx, payment.ID, result)
	if err != nil {
		return Payment{}, false, err
	}
	if gatewayErr != nil && !errors.Is(gatewayErr, context.DeadlineExceeded) && !errors.Is(gatewayErr, context.Canceled) {
		return payment, true, ErrGateway
	}
	return payment, true, nil
}

// List retorna o histórico da conta em ordem decrescente de criação.
func (s *Service) List(ctx context.Context, userID int64) ([]Payment, error) {
	history, err := s.store.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range history {
		history[i].Status = history[i].EffectiveStatus()
	}
	return history, nil
}

// Get consulta uma tentativa da conta, sem alterar seu estado.
func (s *Service) Get(ctx context.Context, userID int64, id string) (Payment, error) {
	payment, err := s.store.FindByUser(ctx, userID, id)
	if err != nil {
		return Payment{}, err
	}
	payment.Status = payment.EffectiveStatus()
	return payment, nil
}

func validScenario(scenario string) bool {
	switch scenario {
	case "pending", "approved", "declined", "failed":
		return true
	default:
		return false
	}
}
