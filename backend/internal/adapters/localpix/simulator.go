package localpix

import (
	"context"

	"riso-clube-checkout/internal/domain/payments"
)

// Create simula o resultado de um Pix sem acessar a rede.
func Create(_ context.Context, _, _ int64, reference, scenario string) (payments.GatewayResult, error) {
	return payments.GatewayResult{
		ID:      "local-" + reference,
		Status:  scenario,
		PixCode: "SIMULACAO_LOCAL_NAO_PAGAVEL_" + reference,
	}, nil
}
