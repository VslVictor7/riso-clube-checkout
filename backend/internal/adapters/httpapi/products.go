package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"riso-clube-checkout/internal/domain/catalog"
)

// Product é a representação HTTP de um zine na vitrine.
type Product struct {
	ID          string `json:"id" doc:"Identificador usado como productId no checkout." example:"ruido-de-papel"`
	Name        string `json:"name" doc:"Nome do zine." example:"Ruído de Papel"`
	Description string `json:"description" doc:"Descrição do zine na vitrine."`
	PriceCents  int64  `json:"priceCents" doc:"Preço atual em centavos de real." example:"4000"`
	CoverURL    string `json:"coverUrl,omitempty" format:"uri-reference" doc:"Caminho da capa na mesma origem da loja, quando disponível." example:"/covers/ruido-de-papel.svg"`
}

type productListOutput struct {
	Body []Product `nullable:"false"`
}

func registerProductRoutes(api huma.API) {
	const path = "/products"
	products := catalog.List()
	body := make([]Product, len(products))
	for i, product := range products {
		body[i] = Product(product)
	}

	huma.Register(api, huma.Operation{
		OperationID: "listProducts",
		Method:      http.MethodGet,
		Path:        path,
		Summary:     "Listar zines do catálogo",
		Description: "Retorna a vitrine pública, sem autenticação. Use o id do zine como productId no checkout. O servidor usa o preço atual do catálogo.",
		Tags:        []string{"Catálogo"},
		Responses: map[string]*huma.Response{
			"200": {Description: "Lista de zines na ordem da vitrine, com preços em centavos de real."},
		},
	}, func(_ context.Context, _ *struct{}) (*productListOutput, error) {
		return &productListOutput{Body: body}, nil
	})
	api.OpenAPI().Paths[apiV1+path].Get.Responses["200"].Content["application/json"].Example = body
}
