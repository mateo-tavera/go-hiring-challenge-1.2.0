package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/api/parser"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

type CatalogService interface {
	GetAllProducts(ctx context.Context, queryParams domain.CatalogParams) ([]domain.Product, int64, error)
}

type Response struct {
	Products []Product `json:"products"`
	Total    int64     `json:"total"`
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
	queryParams, err := parser.Catalog(r.URL.Query())
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid query params: %s", err.Error()), http.StatusBadRequest)
		return
	}

	res, total, err := h.svc.GetAllProducts(r.Context(), *queryParams)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidMaxPrice) {
			http.Error(w, fmt.Sprintf("invalid query params: %s", err.Error()), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		products[i] = Product{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Code,
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Products: products,
		Total:    total,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
