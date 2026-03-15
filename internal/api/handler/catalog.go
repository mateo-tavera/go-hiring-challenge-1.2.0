package catalog

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

type CatalogService interface {
	GetAllProducts(ctx context.Context) ([]domain.Product, error)
}

type Response struct {
	Products []Product `json:"products"`
}

type Product struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type catalogHandler struct {
	svc CatalogService
}

func NewCatalog(svc CatalogService) *catalogHandler {
	return &catalogHandler{
		svc: svc,
	}
}

func (h *catalogHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetAllProducts(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		products[i] = Product{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Name,
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Products: products,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
