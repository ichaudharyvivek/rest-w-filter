package domain

import "github.com/google/uuid"

type CursorPage[T any] struct {
	Items      []T
	Count      int
	HasNext    bool
	NextCursor *Cursor
}

type Cursor struct {
	ID    uuid.UUID
	Value any
}
