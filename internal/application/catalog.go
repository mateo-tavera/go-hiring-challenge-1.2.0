package application

import (
	"context"
	"net/url"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

const (
	limitKey  = "limit"
	offsetKey = "offset"

	defaultOffset = 0
	defaultLimit  = 10
	minLimit      = 1
	maxLimit      = 100
)

type CatalogRepository interface {
	GetAllProducts(ctx context.Context, limit, offset int) ([]domain.Product, int64, error)
}

type catalogService struct {
	repo CatalogRepository
}

func NewCatalog(repo CatalogRepository) *catalogService {
	return &catalogService{repo: repo}
}

func (cs *catalogService) GetAllProducts(ctx context.Context, queryParams url.Values) ([]domain.Product, int64, error) {
	limit, offset := defaultLimit, defaultOffset

	// TODO: maybe we should return error for invalid limit and offset values instead of setting to default values
	if queryParams.Has(limitKey) {
		newLimit, err := parseLimit(queryParams)
		if err != nil {
			return nil, 0, err
		}
		limit = newLimit
	}
	if queryParams.Has(offsetKey) {
		newOffset, err := parseOffset(queryParams)
		if err != nil {
			return nil, 0, err
		}
		offset = newOffset
	}

	products, total, err := cs.repo.GetAllProducts(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func parseLimit(queryValue url.Values) (int, error) {
	limit, err := strconv.Atoi(queryValue.Get(limitKey))
	if err != nil {
		return 0, err
	}

	if limit < minLimit {
		limit = minLimit
	}

	if limit > maxLimit {
		limit = maxLimit
	}

	return limit, nil
}

func parseOffset(queryValue url.Values) (int, error) {
	offset, err := strconv.Atoi(queryValue.Get(offsetKey))
	if err != nil {
		return 0, err
	}

	if offset < 0 {
		offset = defaultOffset
	}

	return offset, nil
}
