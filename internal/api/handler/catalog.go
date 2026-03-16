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
	GetProductByCode(ctx context.Context, code string) (*domain.Product, error)
}

type ResponseBuilder interface {
	Error(w http.ResponseWriter, status int, message string)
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
	svc             CatalogService
	responseBuilder ResponseBuilder
}

func NewCatalog(svc CatalogService, responseBuilder ResponseBuilder) *catalogHandler {
	return &catalogHandler{
		svc:             svc,
		responseBuilder: responseBuilder,
	}
}

func (h *catalogHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	queryParams, err := parser.Catalog(r.URL.Query())
	if err != nil {
		h.responseBuilder.Error(w, http.StatusBadRequest, fmt.Sprintf("invalid query params: %s", err.Error()))
		return
	}

	res, total, err := h.svc.GetAllProducts(r.Context(), *queryParams)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidMaxPrice) {
			h.responseBuilder.Error(w, http.StatusBadRequest, fmt.Sprintf("invalid query params: %s", err.Error()))
			return
		}
		h.responseBuilder.Error(w, http.StatusInternalServerError, err.Error())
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
		h.responseBuilder.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *catalogHandler) GetProductDetails(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		h.responseBuilder.Error(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.svc.GetProductByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.responseBuilder.Error(w, http.StatusNotFound, err.Error())
			return
		}
		h.responseBuilder.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := json.NewEncoder(w).Encode(product); err != nil {
		h.responseBuilder.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
}
