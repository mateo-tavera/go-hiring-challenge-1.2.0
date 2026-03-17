package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	responseBuilder "github.com/mytheresa/go-hiring-challenge/internal/api/response"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

// CatalogService defines the interface for the catalog service that the handler depends on.
//
//go:generate mockgen -source=catalog.go -destination=catalog_service_mocks_test.go -package=handler
type CatalogService interface {
	// GetAllProducts retrieves products based on the provided CatalogParams and returns the products along with the total count.
	GetAllProducts(ctx context.Context, queryParams domain.CatalogParams) ([]domain.Product, int64, error)
	// GetProductByCode retrieves a product by its code and returns the product details.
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

// NewCatalog creates a new instance of catalogHandler with the provided CatalogService.
func NewCatalog(svc CatalogService) *catalogHandler {
	return &catalogHandler{
		svc: svc,
	}
}

// GetProducts handles the HTTP request to retrieve products based on query parameters.
// It validates the query parameters, calls the service to get products, and returns the response in JSON format.
func (h *catalogHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	queryParams, err := parseCatalogParams(r.URL.Query())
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

// GetProductDetails handles the HTTP request to retrieve product details by product code.
// It validates the product code, calls the service to get product details, and returns the response in JSON format.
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
