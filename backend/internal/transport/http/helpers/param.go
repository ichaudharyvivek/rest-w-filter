package helpers

import (
	"net/http"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter/validate"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/httpx"
	"slices"
	"strings"
)

const (
	pOffset     string = "offset"
	pCursor     string = "cursor"
	pLimit      string = "limit"
	pSort       string = "sort"
	pFilter     string = "filter"
	pFilterType string = "filterType"
)

const (
	MaxLimit     int = 100
	DefaultLimit int = 10
)

var (
	errInvalidFilter = &errorsx.AppError{Status: http.StatusBadRequest, Message: "failed to parse and validate filter"}
)

func ParseAssetsListParams(r *http.Request) (*domain.CursorListParams, error) {
	// Filter
	var expr filter.Expr
	rawf, err := httpx.QueryParam[string](r, pFilter)
	if err != nil {
		return nil, err
	}
	if rawf != "" {
		expr, err = validate.ParseJSON(rawf, domain.AssetFieldFilterable)
		if errorsx.Is(err, validate.ErrInvalidFilter) {
			return nil, errorsx.Wrap(errInvalidFilter, "failed to process filter")
		}
		if err != nil {
			return nil, errorsx.Wrap(err, "failed to process filter")
		}
	}

	// Sort
	sort := domain.AssetDefaultSort
	raws, err := httpx.QueryParam[string](r, pSort)
	if err != nil {
		return nil, err
	}
	if raws != "" {
		f, o, ok := strings.Cut(raws, ":")
		order := domain.SortOrder(o)
		if !ok || f == "" || !order.IsValid() {
			return nil, httpx.FieldErrors{{Field: pSort, Message: "sort must be <field>:asc|desc"}}
		}
		if !slices.Contains(domain.AssetFieldSortable, domain.AssetField(f)) {
			return nil, httpx.FieldErrors{{Field: pSort, Message: "sort field is not sortable"}}
		}
		sort = domain.Sort{Field: f, Order: order}
	}

	// Limit
	limit, err := httpx.QueryParam[int](r, pLimit)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	// Cursor
	rawc, err := httpx.QueryParam[string](r, pCursor)
	if err != nil {
		return nil, err
	}
	cursor, err := DecodeCursor(rawc)
	if err != nil {
		return nil, err
	}

	return &domain.CursorListParams{
		Limit:  limit,
		Sort:   sort,
		Filter: expr,
		Cursor: cursor,
	}, nil
}
