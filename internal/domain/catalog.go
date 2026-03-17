package domain

import "errors"

var (
	// ErrProductNotFound is returned when a product with the specified code does not exist in the database.
	ErrInvalidMaxPrice = errors.New("invalid max price value")
)

// CatalogParams represents the query parameters for fetching products from the catalog.
// including pagination (limit and offset), category filter, and price filter.
type CatalogParams struct {
	Limit    int
	Offset   int
	Category *string
	MaxPrice *float64
}
