package dto

import "github.com/google/uuid"

type CursorToken struct {
	ID    uuid.UUID `json:"id"`
	Value any       `json:"value"`
}
