package payments

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"riso-clube-checkout/internal/domain/catalog"
)

var (
	ErrInvalidInput = errors.New("produto ou cenário inválido")
	ErrConflict     = errors.New("chave de idempotência usada com outros dados")
	ErrGateway      = errors.New("não foi possível obter uma resposta válida do gateway")
	ErrNotFound     = errors.New("pagamento não encontrado")
	ErrUnavailable  = errors.New("consulta à Pagsmile indisponível neste modo")
)

const (
	Processing     = "processing"
	Unconfirmed    = "unconfirmed"
	Pending        = "pending"
	SourcePagsmile = "pagsmile"
)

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
	CheckoutURL string
	CreatedAt   time.Time
}

// EffectiveStatus sinaliza tentativas interrompidas antes de gravar um resultado.
func (p Payment) EffectiveStatus() string {
	// ponytail: reservas interrompidas podem ser reconciliadas sob demanda, sem worker.
	if p.Status == Processing && time.Since(p.CreatedAt) >= 30*time.Second {
		return Unconfirmed
	}
	return p.Status
}

// GatewayResult contém os dados retornados na criação do checkout.
type GatewayResult struct {
	ID          string
	Status      string
	PixCode     string
	CheckoutURL string
}

// GatewayStatus contém o identificador e o estado confirmados por uma consulta.
type GatewayStatus struct {
	ID     string
	Status string
}

// Store persiste tentativas e consulta os pagamentos de uma conta.
type Store interface {
	Reserve(ctx context.Context, userID int64, key string, payment Payment) (saved Payment, reserved bool, err error)
	FindByKey(ctx context.Context, userID int64, key string) (Payment, error)
	Finish(ctx context.Context, id string, result GatewayResult) (Payment, error)
	ListByUser(ctx context.Context, userID int64) ([]Payment, error)
	FindByUser(ctx context.Context, userID int64, id string) (Payment, error)
	ApplyStatus(ctx context.Context, userID int64, id string, result GatewayStatus) (Payment, error)
}

// Service coordena o checkout entre o catálogo, o banco e o gateway.
type Service struct {
	store  Store
	source string
	create func(ctx context.Context, userID, amountCents int64, reference, scenario string) (GatewayResult, error)
	query  func(ctx context.Context, amountCents int64, reference string) (GatewayStatus, error)
}

// New conecta o fluxo de checkout aos adaptadores.
func New(store Store, source string,
	create func(context.Context, int64, int64, string, string) (GatewayResult, error),
	query func(context.Context, int64, string) (GatewayStatus, error),
) *Service {
	return &Service{store: store, source: source, create: create, query: query}
}

// Mode informa qual fluxo o comprador deve usar para iniciar um Pix.
func (s *Service) Mode() string {
	return s.source
}

// Create só chama o gateway se este pedido conseguiu a reserva no banco.
func (s *Service) Create(ctx context.Context, userID int64, key, productID, scenario string) (Payment, bool, error) {
	product, ok := catalog.Find(productID)
	if !ok || (scenario != "" && !validScenario(scenario)) {
		return Payment{}, false, ErrInvalidInput
	}

	var payment Payment
	var reserved bool
	var err error
	isSimulation := s.source != SourcePagsmile
	if isSimulation == (scenario != "") {
		payment, reserved, err = s.store.Reserve(ctx, userID, key, Payment{
			ID: rand.Text(), ProductID: product.ID, AmountCents: product.PriceCents,
			Scenario: scenario, Source: s.source,
		})
	} else {
		// Uma troca de gateway não invalida a repetição de um pedido já salvo.
		payment, err = s.store.FindByKey(ctx, userID, key)
		if errors.Is(err, ErrNotFound) {
			return Payment{}, false, ErrInvalidInput
		}
	}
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

	result, gatewayErr := s.create(ctx, userID, payment.AmountCents, payment.ID, payment.Scenario)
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
	if gatewayErr != nil && payment.Status == Unconfirmed &&
		!errors.Is(gatewayErr, context.DeadlineExceeded) && !errors.Is(gatewayErr, context.Canceled) {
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

// Refresh consulta o provedor apenas para um Pix Pagsmile ainda sem resultado final.
func (s *Service) Refresh(ctx context.Context, userID int64, id string) (Payment, error) {
	payment, err := s.Get(ctx, userID, id)
	if err != nil {
		return Payment{}, err
	}
	if payment.Source != SourcePagsmile || (payment.Status != Pending && payment.Status != Unconfirmed) {
		return payment, nil
	}
	if s.query == nil {
		return Payment{}, ErrUnavailable
	}

	result, err := s.query(ctx, payment.AmountCents, payment.ID)
	if err != nil || (payment.ProviderID != "" && payment.ProviderID != result.ID) {
		return Payment{}, ErrGateway
	}
	payment, err = s.store.ApplyStatus(ctx, userID, payment.ID, result)
	if err != nil {
		return Payment{}, err
	}
	// Uma publicação concorrente do resultado da criação pode ter vinculado o ID nesse intervalo.
	if payment.ProviderID != result.ID {
		return Payment{}, ErrGateway
	}
	return payment, nil
}

func validScenario(scenario string) bool {
	switch scenario {
	case Pending, "approved", "declined", "failed":
		return true
	default:
		return false
	}
}
