import { useQueryClient } from '@tanstack/react-query'
import { getGetSessionQueryKey, useLogout } from '../../shared/api/generated'
import { SessionPanel, useSession } from '../auth/session-panel'
import { PaymentHistory } from './payment-history'

export function OrdersPage() {
  const queryClient = useQueryClient()
  const session = useSession()
  const logout = useLogout({
    mutation: {
      onSuccess: () => queryClient.resetQueries({ queryKey: getGetSessionQueryKey(), exact: true }),
    },
  })
  const user = session.isSuccess ? session.data : undefined

  return (
    <section className="page-width grid gap-6 py-[clamp(2rem,5vw,4rem)]" aria-labelledby="orders-title">
      <header className="grid gap-2 border-b border-line pb-5">
        <a className="justify-self-start py-1.5 text-sm font-semibold text-accent underline underline-offset-4" href="/">
          <span aria-hidden="true">← </span>Voltar à vitrine
        </a>
        <h1 className="font-display text-[clamp(2.4rem,5.2vw,4rem)] leading-none tracking-[-.05em]" id="orders-title">
          Meus pedidos
        </h1>
        {user && (
          <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
            <p className="min-w-0 text-sm wrap-break-word text-muted">{user.email}</p>
            <button className="min-h-10 rounded-[.15rem] border border-line px-3 text-sm font-semibold text-accent enabled:cursor-pointer enabled:hover:border-accent disabled:opacity-70" type="button" disabled={logout.isPending} onClick={() => logout.mutate()}>
              {logout.isPending ? 'Saindo…' : 'Sair da conta'}
            </button>
          </div>
        )}
        {user && logout.isError && <p role="alert" className="text-sm text-accent">Não foi possível sair. Tente novamente.</p>}
      </header>
      <div className={user ? undefined : 'max-w-sm'}>
        <SessionPanel session={session} loginMessage="Entre para ver seus pedidos.">
          {user && !logout.isPending && (
            <PaymentHistory userId={user.id} onUnauthorized={() => void session.refetch()} />
          )}
        </SessionPanel>
      </div>
    </section>
  )
}
