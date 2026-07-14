package response

import (
	"encoding/json"
	"net/http"
)

// ErrorItem represents a structured, field-level API error.
type ErrorItem struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// Envelope is the standard API response format.
type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  []ErrorItem `json:"errors,omitempty"`
}

func writeJSON(w http.ResponseWriter, statusCode int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(payload)
}

// Success writes a standardized success response.
func Success(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	writeJSON(w, statusCode, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error writes a standardized error response.
func Error(w http.ResponseWriter, statusCode int, message string, errors []ErrorItem) {
	writeJSON(w, statusCode, Envelope{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}
