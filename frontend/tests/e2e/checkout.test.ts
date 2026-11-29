import { deepEqual, equal, ok } from 'node:assert/strict'
import { test } from 'node:test'
import { chromium } from 'playwright'
import type { Payment } from '../../src/shared/api/generated'

const address = new URL(process.env.E2E_BASE_URL ?? 'http://localhost:8080')
ok(address.protocol === 'http:' && ['localhost', '127.0.0.1', '[::1]'].includes(address.hostname),
  'Use uma instância de teste em loopback.')
const { origin } = address
const product = 'Ruído de Papel'

test('mantém a marca e a navegação sem sobreposição na vitrine e em Meus pedidos', { timeout: 30_000 }, async (t) => {
  const browser = await chromium.launch({ timeout: 10_000 })
  t.after(() => browser.close())
  const page = await browser.newPage({ baseURL: origin })
  page.setDefaultTimeout(8_000)
  await page.route('**/*', (route) =>
    new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
  )

  for (const path of ['/', '/pedidos']) {
    equal((await page.goto(path))?.status(), 200)
    const header = page.getByRole('banner')
    const brand = header.getByRole('link', { name: 'Riso Clube', exact: true })
    const nav = header.getByRole('navigation', { name: 'Principal' })

    for (const width of [320, 390, 416, 430, 640, 1280]) {
      await page.setViewportSize({ width, height: 800 })
      const [brandBox, navBox] = await Promise.all([brand.boundingBox(), nav.boundingBox()])
      ok(brandBox && navBox, `${path} a ${width}px: marca e menu devem estar visíveis`)
      if (width < 640) {
        ok(brandBox.y + brandBox.height <= navBox.y, `${path} a ${width}px: o menu deve ficar abaixo da marca`)
      } else {
        ok(brandBox.x + brandBox.width <= navBox.x && navBox.y < brandBox.y + brandBox.height,
          `${path} a ${width}px: marca e menu devem caber na mesma linha`)
      }
      await nav.getByRole('link', { name: 'Sobre', exact: true }).waitFor({ state: 'visible' })
      equal(await page.evaluate(() => document.documentElement.scrollWidth), width)
    }
  }
})

test('entra, simula um Pix, consulta o histórico e encerra a sessão', { timeout: 60_000 }, async (t) => {
  const { DEMO_EMAIL, DEMO_PASSWORD } = process.env
  ok(DEMO_EMAIL && DEMO_PASSWORD, 'Defina DEMO_EMAIL e DEMO_PASSWORD da instância de teste.')
  const config = await fetch(`${origin}/api/v1/payments/config`, {
    redirect: 'error',
    signal: AbortSignal.timeout(5_000),
  })
  equal(config.status, 200)
  equal((await config.json()).mode, 'local', 'Use PAYMENT_GATEWAY=local para executar o teste.')

  const browser = await chromium.launch({ timeout: 10_000 })
  t.after(() => browser.close())
  const page = await browser.newPage({ baseURL: origin })
  page.setDefaultTimeout(8_000)
  await page.route('**/*', (route) =>
    new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
  )

  await page.goto('/')
  const ordersLink = page.getByRole('link', { name: 'Meus pedidos', exact: true })
  await ordersLink.click()
  await page.waitForURL('/pedidos')
  const orders = page.getByRole('main')
  await orders.getByRole('heading', { name: 'Meus pedidos', level: 1 }).waitFor()
  await orders.getByText('Entre para ver seus pedidos.', { exact: true }).waitFor()
  await orders.getByLabel('E-mail').fill(DEMO_EMAIL)
  await orders.getByLabel('Senha').fill(DEMO_PASSWORD)
  await orders.getByRole('button', { name: 'Entrar', exact: true }).click()
  await orders.getByRole('button', { name: 'Sair da conta' }).waitFor()
  await orders.getByRole('link', { name: 'Voltar à vitrine', exact: true }).click()

  await page.getByRole('button', { name: `Comprar ${product}`, exact: true }).click()
  const checkout = page.getByRole('dialog', { name: 'Checkout Pix' })
  await checkout.getByLabel('Cenário da simulação').selectOption('approved')
  const [created] = await Promise.all([
    page.waitForResponse((response) => response.url() === `${origin}/api/v1/payments` && response.request().method() === 'POST'),
    checkout.getByRole('button', { name: 'Simular pagamento Pix' }).click(),
  ])
  equal(created.status(), 201)
  const payment: Payment = await created.json()
  ok(payment.id)
  equal(payment.status, 'approved')
  equal(payment.source, 'local')
  await checkout.getByRole('heading', { name: 'Pagamento aprovado', exact: true }).waitFor()

  await checkout.getByRole('button', { name: 'Fechar', exact: true }).click()
  const [listed] = await Promise.all([
    page.waitForResponse((response) => response.url() === `${origin}/api/v1/payments` && response.request().method() === 'GET'),
    ordersLink.click(),
  ])
  equal(listed.status(), 200)
  const history: Payment[] = await listed.json()
  ok(history.some((row) => row.id === payment.id && row.status === payment.status), 'O pedido deve aparecer na página Meus pedidos.')
  equal((await page.reload())?.status(), 200)
  const orderHistory = orders.getByRole('region', { name: 'Histórico de pagamentos' })
  const row = orderHistory
    .getByRole('listitem').filter({ hasText: product }).first()
  await row.getByText('Pagamento aprovado', { exact: true }).waitFor()
  equal(await row.locator('img').getAttribute('src'), '/covers/ruido-de-papel.svg')

  const [logout] = await Promise.all([
    page.waitForResponse((response) => response.url() === `${origin}/api/v1/auth/session` && response.request().method() === 'DELETE'),
    orders.getByRole('button', { name: 'Sair da conta' }).click(),
  ])
  equal(logout.status(), 204)
  await orders.getByRole('button', { name: 'Entrar', exact: true }).waitFor()
  equal(await orderHistory.count(), 0)
  equal((await page.request.get('/api/v1/payments')).status(), 401)
})

test('retoma um Pix Pagsmile pelo histórico após fechar a aba', { timeout: 60_000 }, async (t) => {
  const checkoutUrl = 'https://checkout.example.invalid/pix-teste'
  const pending: Payment = {
    id: 'PIXTEST',
    productId: 'ruido-de-papel',
    amountCents: 4000,
    createdAt: '2026-11-29T12:00:00Z',
    source: 'pagsmile',
    status: 'pending',
    checkoutUrl,
  }
  const paymentPath = `/api/v1/payments/${pending.id}`
  const failure = 'Não foi possível consultar o pagamento.'
  let saved: Payment | undefined
  let creations = 0
  let refreshes = 0

  const browser = await chromium.launch({ timeout: 10_000 })
  t.after(() => browser.close())
  const context = await browser.newContext({ baseURL: origin, viewport: { width: 320, height: 700 } })
  context.setDefaultTimeout(8_000)
  await context.route('**/*', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.origin !== origin) return route.abort()

    switch (`${request.method()} ${url.pathname}`) {
      case 'GET /api/v1/auth/session':
        return route.fulfill({ json: { id: 1, email: 'pagsmile-test@example.invalid' } })
      case 'GET /api/v1/payments/config':
        return route.fulfill({ json: { mode: 'pagsmile' } })
      case 'POST /api/v1/payments':
        creations++
        saved = pending
        return route.fulfill({ status: 201, json: saved })
      case 'GET /api/v1/payments':
        return route.fulfill({ json: saved ? [saved] : [] })
      case `GET ${paymentPath}`:
        return saved ? route.fulfill({ json: saved }) : route.fulfill({ status: 404 })
      case `POST ${paymentPath}/refresh`:
        refreshes++
        if (refreshes === 1) {
          return route.fulfill({ status: 502, contentType: 'application/problem+json', json: { detail: failure } })
        }
        saved = { ...pending, status: 'approved' }
        return route.fulfill({ json: saved })
    }
    if (url.pathname.startsWith('/api/') && url.pathname !== '/api/v1/products') return route.abort()
    return route.continue()
  })

  const first = await context.newPage()
  await first.goto('/')
  await first.getByRole('button', { name: `Comprar ${product}`, exact: true }).click()
  const checkout = first.getByRole('dialog', { name: 'Checkout Pix' })
  const [created] = await Promise.all([
    first.waitForResponse((response) => response.url() === `${origin}/api/v1/payments` && response.request().method() === 'POST'),
    checkout.getByRole('button', { name: 'Iniciar pagamento Pix' }).click(),
  ])
  equal(created.status(), 201)
  deepEqual(created.request().postDataJSON(), { productId: pending.productId })
  await checkout.getByRole('heading', { name: 'Aguardando pagamento', exact: true }).waitFor()
  await first.close()

  const resumed = await context.newPage()
  equal((await resumed.goto('/pedidos'))?.status(), 200)
  equal(await resumed.evaluate(() => sessionStorage.length), 0)
  const history = resumed.getByRole('region', { name: 'Histórico de pagamentos' })
  const row = history.getByRole('listitem').filter({ hasText: product })
  const status = row.getByText('Aguardando pagamento', { exact: true })
  const link = row.getByRole('link', { name: /Abrir checkout Pix/ })
  const refresh = row.getByRole('button', { name: 'Atualizar status', exact: true })

  await status.waitFor()
  equal(await link.getAttribute('href'), checkoutUrl)
  equal(await link.getAttribute('target'), '_blank')
  equal(await resumed.evaluate(() => document.documentElement.scrollWidth), 320)
  equal(refreshes, 0, 'Abrir o histórico não deve consultar o gateway.')

  await refresh.click()
  await row.getByRole('alert').filter({ hasText: failure }).waitFor()
  await status.waitFor()
  equal(await link.getAttribute('href'), checkoutUrl)

  await refresh.click()
  await row.getByText('Pagamento aprovado', { exact: true }).waitFor()
  await link.waitFor({ state: 'hidden' })
  await refresh.waitFor({ state: 'hidden' })
  equal(refreshes, 2)
  equal(creations, 1, 'Retomar o pedido não deve criar outro Pix.')
})
