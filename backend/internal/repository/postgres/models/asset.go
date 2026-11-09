package models

import (
	"time"

	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/domain"

	"github.com/google/uuid"
)

type Asset struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Name             string         `gorm:"type:varchar(255)"`
	Description      *string        `gorm:"type:text"`
	Owner            *string        `gorm:"type:varchar(255)"`
	AssetType        string         `gorm:"type:varchar(50)"`
	Criticality      int            `gorm:"type:integer"`
	RiskScore        *float64       `gorm:"type:double precision"`
	IsInternetFacing bool           `gorm:"type:boolean"`
	Tags             []string       `gorm:"type:text[]"`
	OpenPorts        []int          `gorm:"type:integer[]"`
	Metadata         map[string]any `gorm:"type:jsonb;serializer:json"`
	Vulnerabilities  []any          `gorm:"type:jsonb;serializer:json"`
	LastSeenAt       *time.Time     `gorm:"type:timestamptz"`
	CreatedAt        time.Time      `gorm:"type:timestamptz"`
	UpdatedAt        time.Time      `gorm:"type:timestamptz"`
}

func (Asset) TableName() string {
	return "assets"
}

func (a Asset) ToDomain() domain.Asset {
	asset := domain.Asset{
		ID:               a.ID,
		Name:             a.Name,
		Description:      a.Description,
		Owner:            a.Owner,
		AssetType:        a.AssetType,
		Criticality:      a.Criticality,
		IsInternetFacing: a.IsInternetFacing,
		Tags:             a.Tags,
		OpenPorts:        a.OpenPorts,
		Metadata:         a.Metadata,
		Vulnerabilities:  a.Vulnerabilities,
		LastSeenAt:       a.LastSeenAt,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
	}
	if a.RiskScore != nil {
		asset.RiskScore = *a.RiskScore
	}
	return asset
}
