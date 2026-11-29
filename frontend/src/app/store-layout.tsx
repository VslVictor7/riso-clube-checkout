import type { ReactNode } from 'react'
import mark from './mark.svg'

const brand = 'inline-flex items-center gap-[.55rem] font-display font-bold tracking-[-.035em] whitespace-nowrap'

export function StoreLayout({ children, ordersPage }: { children: ReactNode; ordersPage: boolean }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <a className="absolute z-10 -translate-y-[200%] bg-paper px-4 py-2.5 focus:translate-y-0" href="#conteudo">
        Pular para o conteúdo
      </a>
      <header className="border-b border-line">
        <div className="page-width flex flex-wrap items-center justify-between gap-x-3 gap-y-2 py-3 sm:min-h-18 sm:py-0">
          <a className={`${brand} text-[1.15rem] xs:text-[1.45rem]`} href="/">
            <img className="size-[27px] shrink-0 xs:size-[34px]" src={mark} alt="" width="34" height="34" />
            Riso Clube
          </a>
          <nav className="flex w-full flex-wrap items-center justify-between gap-2.5 text-[.9rem] font-[650] underline-offset-[.35em] xs:gap-[clamp(.85rem,3vw,2.5rem)] sm:w-auto" aria-label="Principal">
            <a className="inline-flex min-h-10 items-center hover:underline" href="/#catalogo">Catálogo</a>
            <a className="inline-flex min-h-10 items-center hover:underline" href="/#sobre">Sobre</a>
            <a
              aria-current={ordersPage ? 'page' : undefined}
              className="inline-flex min-h-10 items-center rounded-[.15rem] border border-line px-2 text-[.8rem] whitespace-nowrap text-accent hover:border-accent aria-[current=page]:border-accent xs:px-3 xs:text-sm"
              href="/pedidos"
            >
              Meus pedidos
            </a>
          </nav>
        </div>
      </header>
      <main className="flex-1 focus:outline-none" id="conteudo" tabIndex={-1}>
        {children}
      </main>
      <footer className="bg-[#eae0d1]">
        <div className="page-width flex min-h-[3.85rem] items-center justify-between gap-4 xs:min-h-18">
          <a className={`${brand} text-[1.15rem]`} href="/"><img src={mark} alt="" width="27" height="27" /> Riso Clube</a>
          <span className="max-w-36 text-right text-[.83rem] text-muted xs:max-w-none">Zines e publicações independentes</span>
        </div>
      </footer>
    </div>
  )
}
