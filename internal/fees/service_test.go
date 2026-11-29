package fees

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type feeRepositoryStub struct {
	fee       *Fee
	err       error
	direction string
	amount    decimal.Decimal
}

func (s *feeRepositoryStub) Create(_ context.Context, fee *Fee) (*Fee, error) {
	s.fee = fee
	return fee, s.err
}

func (s *feeRepositoryStub) GetByID(context.Context, uuid.UUID) (*Fee, error) {
	return s.fee, s.err
}

func (s *feeRepositoryStub) List(context.Context) ([]Fee, error) {
	if s.fee == nil {
		return []Fee{}, s.err
	}
	return []Fee{*s.fee}, s.err
}

func (s *feeRepositoryStub) Update(_ context.Context, fee *Fee) (*Fee, error) {
	s.fee = fee
	return fee, s.err
}

func (s *feeRepositoryStub) Delete(context.Context, uuid.UUID) error {
	return s.err
}

func (s *feeRepositoryStub) GetByDirection(_ context.Context, amount decimal.Decimal, direction string) (*Fee, error) {
	s.amount = amount
	s.direction = direction
	return s.fee, s.err
}

func TestServiceCreateNormalizesFeeAndRanges(t *testing.T) {
	store := new(feeRepositoryStub)
	service := &service{store: store}
	request := FeeRequest{
		Direction:     " usd_ghs ",
		Type:          " range ",
		PaymentMethod: " bank ",
		Ranges: []FeeRangeRequest{{
			Type:          " percent ",
			MinimumAmount: decimal.NewFromInt(10),
			MaximumAmount: decimal.NewFromInt(100),
			Value:         decimal.NewFromInt(2),
		}},
	}

	created, err := service.Create(context.Background(), request)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Direction != "USD_GHS" || created.Type != "RANGE" || created.PaymentMethod != "BANK" {
		t.Fatalf("Create() normalized fee = %+v", created)
	}
	if len(created.Ranges) != 1 || created.Ranges[0].MinimumAmount.Cmp(decimal.NewFromInt(10)) != 0 ||
		created.Ranges[0].Type != FeeTypePercent {
		t.Fatalf("Create() ranges = %+v", created.Ranges)
	}
}

func TestServiceRejectsInvalidFee(t *testing.T) {
	service := &service{store: new(feeRepositoryStub)}
	tests := []struct {
		name    string
		request FeeRequest
	}{
		{
			name: "unsupported fee type",
			request: FeeRequest{
				Direction:     "USD_GHS",
				Type:          "UNKNOWN",
				PaymentMethod: "BANK",
			},
		},
		{
			name: "range maximum is not greater than minimum",
			request: FeeRequest{
				Direction:     "USD_GHS",
				Type:          "RANGE",
				PaymentMethod: "BANK",
				Ranges: []FeeRangeRequest{{
					Type:          "FIXED",
					MinimumAmount: decimal.NewFromInt(10),
					MaximumAmount: decimal.NewFromInt(10),
				}},
			},
		},
		{
			name: "range fee has no ranges",
			request: FeeRequest{
				Direction:     "USD_GHS",
				Type:          "RANGE",
				PaymentMethod: "BANK",
			},
		},
		{
			name: "range has an unsupported type",
			request: FeeRequest{
				Direction:     "USD_GHS",
				Type:          "RANGE",
				PaymentMethod: "BANK",
				Ranges: []FeeRangeRequest{{
					Type:          "RANGE",
					MinimumAmount: decimal.NewFromInt(1),
					MaximumAmount: decimal.NewFromInt(9),
				}},
			},
		},
		{
			name: "range has no type",
			request: FeeRequest{
				Direction:     "USD_GHS",
				Type:          "RANGE",
				PaymentMethod: "BANK",
				Ranges: []FeeRangeRequest{{
					MinimumAmount: decimal.NewFromInt(1),
					MaximumAmount: decimal.NewFromInt(9),
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Create(context.Background(), tt.request)
			if !errors.Is(err, ErrInvalidFee) {
				t.Fatalf("Create() error = %v, want %v", err, ErrInvalidFee)
			}
		})
	}
}
