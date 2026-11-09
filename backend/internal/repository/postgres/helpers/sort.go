package helpers

import (
	"net/http"
	"time"

	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"
)

const idColumn = "id"

var errInvalidCursor = &errorsx.AppError{Status: http.StatusBadRequest, Message: "invalid cursor"}

type SortColumn struct {
	Name     string
	Kind     filter.Kind
	Nullable bool
}

type SortSpec map[string]SortColumn

func BuildOrder(sort domain.Sort, spec SortSpec) (string, error) {
	column, ok := spec[sort.Field]
	if !ok {
		return "", errorsx.Newf("unknown sort field %q", sort.Field)
	}
	direction := sortDirection(sort.Order)
	switch {
	case column.Name == idColumn:
		return idColumn + " " + direction, nil
	case column.Nullable:
		return column.Name + " " + direction + " NULLS LAST, id " + direction, nil
	}
	return column.Name + " " + direction + ", id " + direction, nil
}

func BuildCursor(sort domain.Sort, cursor *domain.Cursor, spec SortSpec) (string, []any, error) {
	column, ok := spec[sort.Field]
	if !ok {
		return "", nil, errorsx.Newf("unknown sort field %q", sort.Field)
	}
	after := ">"
	if sort.Order == domain.SortOrderDESC {
		after = "<"
	}

	if column.Name == idColumn {
		return idColumn + " " + after + " ?", []any{cursor.ID}, nil
	}

	if cursor.Value == nil {
		if !column.Nullable {
			return "", nil, errorsx.Wrap(errInvalidCursor, "null cursor value for non-nullable sort field")
		}
		return "(" + column.Name + " IS NULL AND id " + after + " ?)", []any{cursor.ID}, nil
	}

	value, err := cursorValue(column.Kind, cursor.Value)
	if err != nil {
		return "", nil, err
	}
	query := "(" + column.Name + " " + after + " ? OR (" + column.Name + " = ? AND id " + after + " ?)"
	if column.Nullable {
		query += " OR " + column.Name + " IS NULL"
	}
	query += ")"
	return query, []any{value, value, cursor.ID}, nil
}

func sortDirection(order domain.SortOrder) string {
	if order == domain.SortOrderDESC {
		return "DESC"
	}
	return "ASC"
}

func cursorValue(kind filter.Kind, value any) (any, error) {
	switch kind {
	case filter.KindString:
		if s, ok := value.(string); ok {
			return s, nil
		}
	case filter.KindFloat:
		if f, ok := value.(float64); ok {
			return f, nil
		}
	case filter.KindTime:
		if s, ok := value.(string); ok {
			if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
				return t, nil
			}
		}
	}
	return nil, errorsx.Wrap(errInvalidCursor, "cursor value does not match the sort field")
}
