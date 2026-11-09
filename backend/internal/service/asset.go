package service

import (
	"context"

	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

type AssetRepository interface {
	GetAll(ctx context.Context, params *domain.CursorListParams) ([]domain.Asset, int, error)
}

type AssetService struct {
	repo AssetRepository
}

func NewAssetService(repo AssetRepository) *AssetService {
	return &AssetService{
		repo: repo,
	}
}

func (s *AssetService) List(ctx context.Context, params *domain.CursorListParams) (*domain.CursorPage[domain.Asset], error) {
	sortField := domain.AssetField(params.Sort.Field)

	// One extra row tells us whether a next page exists.
	query := *params
	query.Limit = params.Limit + 1
	assets, count, err := s.repo.GetAll(ctx, &query)
	if err != nil {
		return nil, errorsx.Wrap(err, "failed to query assets")
	}

	page := &domain.CursorPage[domain.Asset]{Items: assets, Count: count}
	if len(assets) <= params.Limit {
		return page, nil
	}

	page.Items = assets[:params.Limit]
	page.HasNext = true
	last := page.Items[len(page.Items)-1]
	page.NextCursor = &domain.Cursor{Value: last.SortValue(sortField), ID: last.ID}
	return page, nil
}
