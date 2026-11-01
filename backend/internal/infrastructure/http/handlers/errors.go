package handlers

import (
	"encoding/json"
	"net/http"

	"pagemates/backend/internal/infrastructure/http/generated"
)

func NewError(code generated.ErrorCode, message string, fields ...generated.FieldError) generated.Error {
	if fields == nil {
		fields = []generated.FieldError{}
	}
	return generated.Error{Code: code, Message: message, Fields: fields}
}

func WriteError(w http.ResponseWriter, status int, body generated.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
