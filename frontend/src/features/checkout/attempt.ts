import type { CreatePaymentInputBodyScenario } from '../../shared/api/generated'

export const scenarioLabels = {
  approved: 'Aprovado',
  pending: 'Pendente',
  declined: 'Recusado',
  failed: 'Falhou',
} satisfies Record<CreatePaymentInputBodyScenario, string>

export type Attempt = {
  key: string
  scenario?: CreatePaymentInputBodyScenario
}

const validKey = /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$/

// A chave e o cenário ficam na aba para recuperar a tentativa mesmo após recarregar.
export function readAttempt(storageKey: string): Attempt | undefined {
  try {
    const raw = sessionStorage.getItem(storageKey)
    if (!raw) return
    const saved = JSON.parse(raw) as Partial<Attempt> | null
    if (typeof saved?.key === 'string' && validKey.test(saved.key) &&
        (saved.scenario === undefined || Object.hasOwn(scenarioLabels, saved.scenario))) {
      return { key: saved.key, scenario: saved.scenario }
    }
  } catch {
    // A sessão de compra ainda pode funcionar em memória se o navegador bloquear o armazenamento.
  }
}

export function saveAttempt(storageKey: string, attempt?: Attempt) {
  try {
    if (attempt) {
      sessionStorage.setItem(storageKey, JSON.stringify(attempt))
    } else {
      sessionStorage.removeItem(storageKey)
    }
  } catch {
    // O checkout mantém a chave em memória enquanto o formulário estiver aberto.
  }
}
