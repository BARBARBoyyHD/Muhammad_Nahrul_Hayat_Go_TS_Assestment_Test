package lib

import (
	"encoding/json"
	"net/http"
)

// APIResponse is the standard JSON envelope for error and success responses.
type APIResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// JsonSuccessResponse writes a success response with the given status, message, and data payload.
func JsonSuccessResponse(w http.ResponseWriter, status int, message string, data any) {
	res := APIResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}

// JsonErrorResponse writes an error response with the given status and message.
func JsonErrorResponse(w http.ResponseWriter, status int, message string) {
	res := APIResponse{
		Status:  status,
		Message: message,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}

// JsonVoucherExistResponse writes {"exists": bool} at HTTP 200 for the check endpoint.
func JsonVoucherExistResponse(w http.ResponseWriter, exists bool) {
	res := map[string]bool{"exists": exists}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// JsonVoucherCreatedResponse writes {"success": true, "seats": [...]} at HTTP 201 for the generate endpoint.
func JsonVoucherCreatedResponse(w http.ResponseWriter, seats []string) {
	res := map[string]any{"success": true, "seats": seats}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}
