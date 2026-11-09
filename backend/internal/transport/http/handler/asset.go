package handler

import (
	"context"
	"net/http"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/transport/http/helpers"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/httpx"
	obs "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/observability"

	"github.com/go-chi/chi/v5"
)

type AssetService interface {
	List(ctx context.Context, params *domain.CursorListParams) (*domain.CursorPage[domain.Asset], error)
}

type AssetHandler struct {
	service AssetService
}

func NewAssetHandler(service AssetService) *AssetHandler {
	return &AssetHandler{
		service: service,
	}
}

func (h *AssetHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/assets", func(r chi.Router) {
			r.Get("/", httpx.Handle(h.List))
		})
	})
}

func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	tag := "AssetHandler.List"

	params, err := helpers.ParseAssetsListParams(r)
	if err != nil {
		obs.Log(ctx).Error().Err(err).Str("tag", tag).Msg("failed to parse request params")
		return err
	}

	page, err := h.service.List(ctx, params)
	if err != nil {
		obs.Log(ctx).Error().Err(err).Str("tag", tag).Msg("failed to fetch assets")
		return err
	}

	nextCursor, err := helpers.EncodeCursor(page.NextCursor)
	if err != nil {
		obs.Log(ctx).Error().Err(err).Str("tag", tag).Msg("failed to encode next cursor")
		return err
	}

	return httpx.JSON(w, http.StatusOK, httpx.Response{
		Success: true,
		Data:    page.Items,
		Meta: &httpx.Meta{
			Pagination: httpx.CursorPagination{
				Limit:      len(page.Items),
				Count:      page.Count,
				HasNext:    page.HasNext,
				NextCursor: nextCursor,
			},
		},
	})
}
