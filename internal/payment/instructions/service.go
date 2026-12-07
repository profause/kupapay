package payment

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"go.uber.org/fx"
)

var ErrInvalidInstructions = errors.New("payment instructions request is invalid")

var directionPattern = regexp.MustCompile(`^[A-Z]{3}_[A-Z]{3}$`)

type Service interface {
	Instructions(ctx context.Context, request PaymentInstructionsRequest) (*PaymentInstructionsResponse, error)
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
		return nil, errors.New("payment instructions store is required")
	}
	return &service{store: p.Store}, nil
}

// Instructions resolves the pool account the sender must pay into for the
// chosen payment method. The direction's source currency scopes the lookup so
// a method from another corridor can never return an account.
func (s *service) Instructions(ctx context.Context, request PaymentInstructionsRequest) (*PaymentInstructionsResponse, error) {
	direction := strings.ToUpper(strings.TrimSpace(request.Direction))
	method := strings.TrimSpace(request.Method)
	if !directionPattern.MatchString(direction) || method == "" {
		return nil, ErrInvalidInstructions
	}
	currency, _, _ := strings.Cut(direction, "_")

	resolved, err := s.store.GetActiveMethod(ctx, currency, method)
	if err != nil {
		return nil, err
	}

	response := &PaymentInstructionsResponse{
		Direction:       direction,
		Method:          resolved.Method.Name,
		Alias:           resolved.Method.Alias,
		Type:            resolved.Method.Type,
		Currency:        resolved.Method.SupportedCurrency,
		Account:         resolved.Method.PoolAccount,
		ReferenceFormat: resolved.Method.ReferenceFormat,
	}
	if resolved.Provider != nil {
		response.ProviderName = resolved.Provider.Name
	}
	return response, nil
}
