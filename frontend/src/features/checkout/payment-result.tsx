import type { Payment, PaymentStatus } from '../../shared/api/generated'
import { formatBRL } from '../../shared/format-brl'

const statusLabel: Record<PaymentStatus, string> = {
  processing: 'Pedido em processamento',
  unconfirmed: 'Pagamento sem confirmação',
  pending: 'Aguardando pagamento',
  approved: 'Pagamento aprovado',
  declined: 'Pagamento recusado',
  failed: 'Pagamento não concluído',
}

export function PaymentResult({ payment }: { payment: Payment }) {
  const sandbox = payment.source === 'pagsmile'

  return (
    <section className="grid gap-4" aria-label="Resultado do pagamento">
      <div role="status">
        <p className="eyebrow">{sandbox ? 'Pagsmile · Sandbox' : 'Simulação local'}</p>
        <h4 className="mt-1 font-display text-2xl">{statusLabel[payment.status]}</h4>
        <p className="mt-1 text-sm text-muted">
          {sandbox && payment.status === 'pending' && payment.checkoutUrl
            ? 'Abra o checkout e, ao voltar, atualize o status do pedido.'
            : sandbox ? 'Este pedido foi criado em ambiente de testes.' : 'Nenhum valor foi cobrado nesta simulação.'}
        </p>
      </div>
      <dl className="grid gap-2 text-sm">
        <div className="flex justify-between gap-3">
          <dt className="text-muted">Total do pedido</dt>
          <dd className="font-bold">{formatBRL(payment.amountCents)}</dd>
        </div>
        <div className="flex flex-wrap justify-between gap-x-3">
          <dt className="text-muted">Pedido</dt>
          <dd className="min-w-0 font-mono text-xs break-all">{payment.id}</dd>
        </div>
      </dl>
    </section>
  )
}
