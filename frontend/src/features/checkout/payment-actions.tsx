import { useQueryClient } from '@tanstack/react-query'
import { useRefreshPayment } from '../../shared/api/generated'
import type { Payment, listPaymentsResponseSuccess } from '../../shared/api/generated'
import { paymentDetailKey, paymentHistoryKey } from './payment-queries'

type Props = {
  payment: Payment
  userId: number
  onUnauthorized: () => void
}

export function PaymentActions({ payment, userId, onUnauthorized }: Props) {
  const queryClient = useQueryClient()
  const checkoutUrl = payment.status === 'pending' ? payment.checkoutUrl : undefined
  const refresh = useRefreshPayment({
    mutation: {
      onSuccess: async (response) => {
        const history = paymentHistoryKey(userId)
        const detail = paymentDetailKey(userId, payment.id)
        await Promise.all([
          queryClient.cancelQueries({ queryKey: history, exact: true }),
          queryClient.cancelQueries({ queryKey: detail, exact: true }),
        ])
        // A resposta já traz o estado persistido. Atualize só os caches que estão em uso.
        queryClient.setQueryData<listPaymentsResponseSuccess>(history, (previous) => previous && ({
          ...previous,
          data: previous.data.map((row) => row.id === payment.id ? response.data : row),
        }))
        queryClient.setQueryData(detail, (previous) => previous === undefined ? undefined : response)
      },
      onError: (error) => { if (error.status === 401) onUnauthorized() },
    },
  })

  return (
    <div className="grid gap-2">
      {checkoutUrl && <p className="text-sm text-muted">A Pagsmile informa eventuais taxas e o total a pagar no checkout.</p>}
      {refresh.isError && (
        <p role="alert" className="text-sm text-accent">{refresh.error.info?.detail ?? 'Não foi possível atualizar o status. Tente novamente.'}</p>
      )}
      <div className="flex flex-wrap items-center gap-3">
        {checkoutUrl && (
          <a className="store-action" href={checkoutUrl} target="_blank" rel="noopener noreferrer">
            Abrir checkout Pix <span aria-hidden="true">↗</span><span className="sr-only">(abre em nova aba)</span>
          </a>
        )}
        <button
          className={`${checkoutUrl ? 'min-h-11 rounded-[.15rem] border border-line px-3 text-sm font-semibold hover:border-ink disabled:opacity-70' : 'store-action'} enabled:cursor-pointer`}
          type="button"
          disabled={refresh.isPending}
          onClick={() => refresh.mutate({ id: payment.id })}
        >
          {refresh.isPending ? 'Atualizando…' : 'Atualizar status'}
        </button>
      </div>
    </div>
  )
}
