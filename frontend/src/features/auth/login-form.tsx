import { useQueryClient } from '@tanstack/react-query'
import type { SubmitEvent } from 'react'
import { getGetSessionQueryKey, useLogin } from '../../shared/api/generated'

export function LoginForm({ message = 'Use sua conta de demonstração para entrar.' }: { message?: string }) {
  const queryClient = useQueryClient()
  const login = useLogin({
    mutation: {
      gcTime: 0,
      onSuccess: (response) => queryClient.setQueryData(getGetSessionQueryKey(), response),
    },
  })

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    login.mutate({ data: { email: String(form.get('email')), password: String(form.get('password')) } })
  }

  return (
    <form onSubmit={submit} className="grid gap-3">
      <p className="text-sm text-muted">{message}</p>
      <fieldset disabled={login.isPending} className="grid gap-3">
        <label className="grid gap-1 text-sm font-semibold">
          E-mail
          <input className="store-input" type="email" name="email" autoComplete="username" maxLength={254} required />
        </label>
        <label className="grid gap-1 text-sm font-semibold">
          Senha
          <input className="store-input" type="password" name="password" autoComplete="current-password" maxLength={128} required />
        </label>
        {login.isError && (
          <p role="alert" className="text-sm text-accent">{login.error.info?.detail ?? 'Não foi possível entrar agora. Tente novamente.'}</p>
        )}
        <button className="store-action justify-self-start enabled:cursor-pointer" type="submit">
          {login.isPending ? 'Entrando…' : 'Entrar'}
        </button>
      </fieldset>
    </form>
  )
}
