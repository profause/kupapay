package quote

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/fees"
	"github.com/profause/kupapay/internal/rate"
	"github.com/shopspring/decimal"
)

func TestQuoteModelToQuoteDecodesFeeSnapshot(t *testing.T) {
	feeID := uuid.New()
	rangeID := uuid.New()
	feeJSON, err := json.Marshal(fees.Fee{
		ID:            feeID,
		Direction:     "USD_GHS",
		Type:          "RANGE",
		PaymentMethod: "BANK",
		Ranges: []fees.FeeRange{{
			ID:            rangeID,
			MinimumAmount: decimal.NewFromInt(1),
			MaximumAmount: decimal.NewFromInt(10),
			Value:         decimal.NewFromInt(2),
		}},
	})
	if err != nil {
		t.Fatalf("marshal fee snapshot: %v", err)
	}

	got, err := (&QuoteModel{Fees: feeJSON}).toQuote()
	if err != nil {
		t.Fatalf("toQuote() error = %v", err)
	}
	if got.Fees.ID != feeID || len(got.Fees.Ranges) != 1 || got.Fees.Ranges[0].ID != rangeID {
		t.Fatalf("toQuote() fees = %+v", got.Fees)
	}
}

func TestQuoteModelToQuoteReturnsMalformedFeeSnapshotError(t *testing.T) {
	if _, err := (&QuoteModel{Fees: json.RawMessage(`{`)}).toQuote(); err == nil {
		t.Fatal("toQuote() error = nil, want malformed snapshot error")
	}
}

func TestQuoteModelToQuoteResponseCalculatesFeeByType(t *testing.T) {
	tests := []struct {
		name   string
		fee    fees.Fee
		amount decimal.Decimal
		want   decimal.Decimal
	}{
		{
			name:   "fixed fee",
			fee:    fees.Fee{Type: fees.FeeTypeFixed, Value: decimal.NewFromInt(3)},
			amount: decimal.NewFromInt(500),
			want:   decimal.NewFromInt(3),
		},
		{
			name:   "percent fee",
			fee:    fees.Fee{Type: fees.FeeTypePercent, Value: decimal.NewFromInt(2)},
			amount: decimal.NewFromInt(250),
			want:   decimal.NewFromInt(5),
		},
		{
			name: "range fee",
			fee: fees.Fee{Type: fees.FeeTypeRange, Ranges: []fees.FeeRange{
				{MinimumAmount: decimal.NewFromInt(100), MaximumAmount: decimal.NewFromInt(999), Value: decimal.NewFromInt(7)},
			}},
			amount: decimal.NewFromInt(150),
			want:   decimal.NewFromInt(7),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feeJSON, err := json.Marshal(tt.fee)
			if err != nil {
				t.Fatalf("marshal fee snapshot: %v", err)
			}
			model := &QuoteModel{
				Identifier: "merchant-1",
				Amount:     tt.amount,
				Fees:       feeJSON,
				Rate:       &rate.RateModel{MidRate: decimal.NewFromFloat(12.5)},
			}

			got, err := model.ToQuoteResponse()
			if err != nil {
				t.Fatalf("ToQuoteResponse() error = %v", err)
			}
			if !got.Fee.Equal(tt.want) {
				t.Fatalf("ToQuoteResponse() fee = %s, want %s", got.Fee, tt.want)
			}
			if !got.ExchangeRate.Equal(model.Rate.MidRate) {
				t.Fatalf("ToQuoteResponse() exchange rate = %s, want %s", got.ExchangeRate, model.Rate.MidRate)
			}
		})
	}
}

func TestQuoteResponseSplitsDirectionIntoCurrencies(t *testing.T) {
	tests := []struct {
		name        string
		direction   string
		wantSend    string
		wantReceive string
	}{
		{name: "currency pair", direction: "USD_GHS", wantSend: "USD", wantReceive: "GHS"},
		{name: "missing separator", direction: "USD", wantSend: "USD", wantReceive: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := QuoteResponse(&Quote{
				Direction: tt.direction,
				Amount:    decimal.NewFromInt(100),
				Fees:      fees.Fee{Type: fees.FeeTypeFixed, Value: decimal.NewFromInt(2)},
			})
			if err != nil {
				t.Fatalf("quoteResponse() error = %v", err)
			}
			if got.SendCurrency != tt.wantSend || got.ReceiveCurrency != tt.wantReceive {
				t.Fatalf("quoteResponse() currencies = %q/%q, want %q/%q",
					got.SendCurrency, got.ReceiveCurrency, tt.wantSend, tt.wantReceive)
			}
		})
	}
}

func TestQuoteModelToQuoteResponsePropagatesFeeRangeError(t *testing.T) {
	feeJSON, err := json.Marshal(fees.Fee{Type: fees.FeeTypeRange})
	if err != nil {
		t.Fatalf("marshal fee snapshot: %v", err)
	}
	model := &QuoteModel{
		Amount: decimal.NewFromInt(150),
		Fees:   feeJSON,
		Rate:   &rate.RateModel{},
	}

	if _, err := model.ToQuoteResponse(); !errors.Is(err, fees.ErrFeeRangeNotFound) {
		t.Fatalf("ToQuoteResponse() error = %v, want %v", err, fees.ErrFeeRangeNotFound)
	}
}
