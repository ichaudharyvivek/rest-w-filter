package domain

import (
	"fmt"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"
)

type FilterType string

const (
	FilterTypeJSON FilterType = "json"
	FilterTypeDSL  FilterType = "dsl"
)

func (t FilterType) IsValid() bool {
	return t == FilterTypeJSON || t == FilterTypeDSL
}

type SortOrder string

const (
	SortOrderASC  SortOrder = "asc"
	SortOrderDESC SortOrder = "desc"
)

func (t SortOrder) IsValid() bool {
	return t == SortOrderASC || t == SortOrderDESC
}

type Sort struct {
	Field string
	Order SortOrder
}

func (s Sort) String() string {
	return fmt.Sprintf("%s:%s", s.Field, s.Order)
}

type CursorListParams struct {
	Limit  int
	Sort   Sort
	Cursor *Cursor
	Filter filter.Expr
}

type OffsetListParams struct {
	Offset int
	Limit  int
	Sort   Sort
	Filter filter.Expr
}
