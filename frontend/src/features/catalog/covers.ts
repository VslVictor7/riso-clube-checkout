import city from './covers/cidade-em-risco.svg'
import garden from './covers/jardim-noturno.svg'
import noise from './covers/ruido-de-papel.svg'

// As capas são arquivos da vitrine. Os dados comerciais vêm do catálogo da API.
export const covers: Readonly<Partial<Record<string, string>>> = {
  'cidade-em-risco': city,
  'jardim-noturno': garden,
  'ruido-de-papel': noise,
}
