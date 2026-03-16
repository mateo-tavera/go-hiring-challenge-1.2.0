package response

import (
	"encoding/json"
	"net/http"
)

// OKResponse sends a JSON response with the given data and sets the HTTP status code to 200 OK.
func OKResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

// CreatedResponse sends a JSON response with the given data and sets the HTTP status code to 201 Created.
func CreatedResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(data)
}

type apiError struct {
	Message string `json:"error"`
}

// ErrorResponse sends a JSON response with the given error message, and
// sets the HTTP status code accordingly.
func ErrorResponse(w http.ResponseWriter, status int, message string) {
	res := &apiError{
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}
