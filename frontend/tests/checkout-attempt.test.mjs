import { deepEqual, equal } from 'node:assert/strict'
import { test } from 'node:test'
import { readAttempt, saveAttempt } from '../src/features/checkout/attempt.ts'

test('recupera a mesma chave e cenário e ignora tentativas inválidas', () => {
  const entries = new Map()
  globalThis.sessionStorage = {
    getItem: (key) => entries.get(key) ?? null,
    setItem: (key, value) => entries.set(key, value),
    removeItem: (key) => entries.delete(key),
  }

  const key = 'riso:checkout:1:zine'
  const attempt = { key: 'checkout-test-01', scenario: 'declined' }
  saveAttempt(key, attempt)
  deepEqual(readAttempt(key), attempt)
  equal(readAttempt('riso:checkout:2:zine'), undefined)

  for (const raw of ['{"key":', '{"key":"sem espaços","scenario":"pending"}', '{"key":"abc","scenario":"unknown"}']) {
    entries.set(key, raw)
    equal(readAttempt(key), undefined)
  }
  saveAttempt(key)
  equal(entries.has(key), false)
})
