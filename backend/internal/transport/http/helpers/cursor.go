package helpers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/transport/http/dto"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

var ErrInvalidCursor = &errorsx.AppError{Status: http.StatusBadRequest, Message: "invalid cursor"}

func EncodeCursor(position *domain.Cursor) (string, error) {
	if position == nil {
		return "", nil
	}
	raw, err := json.Marshal(dto.CursorToken(*position))
	if err != nil {
		return "", errorsx.Wrap(err, "encode cursor")
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func DecodeCursor(cursor string) (*domain.Cursor, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, errorsx.Wrap(ErrInvalidCursor, "decode cursor")
	}
	var token dto.CursorToken
	if err := json.Unmarshal(raw, &token); err != nil {
		return nil, errorsx.Wrap(ErrInvalidCursor, "decode cursor")
	}
	position := domain.Cursor(token)
	return &position, nil
}
