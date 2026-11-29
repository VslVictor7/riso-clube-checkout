import { useQueryClient } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { getGetSessionQueryKey, useLogout } from '../../shared/api/generated'
import { PaymentHistory } from '../checkout/payment-history'
import { SessionPanel, useSession } from './session-panel'

export function Account() {
  const queryClient = useQueryClient()
  const dialog = useRef<HTMLDialogElement>(null)
  const [isOpen, setIsOpen] = useState(false)
  const session = useSession()
  const logout = useLogout({
    mutation: {
      onSuccess: () => {
        dialog.current?.close()
        return queryClient.resetQueries({ queryKey: getGetSessionQueryKey(), exact: true })
      },
    },
  })
  const user = session.isSuccess ? session.data : undefined

  return (
    <>
      <button
        aria-haspopup="dialog"
        className="min-h-10 cursor-pointer rounded-[.15rem] border border-line px-2 text-[.8rem] font-semibold whitespace-nowrap text-accent hover:border-accent xs:px-3 xs:text-sm"
        type="button"
        onClick={() => {
          dialog.current?.showModal()
          setIsOpen(true)
        }}
      >
        {user ? 'Minha conta' : 'Entrar'}
      </button>
      <dialog ref={dialog} className="store-dialog" aria-labelledby="account-title" onClose={() => setIsOpen(false)}>
        <div className="flex items-center justify-between gap-4 border-b border-line px-4 py-3 sm:px-6">
          <h2 className="eyebrow" id="account-title">{user ? 'Minha conta' : 'Entrar no Riso Clube'}</h2>
          <form method="dialog">
            <button className="min-h-10 cursor-pointer text-sm font-semibold underline underline-offset-4" type="submit">Fechar</button>
          </form>
        </div>
        <div className="grid gap-4 p-4 sm:p-6">
          <SessionPanel session={session}>
            {user && (
              <>
                <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                  <p className="min-w-0 text-sm wrap-break-word">{user.email}</p>
                  <button className="min-h-10 rounded-[.15rem] border border-line px-3 text-sm font-semibold text-accent enabled:cursor-pointer enabled:hover:border-accent disabled:opacity-70" type="button" disabled={logout.isPending} onClick={() => logout.mutate()}>
                    {logout.isPending ? 'Saindo…' : 'Sair da conta'}
                  </button>
                </div>
                {logout.isError && <p role="alert" className="text-sm text-accent">Não foi possível sair. Tente novamente.</p>}
                {isOpen && !logout.isPending && <PaymentHistory userId={user.id} onUnauthorized={() => void session.refetch()} />}
              </>
            )}
          </SessionPanel>
        </div>
      </dialog>
    </>
  )
}
