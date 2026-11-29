import { equal } from 'node:assert/strict'
import { test } from 'node:test'
import { canResumePayment } from '../src/features/checkout/payment-status.ts'

test('só retoma pedidos Pagsmile ainda em andamento', () => {
  for (const status of ['pending', 'processing', 'unconfirmed']) {
    equal(canResumePayment({ source: 'pagsmile', status }), true)
    equal(canResumePayment({ source: 'local', status }), false)
    equal(canResumePayment({ source: 'sandbox', status }), false)
  }
  for (const status of ['approved', 'declined', 'failed']) {
    equal(canResumePayment({ source: 'pagsmile', status }), false)
  }
  equal(canResumePayment(undefined), false)
})
