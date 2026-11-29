package fees

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

func TestFeeCalculateFee(t *testing.T) {
	tests := []struct {
		name   string
		fee    Fee
		amount decimal.Decimal
		want   decimal.Decimal
	}{
		{
			name:   "fixed returns the fee value",
			fee:    Fee{Type: "FIXED", Value: decimal.NewFromInt(3)},
			amount: decimal.NewFromInt(500),
			want:   decimal.NewFromInt(3),
		},
		{
			name:   "percent returns a percentage of the amount",
			fee:    Fee{Type: "PERCENT", Value: decimal.NewFromInt(2)},
			amount: decimal.NewFromInt(250),
			want:   decimal.NewFromInt(5),
		},
		{
			name:   "percent rounds to two decimal places",
			fee:    Fee{Type: "PERCENT", Value: decimal.NewFromFloat(2.5)},
			amount: decimal.NewFromFloat(100.05),
			want:   decimal.NewFromFloat(2.5),
		},
		{
			name: "range with fixed type returns the range value",
			fee: Fee{Type: "RANGE", Ranges: []FeeRange{
				{Type: FeeTypeFixed, MinimumAmount: decimal.NewFromInt(1), MaximumAmount: decimal.NewFromInt(99), Value: decimal.NewFromInt(1)},
				{Type: FeeTypeFixed, MinimumAmount: decimal.NewFromInt(100), MaximumAmount: decimal.NewFromInt(999), Value: decimal.NewFromInt(7)},
			}},
			amount: decimal.NewFromInt(150),
			want:   decimal.NewFromInt(7),
		},
		{
			name: "range with percent type returns a percentage of the amount",
			fee: Fee{Type: "RANGE", Ranges: []FeeRange{
				{Type: FeeTypeFixed, MinimumAmount: decimal.NewFromInt(1), MaximumAmount: decimal.NewFromInt(99), Value: decimal.NewFromInt(1)},
				{Type: FeeTypePercent, MinimumAmount: decimal.NewFromInt(100), MaximumAmount: decimal.NewFromInt(999), Value: decimal.NewFromFloat(1.5)},
			}},
			amount: decimal.NewFromInt(200),
			want:   decimal.NewFromInt(3),
		},
		{
			name: "range bounds are inclusive",
			fee: Fee{Type: "RANGE", Ranges: []FeeRange{
				{Type: FeeTypeFixed, MinimumAmount: decimal.NewFromInt(100), MaximumAmount: decimal.NewFromInt(999), Value: decimal.NewFromInt(7)},
			}},
			amount: decimal.NewFromInt(100),
			want:   decimal.NewFromInt(7),
		},
		{
			name: "range without a type is treated as fixed",
			fee: Fee{Type: "RANGE", Ranges: []FeeRange{
				{MinimumAmount: decimal.NewFromInt(1), MaximumAmount: decimal.NewFromInt(99), Value: decimal.NewFromInt(5)},
			}},
			amount: decimal.NewFromInt(50),
			want:   decimal.NewFromInt(5),
		},
		{
			name:   "lowercase type is normalized",
			fee:    Fee{Type: " fixed ", Value: decimal.NewFromInt(4)},
			amount: decimal.NewFromInt(10),
			want:   decimal.NewFromInt(4),
		},
		{
			name:   "unset type means no fee",
			fee:    Fee{},
			amount: decimal.NewFromInt(10),
			want:   decimal.Zero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fee.CalculateFee(tt.amount)
			if err != nil {
				t.Fatalf("CalculateFee() error = %v", err)
			}
			if !got.Equal(tt.want) {
				t.Fatalf("CalculateFee() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestFeeCalculateFeeErrors(t *testing.T) {
	tests := []struct {
		name   string
		fee    Fee
		amount decimal.Decimal
		want   error
	}{
		{
			name: "amount outside every range",
			fee: Fee{Type: "RANGE", Ranges: []FeeRange{
				{Type: FeeTypeFixed, MinimumAmount: decimal.NewFromInt(1), MaximumAmount: decimal.NewFromInt(99), Value: decimal.NewFromInt(1)},
			}},
			amount: decimal.NewFromInt(100),
			want:   ErrFeeRangeNotFound,
		},
		{
			name:   "range fee without ranges",
			fee:    Fee{Type: "RANGE"},
			amount: decimal.NewFromInt(100),
			want:   ErrFeeRangeNotFound,
		},
		{
			name: "range with an unsupported type",
			fee: Fee{Type: "RANGE", Ranges: []FeeRange{
				{Type: "TIERED", MinimumAmount: decimal.NewFromInt(1), MaximumAmount: decimal.NewFromInt(99), Value: decimal.NewFromInt(1)},
			}},
			amount: decimal.NewFromInt(50),
			want:   ErrUnsupportedFeeType,
		},
		{
			name:   "unknown fee type",
			fee:    Fee{Type: "TIERED"},
			amount: decimal.NewFromInt(100),
			want:   ErrUnsupportedFeeType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.fee.CalculateFee(tt.amount); !errors.Is(err, tt.want) {
				t.Fatalf("CalculateFee() error = %v, want %v", err, tt.want)
			}
		})
	}
}
