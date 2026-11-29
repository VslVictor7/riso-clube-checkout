import type { ReactNode } from 'react'
import { useGetSession } from '../../shared/api/generated'
import { LoginForm } from './login-form'

export function useSession() {
  return useGetSession({
    query: { select: (response) => response.data, retry: false },
  })
}

export function SessionPanel({ session, children, loginMessage }: { session: ReturnType<typeof useSession>; children: ReactNode; loginMessage?: string }) {
  if (session.isPending) return <p role="status" className="text-sm text-muted">Verificando sua sessão…</p>
  if (session.error?.status === 401) return <LoginForm message={loginMessage} />
  if (session.isError) {
    return (
      <div className="grid gap-3">
        <p role="alert" className="text-sm text-accent">Não foi possível verificar sua sessão.</p>
        <button className="store-action justify-self-start enabled:cursor-pointer" type="button" disabled={session.isFetching} onClick={() => void session.refetch()}>
          Tentar novamente
        </button>
      </div>
    )
  }
  return children
}
