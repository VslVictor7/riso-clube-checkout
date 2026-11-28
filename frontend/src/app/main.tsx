import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { Storefront } from './storefront'
import './styles.css'

const queryClient = new QueryClient()
const root = document.getElementById('root')

if (!root) throw new Error('Elemento raiz da loja não encontrado.')

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <Storefront />
    </QueryClientProvider>
  </StrictMode>,
)
