import { useListPayments } from '../../shared/api/generated'
import { formatBRL } from '../../shared/format-brl'
import { useCatalog } from '../catalog/use-catalog'
import { PaymentActions } from './payment-actions'
import { paymentHistoryKey } from './payment-queries'
import { canResumePayment, paymentStatusLabel } from './payment-status'

const date = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' })

export function PaymentHistory({ userId, onUnauthorized }: { userId: number; onUnauthorized: () => void }) {
  const payments = useListPayments({
    query: {
      queryKey: paymentHistoryKey(userId),
      select: (response) => response.data,
      gcTime: 0,
      retry: false,
    },
  })
  const catalog = useCatalog()

  return (
    <section className="grid gap-3 border-t border-line pt-4" aria-labelledby="payment-history-title">
      <h3 className="font-display text-2xl" id="payment-history-title">Histórico de pagamentos</h3>
      {payments.isPending ? (
        <p role="status" className="text-sm text-muted">Carregando seus pedidos…</p>
      ) : payments.isError ? (
        <div className="grid gap-2">
          <p role="alert" className="text-sm text-accent">
            {payments.error.status === 401 ? 'Sua sessão expirou.' : 'Não foi possível carregar o histórico.'}
          </p>
          {payments.error.status === 401 ? (
            <button className="store-action justify-self-start cursor-pointer" type="button" onClick={onUnauthorized}>
              Entrar novamente
            </button>
          ) : (
            <button className="store-action justify-self-start enabled:cursor-pointer" type="button" disabled={payments.isFetching} onClick={() => void payments.refetch()}>
              Tentar novamente
            </button>
          )}
        </div>
      ) : payments.data.length === 0 ? (
        <p className="text-sm text-muted">Você ainda não tem pedidos.</p>
      ) : (
        <ul role="list" className="grid divide-y divide-line">
          {payments.data.map((payment) => (
            <li key={payment.id} className="grid gap-1 py-3 first:pt-0 last:pb-0">
              <div className="flex justify-between gap-3">
                <p className="min-w-0 font-semibold wrap-break-word">
                  {catalog.data?.find((product) => product.id === payment.productId)?.name ?? payment.productId}
                </p>
                <p className="text-sm font-semibold whitespace-nowrap">{formatBRL(payment.amountCents)}</p>
              </div>
              <p className="text-sm" role="status">{paymentStatusLabel[payment.status]}</p>
              <p className="text-xs text-muted">
                <time dateTime={payment.createdAt}>{date.format(new Date(payment.createdAt))}</time>
                {' · '}
                {payment.source === 'pagsmile' ? 'Pagsmile (valor do pedido)' : 'Simulação'}
              </p>
              {canResumePayment(payment) && (
                <div className="mt-2">
                  <PaymentActions payment={payment} userId={userId} onUnauthorized={onUnauthorized} />
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
