import { useRef, useState } from 'react'
import { Account } from '../features/auth/account'
import { CatalogSection } from '../features/catalog/catalog-section'
import { CoverStack } from '../features/catalog/cover-stack'
import { CheckoutDialog } from '../features/checkout/checkout-dialog'
import type { Product } from '../shared/api/generated'
import mark from './mark.svg'

const brand = 'inline-flex items-center gap-[.55rem] font-display font-bold tracking-[-.035em] whitespace-nowrap'

export function Storefront() {
  const [product, setProduct] = useState<Product>()
  const dialog = useRef<HTMLDialogElement>(null)

  function openCheckout(selection: Product) {
    setProduct(selection)
    dialog.current?.showModal()
  }

  return (
    <>
      <a className="absolute z-10 -translate-y-[200%] bg-paper px-4 py-2.5 focus:translate-y-0" href="#conteudo">
        Pular para o conteúdo
      </a>
      <header className="border-b border-line">
        <div className="page-width flex min-h-[3.85rem] items-center justify-between gap-4 xs:min-h-18">
          <a className={`${brand} text-[1.15rem] xs:text-[1.45rem]`} href="#inicio">
            <img className="size-[27px] xs:size-[34px]" src={mark} alt="" width="34" height="34" />
            Riso Clube
          </a>
          <nav className="flex items-center gap-3 text-[.9rem] font-[650] underline-offset-[.35em] xs:gap-[clamp(.85rem,3vw,2.5rem)]" aria-label="Principal">
            <a className="hover:underline" href="#catalogo">Catálogo</a>
            <a className="hidden hover:underline xs:inline" href="#sobre">Sobre</a>
            <Account />
          </nav>
        </div>
      </header>
      <main className="focus:outline-none" id="conteudo" tabIndex={-1}>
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
      </main>
      <footer className="bg-[#eae0d1]">
        <div className="page-width flex min-h-[3.85rem] items-center justify-between gap-4 xs:min-h-18">
          <a className={`${brand} text-[1.15rem]`} href="#inicio"><img src={mark} alt="" width="27" height="27" /> Riso Clube</a>
          <span className="max-w-36 text-right text-[.83rem] text-muted xs:max-w-none">Zines e publicações independentes</span>
        </div>
      </footer>
    </>
  )
}
