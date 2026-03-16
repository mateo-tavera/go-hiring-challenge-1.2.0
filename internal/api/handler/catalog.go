package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/api/parser"
	responseBuilder "github.com/mytheresa/go-hiring-challenge/internal/api/response"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

type CatalogService interface {
	GetAllProducts(ctx context.Context, queryParams domain.CatalogParams) ([]domain.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (*domain.Product, error)
}

type catalogResponse struct {
	Products []product `json:"products"`
	Total    int64     `json:"total"`
}

type product struct {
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
		responseBuilder.ErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("invalid query params: %s", err.Error()))
		return
	}

	res, total, err := h.svc.GetAllProducts(r.Context(), *queryParams)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidMaxPrice) {
			responseBuilder.ErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("invalid query params: %s", err.Error()))
			return
		}
		responseBuilder.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	products := make([]product, len(res))
	for i, p := range res {
		products[i] = product{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Code,
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := catalogResponse{
		Products: products,
		Total:    total,
	}

	responseBuilder.OKResponse(w, response)
}

func (h *catalogHandler) GetProductDetails(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		responseBuilder.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.svc.GetProductByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			responseBuilder.ErrorResponse(w, http.StatusNotFound, err.Error())
			return
		}
		responseBuilder.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	responseBuilder.OKResponse(w, product)
}
