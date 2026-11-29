import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { createPayment, useGetCheckoutConfig, useRefreshPayment } from '../../shared/api/generated'
import type { CreatePaymentInputBody, CreatePaymentMutationError, createPaymentResponseSuccess, Payment, Product } from '../../shared/api/generated'
import { formatBRL } from '../../shared/format-brl'
import { readAttempt, saveAttempt, scenarioLabels } from './attempt'
import type { Attempt } from './attempt'
import { PaymentResult } from './payment-result'

type Props = {
  userId: number
  product: Product
  onUnauthorized: () => void
}

export function CheckoutForm({ userId, product, onUnauthorized }: Props) {
  const storageKey = `riso:checkout:${userId}:${product.id}`
  const [attempt, setAttempt] = useState(() => readAttempt(storageKey))
  const [payment, setPayment] = useState<Payment>()
  const config = useGetCheckoutConfig({ query: { select: (response) => response.data, retry: false } })
  const simulation = config.data?.mode === 'local'

  const creation = useMutation<createPaymentResponseSuccess, CreatePaymentMutationError, Attempt>({
    mutationFn: ({ key, scenario }) => createPayment(
      // O catálogo e os IDs aceitos no checkout vêm da mesma fonte no Go.
      { productId: product.id as CreatePaymentInputBody['productId'], scenario },
      { headers: { 'Idempotency-Key': key } },
    ),
    onSuccess: ({ data }) => setPayment(data),
    onError: (error) => { if (error.status === 401) onUnauthorized() },
  })
  const refresh = useRefreshPayment({
    mutation: {
      onSuccess: ({ data }) => setPayment(data),
      onError: (error) => { if (error.status === 401) onUnauthorized() },
    },
  })
  const busy = creation.isPending || refresh.isPending
  const unresolved = payment?.status === 'processing' || payment?.status === 'unconfirmed'
  const canRefresh = payment?.source === 'pagsmile' && (unresolved || payment.status === 'pending')
  const checkoutUrl = payment?.source === 'pagsmile' && payment.status === 'pending' ? payment.checkoutUrl : undefined

  function start(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || attempt || !config.data) return
    const form = new FormData(event.currentTarget)
    const scenario = simulation ? form.get('scenario') as Attempt['scenario'] : undefined
    const next = { key: crypto.randomUUID(), scenario }
    saveAttempt(storageKey, next)
    setAttempt(next)
    creation.mutate(next)
  }

  function resetAttempt() {
    saveAttempt(storageKey)
    setAttempt(undefined)
    setPayment(undefined)
    creation.reset()
    refresh.reset()
  }

  if (attempt) {
    return (
      <div className="grid gap-3">
        {payment && <PaymentResult payment={payment} />}
        {!payment && !creation.isPending && !creation.isError && (
          <p className="text-sm text-muted">Há uma tentativa nesta aba. Recupere o pedido antes de iniciar outro.</p>
        )}
        {creation.isPending && <p role="status" className="text-sm text-muted">Buscando o resultado do pedido…</p>}
        {creation.isError && (
          <p role="alert" className="text-sm text-accent">{creation.error.info?.detail ?? 'Não foi possível confirmar a resposta. Recupere a mesma tentativa.'}</p>
        )}
        {refresh.isError && (
          <p role="alert" className="text-sm text-accent">{refresh.error.info?.detail ?? 'Não foi possível atualizar o status. Tente novamente.'}</p>
        )}
        {checkoutUrl && (
          <p className="text-sm text-muted">A Pagsmile informa eventuais taxas e o total a pagar no checkout.</p>
        )}
        <div className="flex flex-wrap items-center gap-3 border-t border-line pt-4">
          {checkoutUrl && (
            <a className="store-action" href={checkoutUrl} target="_blank" rel="noopener noreferrer">
              Abrir checkout Pix <span aria-hidden="true">↗</span><span className="sr-only">(abre em nova aba)</span>
            </a>
          )}
          {!payment || (unresolved && !canRefresh) ? (
            <button className="store-action enabled:cursor-pointer" type="button" disabled={busy} onClick={() => creation.mutate(attempt)}>
              {creation.isPending ? 'Aguarde…' : 'Recuperar tentativa'}
            </button>
          ) : canRefresh ? (
            <button
              className={`${checkoutUrl ? 'min-h-11 rounded-[.15rem] border border-line px-3 text-sm font-semibold hover:border-ink disabled:opacity-70' : 'store-action'} enabled:cursor-pointer`}
              type="button"
              disabled={busy}
              onClick={() => refresh.mutate({ id: payment.id })}
            >
              {refresh.isPending ? 'Atualizando…' : 'Atualizar status'}
            </button>
          ) : (
            <button className="store-action enabled:cursor-pointer" type="button" disabled={busy} onClick={resetAttempt}>Nova tentativa</button>
          )}
        </div>
        {!payment && (creation.error?.status === 409 || creation.error?.status === 422) && (
          <button className="justify-self-start text-sm underline enabled:cursor-pointer" type="button" disabled={busy} onClick={resetAttempt}>Descartar tentativa</button>
        )}
      </div>
    )
  }

  if (config.isPending) return <p role="status" className="text-sm text-muted">Carregando o modo de pagamento…</p>
  if (config.isError) {
    return (
      <div className="grid gap-3">
        <p role="alert" className="text-sm text-accent">Não foi possível carregar o modo de pagamento.</p>
        <button className="store-action justify-self-start enabled:cursor-pointer" type="button" disabled={config.isFetching} onClick={() => void config.refetch()}>
          Tentar novamente
        </button>
      </div>
    )
  }

  return (
    <form onSubmit={start} className="grid gap-3">
      <p className="text-sm text-muted">
        {simulation
          ? 'Simulação local: escolha o resultado que deseja testar. Nenhum valor será cobrado.'
          : 'Você vai iniciar um Pix no sandbox. A Pagsmile informa eventuais taxas e o total a pagar no checkout.'}
      </p>
      {simulation && (
        <label className="grid gap-1 text-sm font-semibold">
          Cenário da simulação
          <select className="store-input appearance-auto" name="scenario" defaultValue="approved">
            {Object.entries(scenarioLabels).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
        </label>
      )}
      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line pt-3">
        <p className="grid text-sm text-muted">
          {simulation ? 'Total do pedido' : 'Valor do pedido'}
          <strong className="text-base text-ink">{formatBRL(product.priceCents)}</strong>
        </p>
        <button className="store-action enabled:cursor-pointer" type="submit">
          {simulation ? 'Simular pagamento Pix' : 'Iniciar pagamento Pix'}
        </button>
      </div>
    </form>
  )
}
