import type { Product } from '../../shared/api/generated'
import { formatBRL } from '../../shared/format-brl'
import { useCatalog } from './use-catalog'

const messageBox = 'border border-line p-5 text-muted'

export function CatalogSection({ onBuy }: { onBuy: (product: Product) => void }) {
  const products = useCatalog()

  return (
    <section className="border-t border-line bg-shelf py-[clamp(2.2rem,5vw,4rem)]" id="catalogo" aria-labelledby="catalog-title">
      <div className="page-width">
        <div className="mb-[1.6rem] md:flex md:items-baseline md:justify-between md:gap-4">
          <div>
            <p className="eyebrow">01 / A prateleira</p>
            <h2 className="mt-[.4rem] font-display text-[clamp(2.3rem,5vw,4rem)] leading-none tracking-[-.06em]" id="catalog-title">
              Zines do clube
            </h2>
          </div>
          <p className="mt-[.55rem] text-muted md:mt-0">Outros jeitos de ler.</p>
        </div>
        {products.isPending ? (
          <p className={messageBox} role="status">Carregando os zines…</p>
        ) : products.isError ? (
          <div className={messageBox}>
            <p role="alert">Não foi possível carregar o catálogo.</p>
            <button className="store-action mt-3 enabled:cursor-pointer" type="button" onClick={() => void products.refetch()} disabled={products.isFetching}>
              {products.isFetching ? 'Buscando…' : 'Tentar novamente'}
            </button>
          </div>
        ) : products.data.length === 0 ? (
          <p className={messageBox}>A prateleira está vazia por enquanto.</p>
        ) : (
          <ul className="grid list-none gap-x-[clamp(1rem,3vw,2rem)] gap-y-[1.7rem] min-[34rem]:grid-cols-2 md:grid-cols-3" role="list">
            {products.data.map((product) => (
              <li key={product.id}>
                <div className="mb-[.95rem] grid aspect-[1.12] place-items-center overflow-hidden border border-line bg-[#ede4d6]">
                  {product.coverUrl ? (
                    <img className="h-auto w-[55%] border border-ink shadow-[.29rem_.33rem_0_#29231e27]" src={product.coverUrl} alt={`Capa de ${product.name}`} width="360" height="480" />
                  ) : (
                    <span className="font-display text-5xl font-bold text-accent" aria-hidden="true">RC</span>
                  )}
                </div>
                <div className="flex flex-wrap items-baseline justify-between gap-x-[.7rem] gap-y-[.35rem]">
                  <h3 className="font-display text-[clamp(1.35rem,2.25vw,1.85rem)] leading-[1.1] tracking-[-.035em]">{product.name}</h3>
                  <p className="text-[.91rem] font-[750] whitespace-nowrap">{formatBRL(product.priceCents)}</p>
                </div>
                <p className="mt-[.45rem] text-[.92rem] leading-[1.55] text-muted">{product.description}</p>
                <button className="store-action mt-3 cursor-pointer" type="button" onClick={() => onBuy(product)} aria-label={`Comprar ${product.name}`}>
                  Comprar <span aria-hidden="true">↗</span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  )
}
