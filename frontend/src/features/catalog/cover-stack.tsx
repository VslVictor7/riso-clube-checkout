import { useCatalog } from './use-catalog'

const cover = 'absolute h-auto w-[36%] border border-ink shadow-[.4rem_.6rem_0_#29231e24]'
const caption = 'absolute z-1 font-mono text-[clamp(.52rem,1.4vw,.72rem)] leading-[1.2] font-bold tracking-[.075em] uppercase'
const positions = [
  'top-[23%] left-[13%] -rotate-17',
  'top-[21%] right-[12%] rotate-15',
  'top-[13%] left-[33%] -rotate-4',
]

export function CoverStack() {
  const { data } = useCatalog()
  const featured = data?.filter((product) => product.coverUrl).slice(0, positions.length)

  return (
    <figure className="relative isolate aspect-[1.23] overflow-hidden border border-[#cabba6] bg-[#e9dac3]" aria-hidden="true">
      <div className="absolute inset-x-[17%] inset-y-[11%] -rotate-18 rounded-[50%] border border-[#b8a58a]" />
      <span className={`${caption} top-[5%] left-[5%]`}>RISO CLUBE <span className="text-accent"> / </span> EDIÇÃO 01</span>
      <svg className="absolute top-[6%] right-[7%] w-[10%] text-accent" viewBox="0 0 56 56" fill="none">
        <path d="M28 2v52M2 28h52M9 9l38 38M47 9 9 47" stroke="currentColor" strokeWidth="2" />
      </svg>
      {featured?.map((product, index) => (
        <img key={product.id} className={`${cover} ${positions[index]}`} src={product.coverUrl} alt="" width="360" height="480" />
      ))}
      <span className={`${caption} right-[5%] bottom-[5%]`}>Impressos de pequena tiragem</span>
    </figure>
  )
}
