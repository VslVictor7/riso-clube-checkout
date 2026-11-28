import { useRef } from 'react'
import { useLogout } from '../../shared/api/generated'
import { SessionPanel, useSession } from './session-panel'

export function Account() {
  const dialog = useRef<HTMLDialogElement>(null)
  const session = useSession()
  const logout = useLogout({ mutation: { onSuccess: () => session.refetch() } })
  const user = session.isSuccess ? session.data : undefined

  return (
    <>
      <button
        aria-haspopup="dialog"
        className="min-h-10 cursor-pointer rounded-[.15rem] border border-line px-2 text-[.8rem] font-semibold whitespace-nowrap text-accent hover:border-accent xs:px-3 xs:text-sm"
        type="button"
        onClick={() => dialog.current?.showModal()}
      >
        {user ? 'Minha conta' : 'Entrar'}
      </button>
      <dialog ref={dialog} className="store-dialog" aria-labelledby="account-title">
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
                <p className="font-display text-2xl wrap-break-word">{user.email}</p>
                <p role="status" className="text-sm text-muted">Sua sessão está ativa. Você já pode comprar na vitrine.</p>
                {logout.isError && <p role="alert" className="text-sm text-accent">Não foi possível sair. Tente novamente.</p>}
                <button className="store-action justify-self-start enabled:cursor-pointer" type="button" disabled={logout.isPending} onClick={() => logout.mutate()}>
                  {logout.isPending ? 'Saindo…' : 'Sair'}
                </button>
              </>
            )}
          </SessionPanel>
        </div>
      </dialog>
    </>
  )
}
