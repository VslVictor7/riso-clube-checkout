import { useListProducts } from '../../shared/api/generated'

export function useCatalog() {
  return useListProducts({
    query: {
      select: (response) => response.data,
      staleTime: 60_000,
      retry: 1,
    },
  })
}
