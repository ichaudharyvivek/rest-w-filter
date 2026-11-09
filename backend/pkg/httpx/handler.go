package httpx

import (
	"context"
	"net/http"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

const serverErrMsg = "something went wrong"

// HandlerFunc is an HTTP handler that can return an error.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Handle converts a [HandlerFunc] to an [http.HandlerFunc] and writes any error it returns.
func Handle(f HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			write(w, r, err)
		}
	}
}

func write(w http.ResponseWriter, r *http.Request, err error) {
	status, message := resolve(err)
	if errorsx.Is(err, context.Canceled) {
		return
	}
	_ = JSON(w, status, Response{Success: false, Error: message})
}

func resolve(err error) (status int, message string) {
	var ae *errorsx.AppError
	if errorsx.As(err, &ae) {
		if ae.Status >= http.StatusInternalServerError {
			return ae.Status, serverErrMsg
		}
		return ae.Status, ae.Message
	}

	var fe FieldErrors
	if errorsx.As(err, &fe) {
		return http.StatusBadRequest, fe.Error()
	}

	return http.StatusInternalServerError, serverErrMsg
}
