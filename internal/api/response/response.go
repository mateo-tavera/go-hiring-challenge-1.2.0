package response

import (
	"encoding/json"
	"net/http"
)

type responseBuilder struct {
}

// APIError represents a standardized error response for the API.
// It includes an error code and a message describing the error.
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func New() *responseBuilder {
	return &responseBuilder{}
}

func (rb *responseBuilder) Error(w http.ResponseWriter, status int, message string) {
	res := &APIError{
		Code:    status,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}
