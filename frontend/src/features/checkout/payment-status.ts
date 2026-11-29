import type { Payment, PaymentStatus } from '../../shared/api/generated'

export const paymentStatusLabel: Record<PaymentStatus, string> = {
  processing: 'Pedido em processamento',
  unconfirmed: 'Pagamento sem confirmação',
  pending: 'Aguardando pagamento',
  approved: 'Pagamento aprovado',
  declined: 'Pagamento recusado',
  failed: 'Pagamento não concluído',
}

export function canResumePayment(payment: Payment | undefined): payment is Payment & {
  source: 'pagsmile'
  status: 'pending' | 'unconfirmed' | 'processing'
} {
  return payment?.source === 'pagsmile' &&
    (payment.status === 'pending' || payment.status === 'unconfirmed' || payment.status === 'processing')
}
