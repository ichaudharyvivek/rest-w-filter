package domain

import (
	"regexp"
	f "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"
	v "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter/validate"
	"time"

	"github.com/google/uuid"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type AssetField string

type Asset struct {
	ID               uuid.UUID
	Name             string
	Description      *string
	Owner            *string
	AssetType        string
	Criticality      int
	RiskScore        float64
	IsInternetFacing bool
	Tags             []string
	OpenPorts        []int
	Metadata         map[string]any
	Vulnerabilities  []any
	LastSeenAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

const (
	AssetID               AssetField = "id"
	AssetName             AssetField = "name"
	AssetDescription      AssetField = "description"
	AssetOwner            AssetField = "owner"
	AssetType             AssetField = "assetType"
	AssetCriticality      AssetField = "criticality"
	AssetRiskScore        AssetField = "riskScore"
	AssetIsInternetFacing AssetField = "isInternetFacing"
	AssetTags             AssetField = "tags"
	AssetOpenPorts        AssetField = "openPorts"
	AssetMetadata         AssetField = "metadata"
	AssetVulnerabilities  AssetField = "vulnerabilities"
	AssetLastSeenAt       AssetField = "lastSeenAt"
	AssetCreatedAt        AssetField = "createdAt"
	AssetUpdatedAt        AssetField = "updatedAt"
)

var AssetFieldSortable = []AssetField{
	AssetID,
	AssetName,
	AssetOwner,
	AssetRiskScore,
	AssetLastSeenAt,
	AssetCreatedAt,
	AssetUpdatedAt,
}

var AssetDefaultSort = Sort{
	Field: string(AssetID),
	Order: SortOrderDESC,
}

var AssetFieldFilterable = v.Schema[AssetField]{
	Fields: map[AssetField]v.Field{
		AssetID: {
			Kind:  f.KindString,
			Ops:   []f.Op{f.OpEq, f.OpNe, f.OpIn, f.OpNotIn},
			Rules: []f.Rule{f.Pattern(uuidPattern)},
		},
		AssetName: {
			Kind:  f.KindString,
			Ops:   []f.Op{f.OpEq, f.OpNe, f.OpContains, f.OpNotContains},
			Rules: []f.Rule{f.MaxLen(255)},
		},
		AssetOwner: {
			Kind:  f.KindString,
			Ops:   []f.Op{f.OpEq, f.OpNe, f.OpIn, f.OpNotIn, f.OpEmpty, f.OpNotEmpty},
			Rules: []f.Rule{f.MaxLen(255)},
		},
		AssetType: {
			Kind:  f.KindString,
			Ops:   []f.Op{f.OpEq, f.OpNe, f.OpIn, f.OpNotIn},
			Rules: []f.Rule{f.MaxLen(50)},
		},
		AssetCriticality: {
			Kind:  f.KindInt,
			Ops:   []f.Op{f.OpEq, f.OpNe, f.OpGt, f.OpGte, f.OpLt, f.OpLte, f.OpIn, f.OpNotIn},
			Rules: []f.Rule{f.IntMin(1), f.IntMax(5)},
		},
		AssetRiskScore: {
			Kind:  f.KindFloat,
			Ops:   []f.Op{f.OpEq, f.OpNe, f.OpGt, f.OpGte, f.OpLt, f.OpLte, f.OpEmpty, f.OpNotEmpty},
			Rules: []f.Rule{f.FloatMin(0), f.FloatMax(10)},
		},
		AssetIsInternetFacing: {
			Kind: f.KindBool,
			Ops:  []f.Op{f.OpEq, f.OpNe},
		},
		AssetTags: {
			Kind:   f.KindString,
			Ops:    []f.Op{f.OpIn, f.OpNotIn, f.OpEmpty, f.OpNotEmpty},
			IsList: true,
		},
		AssetOpenPorts: {
			Kind:   f.KindInt,
			Ops:    []f.Op{f.OpIn, f.OpNotIn, f.OpEmpty, f.OpNotEmpty},
			Rules:  []f.Rule{f.IntMin(1), f.IntMax(65535)},
			IsList: true,
		},
		AssetLastSeenAt: {
			Kind: f.KindTime,
			Ops:  []f.Op{f.OpGt, f.OpGte, f.OpLt, f.OpLte, f.OpEmpty, f.OpNotEmpty},
		},
		AssetCreatedAt: {
			Kind: f.KindTime,
			Ops:  []f.Op{f.OpGt, f.OpGte, f.OpLt, f.OpLte},
		},
		AssetUpdatedAt: {
			Kind: f.KindTime,
			Ops:  []f.Op{f.OpGt, f.OpGte, f.OpLt, f.OpLte},
		},
	},
}

func (a Asset) SortValue(field AssetField) any {
	switch field {
	case AssetName:
		return a.Name
	case AssetOwner:
		return a.Owner
	case AssetRiskScore:
		return a.RiskScore
	case AssetLastSeenAt:
		return a.LastSeenAt
	case AssetCreatedAt:
		return a.CreatedAt
	case AssetUpdatedAt:
		return a.UpdatedAt
	default:
		return a.ID
	}
}
