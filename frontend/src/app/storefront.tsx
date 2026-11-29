import { useRef, useState } from 'react'
import { CatalogSection } from '../features/catalog/catalog-section'
import { CoverStack } from '../features/catalog/cover-stack'
import { CheckoutDialog } from '../features/checkout/checkout-dialog'
import type { Product } from '../shared/api/generated'

export function Storefront() {
  const [product, setProduct] = useState<Product>()
  const dialog = useRef<HTMLDialogElement>(null)

  function openCheckout(selection: Product) {
    setProduct(selection)
    dialog.current?.showModal()
  }

  return (
    <>
      <section
        className="page-width grid items-start gap-7 py-[clamp(2.5rem,6vw,5rem)] md:grid-cols-[.95fr_1.05fr] md:items-center md:gap-[clamp(2rem,5vw,5rem)]"
        id="inicio"
        aria-labelledby="hero-title"
      >
        <div>
          <p className="eyebrow">
            <span className="mr-[.2rem] inline-block size-[.55rem] rounded-full bg-current" /> Zines e publicações independentes
          </p>
          <h1 className="mt-[.8rem] mb-[1.1rem] font-display text-[clamp(3rem,6.5vw,6.3rem)] leading-[.96] tracking-[-.075em]" id="hero-title">
            Papel que faz <em className="block text-accent">barulho.</em>
          </h1>
          <p className="mb-[1.55rem] max-w-108 text-[clamp(1rem,1.55vw,1.22rem)] leading-[1.6] text-muted">
            Pequenas tiragens para quem gosta de descobrir mundos fora das estantes de sempre.
          </p>
          <a className="store-action" href="#catalogo">Explorar zines <span aria-hidden="true">↓</span></a>
        </div>
        <CoverStack />
      </section>
      <CatalogSection onBuy={openCheckout} />
      <CheckoutDialog dialogRef={dialog} product={product} />
      <section className="border-t border-line py-[clamp(2.8rem,6vw,5rem)]" id="sobre" aria-labelledby="about-title">
        <div className="page-width grid items-end gap-4 md:grid-cols-2 md:gap-8">
          <div>
            <p className="eyebrow">Sobre a loja</p>
            <h2 className="mt-[.45rem] font-display text-[clamp(2rem,4vw,3.45rem)] leading-[1.05] tracking-[-.05em]" id="about-title">
              Ideias que cabem no bolso.
            </h2>
          </div>
          <p className="max-w-xl leading-[1.7] text-muted">O Riso Clube reúne publicações independentes que experimentam com texto, desenho e colagem. A graça dos zines está aí: cada pequena edição imprime um jeito diferente de olhar o mundo.</p>
        </div>
      </section>
    </>
  )
}
