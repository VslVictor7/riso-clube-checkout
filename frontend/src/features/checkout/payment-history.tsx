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
    <section className="grid gap-3" aria-labelledby="payment-history-title">
      <h2 className="font-display text-2xl" id="payment-history-title">Histórico de pagamentos</h2>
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
        <ul role="list" className="grid gap-3">
          {payments.data.map((payment) => {
            const product = catalog.data?.find((entry) => entry.id === payment.productId)
            return (
              <li key={payment.id} className="grid min-w-0 gap-3 border border-line bg-shelf p-3 sm:p-4">
                <div className="flex items-start gap-3 sm:gap-4">
                  {product?.coverUrl && (
                    <img className="aspect-[3/4] h-auto w-14 shrink-0 border border-line object-cover sm:w-18" src={product.coverUrl} alt="" width={72} height={96} loading="lazy" />
                  )}
                  <div className="grid min-w-0 flex-1 items-start gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:gap-4">
                    <div>
                      <h3 className="font-display text-lg leading-tight wrap-break-word">{product?.name ?? payment.productId}</h3>
                      <p className="mt-1 text-xs text-muted">
                        <time dateTime={payment.createdAt}>{date.format(new Date(payment.createdAt))}</time>
                        {' · '}
                        {payment.source === 'pagsmile' ? 'Pagsmile (valor do pedido)' : 'Simulação'}
                      </p>
                    </div>
                    <div className="grid justify-items-start gap-1 sm:justify-items-end sm:text-right">
                      <p className="font-semibold whitespace-nowrap">{formatBRL(payment.amountCents)}</p>
                      <p className="border border-line px-2 py-0.5 text-xs font-semibold" role="status">
                        {paymentStatusLabel[payment.status]}
                      </p>
                    </div>
                  </div>
                </div>
                {canResumePayment(payment) && (
                  <div className="border-t border-line pt-3">
                    <PaymentActions payment={payment} userId={userId} onUnauthorized={onUnauthorized} />
                  </div>
                )}
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}
