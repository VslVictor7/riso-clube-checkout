package catalog

import "slices"

// Product representa um zine disponível na vitrine.
type Product struct {
	ID          string
	Name        string
	Description string
	PriceCents  int64
	CoverURL    string
}

var products = []Product{
	{
		ID: "cidade-em-risco", Name: "Cidade em Risco", PriceCents: 1890,
		Description: "Crônicas ilustradas sobre ruas, fachadas e pequenos encontros na cidade.",
		CoverURL:    "/covers/cidade-em-risco.svg",
	},
	{
		ID: "jardim-noturno", Name: "Jardim Noturno", PriceCents: 2490,
		Description: "Desenhos e poemas sobre um jardim que ganha vida depois que escurece.",
		CoverURL:    "/covers/jardim-noturno.svg",
	},
	{
		ID: "ruido-de-papel", Name: "Ruído de Papel", PriceCents: 3990,
		Description: "Colagens e experimentos gráficos feitos com recortes e sobras de impressão.",
		CoverURL:    "/covers/ruido-de-papel.svg",
	},
}

// List devolve uma cópia do catálogo, na ordem da vitrine.
func List() []Product {
	return slices.Clone(products)
}

// Find localiza o produto pelo ID público usado no checkout.
func Find(id string) (Product, bool) {
	for _, product := range products {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}
