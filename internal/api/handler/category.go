package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	responseBuilder "github.com/mytheresa/go-hiring-challenge/internal/api/response"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

type CategoryService interface {
	GetCategories(ctx context.Context) ([]domain.Category, error)
	CreateCategory(ctx context.Context, category domain.Category) (*domain.Category, error)
}

type categoryResponse struct {
	Categories []domain.Category `json:"categories"`
}

type createCategoryRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type categoryHandler struct {
	svc CategoryService
}

func NewCategory(svc CategoryService) *categoryHandler {
	return &categoryHandler{
		svc: svc,
	}
}

func (h *categoryHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetCategories(r.Context())
	if err != nil {
		responseBuilder.ErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("failed to get categories: %s", err.Error()))
		return
	}

	// Map response
	categories := make([]domain.Category, len(res))
	for i, c := range res {
		categories[i] = domain.Category{
			ID:   c.ID,
			Code: c.Code,
			Name: capitalize(c.Name),
		}
	}

	response := categoryResponse{
		Categories: categories,
	}

	responseBuilder.OKResponse(w, response)
}

func (h *categoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var reqBody createCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		responseBuilder.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.svc.CreateCategory(r.Context(), domain.Category{
		Code: reqBody.Code,
		Name: reqBody.Name,
	})
	if err != nil {
		if errors.Is(err, domain.ErrMissingCategoryValues) {
			responseBuilder.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrCategoryAlreadyExists) {
			responseBuilder.ErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		responseBuilder.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	responseBuilder.CreatedResponse(w, created)
}

func capitalize(s string) string {
	return strings.ToUpper(string(s[0])) + s[1:]
}
