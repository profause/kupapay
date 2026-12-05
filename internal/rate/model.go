package rate

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
)

type Rate struct {
	ID        uuid.UUID
	CrossRate decimal.Decimal `json:"crossRate" validate:"omitempty"`
	BuyRate   decimal.Decimal `json:"buyRate"`
	MidRate   decimal.Decimal `json:"midRate"`
	SellRate  decimal.Decimal `json:"sellRate"`
	Margin    decimal.Decimal `json:"-" validate:"omitempty"`
	Direction string          `json:"direction" validate:"omitempty"`
	CreatedAt time.Time       `json:"createdAt" validate:"omitempty"`
	UpdatedAt time.Time       `json:"updatedAt" validate:"omitempty"`
}

type RateModel struct {
	bun.BaseModel `bun:"table:rates,alias:auth_client"`
	ID            uuid.UUID       `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	CrossRate     decimal.Decimal `bun:"cross_rate,nullzero,type:numeric" json:"baseRate"`
	BuyRate       decimal.Decimal `bun:"buy_rate,nullzero,type:numeric" json:"buy"`
	MidRate       decimal.Decimal `bun:"mid_rate,nullzero,type:numeric" json:"mid"`
	SellRate      decimal.Decimal `bun:"sell_rate,nullzero,type:numeric" json:"sell"`
	Margin        decimal.Decimal `bun:"margin,type:numeric" json:"margin"`
	Direction     string          `bun:"direction,nullzero,type:varchar,unique" json:"direction"`
	CreatedAt     time.Time       `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp" validate:"omitempty"`
	UpdatedAt     time.Time       `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp" validate:"omitempty"`
}

func (model *RateModel) toRate() *Rate {
	return &Rate{
		ID:        model.ID,
		CrossRate: model.CrossRate,
		BuyRate:   model.BuyRate,
		MidRate:   model.MidRate,
		SellRate:  model.SellRate,
		Margin:    model.Margin,
		Direction: model.Direction,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}

type ExchangeRateFilterDTO struct {
	FromCcy string `query:"fromCcy" validate:"required" example:"GHS"`
	ToCcy   string `query:"toCcy" validate:"required" example:"XOF"`
}

// RateObject is the swagger response model for a single upstream exchange rate.
// It mirrors the provider payload returned by FetchRates.
type RateObject struct {
	Date  string  `json:"date" example:"2026-12-05"`
	Base  string  `json:"base" example:"USD"`
	Quote string  `json:"quote" example:"GHS"`
	Rate  float64 `json:"rate" example:"12.5"`
}
