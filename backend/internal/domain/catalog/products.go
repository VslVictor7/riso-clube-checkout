package catalog

import "slices"

// Product representa um zine disponível na vitrine.
type Product struct {
	ID          string
	Name        string
	Description string
	PriceCents  int64
}

var products = []Product{
	{ID: "cidade-em-risco", Name: "Cidade em Risco", Description: "Crônicas ilustradas sobre ruas, fachadas e pequenos encontros na cidade.", PriceCents: 1890},
	{ID: "jardim-noturno", Name: "Jardim Noturno", Description: "Desenhos e poemas sobre um jardim que ganha vida depois que escurece.", PriceCents: 2490},
	{ID: "ruido-de-papel", Name: "Ruído de Papel", Description: "Colagens e experimentos gráficos feitos com recortes e sobras de impressão.", PriceCents: 3990},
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
