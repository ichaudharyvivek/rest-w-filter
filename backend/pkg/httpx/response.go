package httpx

import (
	"encoding/json"
	"net/http"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

// Response is the struct that is sent to the user.
type Response struct {
	Success bool     `json:"success"`
	Error   string   `json:"error,omitempty"`
	Errors  []string `json:"errors,omitempty"`
	Message string   `json:"message,omitempty"`
	Data    any      `json:"data,omitempty"`
	Meta    *Meta    `json:"meta,omitempty"`
}

// Meta holds information about the response that is not part of the data.
type Meta struct {
	// Pagination is a [CursorPagination] or an [OffsetPagination].
	Pagination any `json:"pagination,omitempty"`
}

type CursorPagination struct {
	Limit      int    `json:"limit"`
	Count      int    `json:"count"`
	HasNext    bool   `json:"hasNext"`
	NextCursor string `json:"nextCursor,omitempty"`
}

type OffsetPagination struct {
	Count   int  `json:"count"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasNext bool `json:"hasNext"`
}

// JSON writes body as a JSON response with the given status.
func JSON(w http.ResponseWriter, status int, body any) error {
	if body == nil {
		w.WriteHeader(status)
		return nil
	}

	data, err := json.Marshal(body)
	if err != nil {
		return errorsx.Wrap(err, "failed to marshal response")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		return errorsx.Wrap(err, "failed to write data")
	}
	return nil
}
