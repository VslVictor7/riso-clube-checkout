import type { PaymentStatus } from '../../shared/api/generated'

export const paymentStatusLabel: Record<PaymentStatus, string> = {
  processing: 'Pedido em processamento',
  unconfirmed: 'Pagamento sem confirmação',
  pending: 'Aguardando pagamento',
  approved: 'Pagamento aprovado',
  declined: 'Pagamento recusado',
  failed: 'Pagamento não concluído',
}
