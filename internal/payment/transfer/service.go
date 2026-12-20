package transfer

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/quote"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

var (
	ErrInvalidTransfer = errors.New("transfer fields are invalid")
	ErrQuoteNotFound   = errors.New("quote not found")
	ErrQuoteExpired    = errors.New("quote has expired")
)

var (
	directionPattern        = regexp.MustCompile(`^[A-Z]{3}_[A-Z]{3}$`)
	reconciliationIDPattern = regexp.MustCompile(`^\d{8}$`)
)

// quoteSource is the narrow quote dependency the transfer service needs.
// Create returns the active quote for the identifier/amount/direction, or a
// freshly priced one when none exists or the previous one expired, so a
// transfer can always be backed by a live quote.
type quoteSource interface {
	Create(ctx context.Context, request quote.GetQuoteDTO) (*quote.GetQuoteResponse, error)
}

type Service interface {
	Create(ctx context.Context, request TransferRequest) (*TransferResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*TransferResponse, error)
	List(ctx context.Context) ([]TransferResponse, error)
	Update(ctx context.Context, id uuid.UUID, request TransferRequest) (*TransferResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

var _ repository = (*Store)(nil)
var _ Service = (*service)(nil)

type service struct {
	store  repository
	quotes quoteSource
	now    func() time.Time
}

type ServiceParams struct {
	fx.In

	Store  repository
	Quotes quoteSource
}

func NewService(p ServiceParams) (Service, error) {
	if p.Store == nil {
		return nil, errors.New("transfer store is required")
	}
	if p.Quotes == nil {
		return nil, errors.New("quote store is required")
	}
	return &service{store: p.Store, quotes: p.Quotes, now: time.Now}, nil
}

func (s *service) Create(ctx context.Context, request TransferRequest) (*TransferResponse, error) {
	request, err := normalizeTransferRequest(request)
	if err != nil {
		return nil, err
	}

	pricing, err := s.resolveQuote(ctx, request)
	if err != nil {
		return nil, err
	}

	reconciliationID := rand.Intn(90000000) + 10000000 // random 8-digit number
	now := s.now().UTC()
	model := &TransferModel{
		ID:                uuid.New(),
		Amount:            request.Amount,
		Direction:         request.Direction,
		Reference:         request.Reference,
		Identifier:        request.Identifier,
		Beneficiary:       request.Beneficiary,
		Sender:            request.Sender,
		QuoteID:           pricing.ID,
		Status:            StatusDraft,
		ReconcilisationID: strconv.Itoa(reconciliationID),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	created, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}
	created.Quote = pricing
	return created, nil
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*TransferResponse, error) {
	return s.store.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context) ([]TransferResponse, error) {
	return s.store.List(ctx)
}

func (s *service) Update(ctx context.Context, id uuid.UUID, request TransferRequest) (*TransferResponse, error) {
	existing, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	request, err = normalizeTransferRequest(request)
	if err != nil {
		return nil, err
	}

	status := existing.Status
	if request.Status != "" {
		status = request.Status
	}

	pricing, err := s.resolveQuote(ctx, request)
	if err != nil {
		return nil, err
	}

	updated, err := s.store.Update(ctx, &TransferModel{
		ID:          id,
		Amount:      request.Amount,
		Direction:   request.Direction,
		Reference:   request.Reference,
		Identifier:  request.Identifier,
		Beneficiary: request.Beneficiary,
		Sender:      request.Sender,
		QuoteID:     pricing.ID,
		Status:      status,
		UpdatedAt:   s.now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	updated.Quote = pricing
	return updated, nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func (s *service) resolveQuote(ctx context.Context, request TransferRequest) (*quote.GetQuoteResponse, error) {
	sourceCcy, destinationCcy, ok := strings.Cut(request.Direction, "_")
	if !ok {
		return nil, ErrInvalidTransfer
	}

	// Create returns the active quote for this identifier, amount, and
	// direction, reprices it when it has expired, and creates one when no
	// quote exists yet. Either way the transfer ends up with a live quote.
	priced, err := s.quotes.Create(ctx, quote.GetQuoteDTO{
		Amount:         request.Amount,
		Identifier:     request.Identifier,
		SourceCcy:      sourceCcy,
		DestinationCcy: destinationCcy,
	})
	if err != nil {
		if errors.Is(err, quote.ErrInvalidQuote) {
			return nil, ErrInvalidTransfer
		}
		return nil, fmt.Errorf("create quote: %w", err)
	}
	if priced == nil {
		return nil, ErrQuoteNotFound
	}
	return priced, nil
}

func normalizeTransferRequest(request TransferRequest) (TransferRequest, error) {
	request.Reference = strings.TrimSpace(request.Reference)
	request.Identifier = strings.TrimSpace(request.Identifier)
	request.Direction = strings.ToUpper(strings.TrimSpace(request.Direction))

	request.Beneficiary.Name = strings.TrimSpace(request.Beneficiary.Name)
	request.Beneficiary.Address = strings.TrimSpace(request.Beneficiary.Address)
	request.Beneficiary.PaymentMethod = strings.ToUpper(strings.TrimSpace(request.Beneficiary.PaymentMethod))
	request.Beneficiary.AccountNumber = strings.TrimSpace(request.Beneficiary.AccountNumber)

	request.Sender.Name = strings.TrimSpace(request.Sender.Name)
	request.Sender.Address = strings.TrimSpace(request.Sender.Address)
	request.Sender.MobileNumber = strings.TrimSpace(request.Sender.MobileNumber)

	if request.Status != "" {
		status, ok := NormalizeStatus(request.Status)
		if !ok {
			return request, ErrInvalidTransfer
		}
		request.Status = status
	}

	switch {
	case request.Amount.Cmp(decimal.Zero) <= 0,
		!directionPattern.MatchString(request.Direction),
		request.Reference == "",
		request.Identifier == "",
		request.Beneficiary.Name == "",
		request.Beneficiary.Address == "",
		request.Beneficiary.PaymentMethod == "",
		request.Beneficiary.AccountNumber == "",
		request.Sender.Name == "":
		return request, ErrInvalidTransfer
	}
	return request, nil
}
