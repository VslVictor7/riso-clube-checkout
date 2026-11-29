import { equal } from 'node:assert/strict'
import { test } from 'node:test'
import { canResumePayment } from '../src/features/checkout/payment-status.ts'
import type { Payment } from '../src/shared/api/generated'

test('só retoma pedidos Pagsmile ainda em andamento', () => {
  const payment: Payment = {
    id: 'pix-test',
    productId: 'ruido-de-papel',
    amountCents: 1900,
    createdAt: '2026-11-29T12:00:00Z',
    source: 'pagsmile',
    status: 'pending',
  }

  for (const status of ['pending', 'processing', 'unconfirmed'] as const) {
    equal(canResumePayment({ ...payment, status }), true)
    equal(canResumePayment({ ...payment, source: 'local', status }), false)
    equal(canResumePayment({ ...payment, source: 'sandbox', status }), false)
  }
  for (const status of ['approved', 'declined', 'failed'] as const) {
    equal(canResumePayment({ ...payment, status }), false)
  }
  equal(canResumePayment(undefined), false)
})
