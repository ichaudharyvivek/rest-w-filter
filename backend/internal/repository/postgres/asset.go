package repository

import (
	"context"

	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/repository/postgres/helpers"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/repository/postgres/models"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"

	"gorm.io/gorm"
)

var assetSort = helpers.SortSpec{
	string(domain.AssetID):         {Name: "id", Kind: filter.KindString},
	string(domain.AssetName):       {Name: "name", Kind: filter.KindString},
	string(domain.AssetOwner):      {Name: "owner", Kind: filter.KindString, Nullable: true},
	string(domain.AssetRiskScore):  {Name: "risk_score", Kind: filter.KindFloat, Nullable: true},
	string(domain.AssetLastSeenAt): {Name: "last_seen_at", Kind: filter.KindTime, Nullable: true},
	string(domain.AssetCreatedAt):  {Name: "created_at", Kind: filter.KindTime},
	string(domain.AssetUpdatedAt):  {Name: "updated_at", Kind: filter.KindTime},
}

type AssetRepository struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

func (r *AssetRepository) GetAll(ctx context.Context, params *domain.CursorListParams) ([]domain.Asset, int, error) {
	query := r.db.WithContext(ctx).Model(&models.Asset{}).Session(&gorm.Session{})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errorsx.Wrap(err, "count assets")
	}

	order, err := helpers.BuildOrder(params.Sort, assetSort)
	if err != nil {
		return nil, 0, errorsx.Wrap(err, "build asset order")
	}
	page := query.Order(order).Limit(params.Limit)

	if params.Cursor != nil {
		cursorQuery, cursorArgs, err := helpers.BuildCursor(params.Sort, params.Cursor, assetSort)
		if err != nil {
			return nil, 0, errorsx.Wrap(err, "build asset cursor")
		}
		page = page.Where(cursorQuery, cursorArgs...)
	}

	var rows []models.Asset
	if err := page.Find(&rows).Error; err != nil {
		return nil, 0, errorsx.Wrap(err, "list assets")
	}

	assets := make([]domain.Asset, len(rows))
	for i, row := range rows {
		assets[i] = row.ToDomain()
	}
	return assets, int(total), nil
}
