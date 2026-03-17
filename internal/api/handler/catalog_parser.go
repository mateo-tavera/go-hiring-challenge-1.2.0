package handler

import (
	"net/url"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

const (
	limitKey    = "limit"
	offsetKey   = "offset"
	categoryKey = "category"
	maxPriceKey = "max_price"

	defaultOffset = 0
	defaultLimit  = 10
)

// parseCatalogParams takes URL query parameters and converts them into a CatalogParams struct.
// It handles parsing of limit, offset, category, and max price parameters, applying default values where necessary.
func parseCatalogParams(query url.Values) (*domain.CatalogParams, error) {
	limit, err := parseLimit(query)
	if err != nil {
		return nil, err
	}

	offset, err := parseOffset(query)
	if err != nil {
		return nil, err
	}

	maxPrice, err := parseMaxPrice(query)
	if err != nil {
		return nil, err
	}

	return &domain.CatalogParams{
		Limit:    limit,
		Offset:   offset,
		MaxPrice: maxPrice,
		Category: parseCategory(query),
	}, nil
}

func parseLimit(queryValue url.Values) (int, error) {
	if queryValue.Has(limitKey) {
		return strconv.Atoi(queryValue.Get(limitKey))
	}
	return defaultLimit, nil
}

func parseOffset(queryValue url.Values) (int, error) {
	if queryValue.Has(offsetKey) {
		return strconv.Atoi(queryValue.Get(offsetKey))
	}
	return defaultOffset, nil
}

func parseMaxPrice(queryValue url.Values) (*float64, error) {
	if queryValue.Has(maxPriceKey) {
		maxPrice, err := strconv.ParseFloat(queryValue.Get(maxPriceKey), 64)
		if err != nil {
			return nil, err
		}
		return &maxPrice, nil
	}
	return nil, nil
}

func parseCategory(queryValue url.Values) *string {
	if queryValue.Has(categoryKey) {
		category := queryValue.Get(categoryKey)
		return &category
	}
	return nil
}
