package utils

import (
	"encoding/json"
	"net/http"
)

// APIResponse represents a standard API response structure
type APIResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Errors  interface{} `json:"errors"`
	Data    interface{} `json:"data"`
}

// RespondJSON sends a JSON response
func RespondJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

// SuccessResponse sends a success response
func SuccessResponse(w http.ResponseWriter, data interface{}) {
	response := APIResponse{
		Status:  true,
		Message: "Success get data",
		Errors:  nil,
		Data:    data,
	}
	RespondJSON(w, http.StatusOK, response)
}

// ErrorResponse sends an error response
func ErrorResponse(w http.ResponseWriter, statusCode int, errors interface{}) {
	response := APIResponse{
		Status:  false,
		Message: "Error",
		Errors:  errors,
		Data:    nil,
	}
	RespondJSON(w, statusCode, response)
}

// CreatedResponse sends a created response
func CreatedResponse(w http.ResponseWriter, data interface{}) {
	response := APIResponse{
		Status:  true,
		Message: "Success get data",
		Errors:  nil,
		Data:    data,
	}
	RespondJSON(w, http.StatusOK, response)
}
