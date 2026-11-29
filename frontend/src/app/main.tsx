import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { OrdersPage } from '../features/checkout/orders-page'
import { StoreLayout } from './store-layout'
import { Storefront } from './storefront'
import './styles.css'

const queryClient = new QueryClient()
const root = document.getElementById('root')

if (!root) throw new Error('Elemento raiz da loja não encontrado.')

const ordersPage = window.location.pathname === '/pedidos'
if (ordersPage) document.title = 'Meus pedidos — Riso Clube'

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <StoreLayout ordersPage={ordersPage}>
        {ordersPage ? <OrdersPage /> : <Storefront />}
      </StoreLayout>
    </QueryClientProvider>
  </StrictMode>,
)
