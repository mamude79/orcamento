package http

import (
	"encoding/json"
	nethttp "net/http"
)

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

const (
	ErrorCodeInvalidRequest = "invalid_request"
	ErrorCodeNotFound       = "not_found"
	ErrorCodeInternal       = "internal_error"
)

func WriteError(w nethttp.ResponseWriter, status int, code string, message string) {
	WriteJSON(w, status, ErrorEnvelope{
		Error: ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func WriteInternalError(w nethttp.ResponseWriter) {
	WriteError(w, nethttp.StatusInternalServerError, ErrorCodeInternal, "unexpected internal error")
}

func writeJSONEncodeError(w nethttp.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(nethttp.StatusInternalServerError)
	_ = json.NewEncoder(w).Encode(ErrorEnvelope{
		Error: ErrorBody{Code: ErrorCodeInternal, Message: "unexpected internal error"},
	})
}
