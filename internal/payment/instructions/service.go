package payment

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/fx"
)

var (
	ErrInvalidInstructions       = errors.New("payment instructions request is invalid")
	ErrInvalidPaymentInstruction = errors.New("payment instruction fields are invalid")
)

var directionPattern = regexp.MustCompile(`^[A-Z]{3}_[A-Z]{3}$`)

type Service interface {
	Instruction(ctx context.Context, request PaymentInstructionsRequest) (*PaymentInstructionResponse, error)
	Create(ctx context.Context, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error)
	Update(ctx context.Context, id uuid.UUID, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error)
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
func (s *service) Instruction(ctx context.Context, request PaymentInstructionsRequest) (*PaymentInstructionResponse, error) {
	direction := strings.ToUpper(strings.TrimSpace(request.Direction))
	method := strings.TrimSpace(request.Method)
	if !directionPattern.MatchString(direction) || method == "" {
		return nil, ErrInvalidInstructions
	}
	resolved, err := s.store.GetInstruction(ctx, direction, method)
	if err != nil {
		return nil, err
	}

	identifier := strings.TrimSpace(request.Identifier)
	if identifier != "" {
		transfer, err := s.store.GetDraftTransfer(ctx, identifier, direction)
		if err != nil {
			return nil, err
		}
		if transfer != nil {
			resolved.Instruction.ReferenceFormat = transfer.ReconcilisationID
		}
	}

	response := resolved.Instruction.ToInstructionResponse()
	return response, nil
}

func (s *service) Create(ctx context.Context, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error) {
	normalized, err := normalizePaymentInstruction(request)
	if err != nil {
		return nil, err
	}
	return s.store.Create(ctx, normalized)
}

func (s *service) Update(ctx context.Context, id uuid.UUID, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidPaymentInstruction
	}
	normalized, err := normalizePaymentInstruction(request)
	if err != nil {
		return nil, err
	}
	return s.store.Update(ctx, id, normalized)
}

func normalizePaymentInstruction(request CreatePaymentInstructionRequest) (CreatePaymentInstructionRequest, error) {
	request.Direction = strings.ToUpper(strings.TrimSpace(request.Direction))
	request.MethodID = strings.TrimSpace(request.MethodID)
	request.Account = strings.TrimSpace(request.Account)
	request.AccountName = strings.TrimSpace(request.AccountName)
	request.ReferenceFormat = strings.TrimSpace(request.ReferenceFormat)

	if !directionPattern.MatchString(request.Direction) ||
		request.MethodID == "" ||
		request.Account == "" ||
		request.AccountName == "" {
		return request, ErrInvalidPaymentInstruction
	}
	if _, err := uuid.Parse(request.MethodID); err != nil {
		return request, ErrInvalidPaymentInstruction
	}
	return request, nil
}
