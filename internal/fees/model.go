package fees

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
)

const (
	FeeTypeRange   = "RANGE"
	FeeTypeFixed   = "FIXED"
	FeeTypePercent = "PERCENT"
)

var (
	ErrFeeRangeNotFound   = errors.New("amount does not fall within any fee range")
	ErrUnsupportedFeeType = errors.New("unsupported fee type")
)

type Fee struct {
	ID            uuid.UUID       `json:"id"`
	Direction     string          `json:"direction"`
	Type          string          `json:"type" example:"RANGE,FIXED,PERCENT"`
	PaymentMethod string          `json:"paymentMethod" example:"GLOBAL,BANK,MOBILEMONEY"`
	Value         decimal.Decimal `json:"value"`
	Ranges        []FeeRange      `json:"ranges"`
}

type FeeRange struct {
	ID            uuid.UUID       `json:"id"`
	MinimumAmount decimal.Decimal `json:"minimumAmount"`
	MaximumAmount decimal.Decimal `json:"maximumAmount"`
	Type          string          `json:"type" example:"FIXED,PERCENT"`
	Value         decimal.Decimal `json:"value"`
}

// CalculateFee returns the fee charged for amount. FIXED charges Value, PERCENT
// charges Value percent of amount, and RANGE charges the first range whose
// bounds contain amount, applying that range's own type. An unset fee type
// means no fee applies.
func (f Fee) CalculateFee(amount decimal.Decimal) (decimal.Decimal, error) {
	switch strings.ToUpper(strings.TrimSpace(f.Type)) {
	case "":
		return decimal.Zero, nil
	case FeeTypeFixed:
		return f.Value, nil
	case FeeTypePercent:
		return percentOf(amount, f.Value), nil
	case FeeTypeRange:
		for _, feeRange := range f.Ranges {
			if amount.GreaterThanOrEqual(feeRange.MinimumAmount) &&
				amount.LessThanOrEqual(feeRange.MaximumAmount) {
				return feeRange.CalculateFee(amount)
			}
		}
		return decimal.Zero, fmt.Errorf("%w for amount %s", ErrFeeRangeNotFound, amount)
	default:
		return decimal.Zero, fmt.Errorf("%w: %q", ErrUnsupportedFeeType, f.Type)
	}
}

// CalculateFee returns the fee for amount using the range type. A range without
// a type is treated as FIXED.
func (r FeeRange) CalculateFee(amount decimal.Decimal) (decimal.Decimal, error) {
	switch strings.ToUpper(strings.TrimSpace(r.Type)) {
	case "", FeeTypeFixed:
		return r.Value, nil
	case FeeTypePercent:
		return percentOf(amount, r.Value), nil
	default:
		return decimal.Zero, fmt.Errorf("%w: %q", ErrUnsupportedFeeType, r.Type)
	}
}

func percentOf(amount, percent decimal.Decimal) decimal.Decimal {
	return amount.Mul(percent).Div(decimal.NewFromInt(100)).Round(2)
}

type FeeModel struct {
	bun.BaseModel `bun:"table:fees,alias:fee"`
	ID            uuid.UUID       `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	Direction     string          `bun:"direction,notnull,type:varchar"`
	Type          string          `bun:"type,notnull,type:varchar"`
	PaymentMethod string          `bun:"payment_method,notnull,type:varchar"`
	Value         decimal.Decimal `bun:"value,notnull,type:numeric"`
	Ranges        []FeeRangeModel `bun:"rel:has-many,join:id=fee_id"`
	CreatedAt     time.Time       `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	UpdatedAt     time.Time       `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
}

type FeeRangeModel struct {
	bun.BaseModel `bun:"table:fee_ranges,alias:fee_range"`
	ID            uuid.UUID       `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	Type          string          `bun:"type,notnull,type:varchar"`
	FeeID         uuid.UUID       `bun:"fee_id,type:uuid,notnull"`
	Fee           *FeeModel       `bun:"rel:belongs-to,join:fee_id=id"`
	MinimumAmount decimal.Decimal `bun:"minimum_amount,notnull,type:numeric"`
	MaximumAmount decimal.Decimal `bun:"maximum_amount,notnull,type:numeric"`
	Value         decimal.Decimal `bun:"value,notnull,type:numeric"`
}

func (model *FeeModel) toFee() *Fee {
	fee := &Fee{
		ID:            model.ID,
		Direction:     model.Direction,
		Type:          model.Type,
		PaymentMethod: model.PaymentMethod,
		Value:         model.Value,
		Ranges:        make([]FeeRange, 0, len(model.Ranges)),
	}
	for _, feeRange := range model.Ranges {
		fee.Ranges = append(fee.Ranges, FeeRange{
			ID:            feeRange.ID,
			MinimumAmount: feeRange.MinimumAmount,
			MaximumAmount: feeRange.MaximumAmount,
			Type:          feeRange.Type,
			Value:         feeRange.Value,
		})
	}
	return fee
}
