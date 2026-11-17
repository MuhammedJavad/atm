package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

type Response struct {
	IsSuccess bool     `json:"is_success"`
	Message   string   `json:"message"`
	Data      any      `json:"data,omitempty"`
	Errors    []string `json:"errors"`
}

func HappyResponse(data any) Response {
	return Response{
		IsSuccess: true,
		Data:      data,
		Errors:    []string{},
		Message:   "Operation succeeded",
	}
}

func SadResponse(msg string, errors ...string) Response {
	return Response{
		IsSuccess: false,
		Message:   msg,
		Errors:    errors,
	}
}

func Write(w http.ResponseWriter, status int, body Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func WriteError(w http.ResponseWriter, e error) {
	r, status := mapError(e)
	Write(w, status, r)
}

func WriteForbidden(w http.ResponseWriter) {
	r := SadResponse("Don't have access")
	Write(w, http.StatusForbidden, r)
}

func WriteBadRequest(w http.ResponseWriter) {
	r := SadResponse("Invalid request body")
	Write(w, http.StatusBadRequest, r)
}

func mapError(err error) (Response, int) {
	status := http.StatusInternalServerError
	message := "An unexpected error occurred."

	var applicationError *apperr.Error
	switch {
	case errors.As(err, &applicationError):
		status = applicationError.Status
		message = applicationError.Message
	case errors.Is(err, context.DeadlineExceeded):
		status = 504
		message = "Request timed out."
	case errors.Is(err, context.Canceled):
		status = 408
		message = "Request canceled."
	}

	return SadResponse(message), status
}
