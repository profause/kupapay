package fees

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

var ErrInvalidFee = errors.New("fee fields and ranges are invalid")

type Service interface {
	Create(ctx context.Context, request FeeRequest) (*Fee, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Fee, error)
	List(ctx context.Context) ([]Fee, error)
	Update(ctx context.Context, id uuid.UUID, request FeeRequest) (*Fee, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByDirection(ctx context.Context, amount decimal.Decimal, direction string) (*Fee, error)
}

var _ repository = (*Store)(nil)
var _ Service = (*service)(nil)

type service struct {
	store repository
}

type ServiceParams struct {
	fx.In

	Store repository
}

func NewService(p ServiceParams) (Service, error) {
	if p.Store == nil {
		return nil, errors.New("fee store is required")
	}
	return &service{store: p.Store}, nil
}

func (s *service) Create(ctx context.Context, request FeeRequest) (*Fee, error) {
	fee, err := feeFromRequest(request)
	if err != nil {
		return nil, err
	}
	return s.store.Create(ctx, fee)
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Fee, error) {
	return s.store.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context) ([]Fee, error) {
	return s.store.List(ctx)
}

func (s *service) Update(ctx context.Context, id uuid.UUID, request FeeRequest) (*Fee, error) {
	fee, err := feeFromRequest(request)
	if err != nil {
		return nil, err
	}
	fee.ID = id
	return s.store.Update(ctx, fee)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func feeFromRequest(request FeeRequest) (*Fee, error) {
	fee := &Fee{
		Direction:     strings.ToUpper(strings.TrimSpace(request.Direction)),
		Type:          strings.ToUpper(strings.TrimSpace(request.Type)),
		PaymentMethod: strings.ToUpper(strings.TrimSpace(request.PaymentMethod)),
		Value:         request.Value,
		Ranges:        make([]FeeRange, 0, len(request.Ranges)),
	}
	if fee.Direction == "" || !validFeeType(fee.Type) ||
		!validPaymentMethod(fee.PaymentMethod) || fee.Value.IsNegative() {
		return nil, ErrInvalidFee
	}
	if fee.Type == FeeTypeRange && len(request.Ranges) == 0 {
		return nil, ErrInvalidFee
	}
	if fee.Type != FeeTypeRange && len(request.Ranges) > 0 {
		return nil, ErrInvalidFee
	}

	for _, requestRange := range request.Ranges {
		rangeType, ok := normalizeRangeType(requestRange.Type)
		if !ok ||
			requestRange.MinimumAmount.IsNegative() ||
			requestRange.MaximumAmount.Cmp(requestRange.MinimumAmount) <= 0 ||
			requestRange.Value.IsNegative() {
			return nil, ErrInvalidFee
		}
		fee.Ranges = append(fee.Ranges, FeeRange{
			Type:          rangeType,
			MinimumAmount: requestRange.MinimumAmount,
			MaximumAmount: requestRange.MaximumAmount,
			Value:         requestRange.Value,
		})
	}
	return fee, nil
}

func normalizeRangeType(value string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case FeeTypeFixed:
		return FeeTypeFixed, true
	case FeeTypePercent, "PERCENTAGE":
		return FeeTypePercent, true
	default:
		return "", false
	}
}

func validFeeType(value string) bool {
	switch value {
	case FeeTypeRange, FeeTypeFixed, FeeTypePercent:
		return true
	default:
		return false
	}
}

func validPaymentMethod(value string) bool {
	switch value {
	case "GLOBAL", "BANK", "MOBILEMONEY":
		return true
	default:
		return false
	}
}

func (s service) GetByDirection(ctx context.Context, amount decimal.Decimal, direction string) (*Fee, error) {
	return s.store.GetByDirection(ctx, amount, direction)
}
