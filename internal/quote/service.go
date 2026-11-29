package quote

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/fees"
	"github.com/profause/kupapay/internal/rate"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

const QuoteLifetime = 3 * time.Minute

var (
	ErrInvalidQuote = errors.New("amount, identifier, and currencies are required; amount must be positive")
	ErrExpired      = errors.New("quote has expired")
)

type Service interface {
	Create(ctx context.Context, request GetQuoteDTO) (*GetQuoteResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Quote, error)
	List(ctx context.Context) ([]Quote, error)
	Update(ctx context.Context, id uuid.UUID, request GetQuoteDTO) (*Quote, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

var _ repository = (*Store)(nil)
var _ Service = (*service)(nil)

type service struct {
	store repository
	rates rate.Service
	fee   fees.Service
	now   func() time.Time
}

type ServiceParams struct {
	fx.In

	Store repository
	Rates rate.Service
	Fee   fees.Service
}

func NewService(p ServiceParams) (Service, error) {
	if p.Store == nil {
		return nil, errors.New("quote store is required")
	}
	if p.Rates == nil {
		return nil, errors.New("rate service is required")
	}
	if p.Fee == nil {
		return nil, errors.New("fee service is required")
	}
	return &service{store: p.Store, rates: p.Rates, fee: p.Fee, now: time.Now}, nil
}

func (s *service) Create(ctx context.Context, request GetQuoteDTO) (*GetQuoteResponse, error) {
	quote, err := s.buildQuote(ctx, request)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	quote.CreatedAt = now
	quote.UpdatedAt = now
	quote.ExpiresAt = now.Add(QuoteLifetime)
	quoteModel, err := s.store.Create(ctx, quote)
	if err != nil {
		return nil, err
	}
	return quoteModel.toQuoteResponse()
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Quote, error) {
	quote, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !s.now().Before(quote.ExpiresAt) {
		return nil, ErrExpired
	}
	return quote, nil
}

func (s *service) List(ctx context.Context) ([]Quote, error) {
	now := s.now()
	quotes, err := s.store.ListActive(ctx, now)
	if err != nil {
		return nil, err
	}
	active := quotes[:0]
	for _, quote := range quotes {
		if now.Before(quote.ExpiresAt) {
			active = append(active, quote)
		}
	}
	return active, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, request GetQuoteDTO) (*Quote, error) {
	existing, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	updated, err := s.buildQuote(ctx, request)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	updated.ID = existing.ID
	updated.CreatedAt = existing.CreatedAt
	updated.UpdatedAt = now
	updated.ExpiresAt = now.Add(QuoteLifetime)
	return s.store.Update(ctx, updated)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func (s *service) buildQuote(ctx context.Context, request GetQuoteDTO) (*Quote, error) {
	request.Identifier = strings.TrimSpace(request.Identifier)
	request.SourceCcy = strings.ToUpper(strings.TrimSpace(request.SourceCcy))
	request.DestinationCcy = strings.ToUpper(strings.TrimSpace(request.DestinationCcy))
	if request.Amount.Cmp(decimal.Zero) <= 0 ||
		request.Identifier == "" ||
		request.SourceCcy == "" ||
		request.DestinationCcy == "" {
		return nil, ErrInvalidQuote
	}

	direction := request.SourceCcy + "_" + request.DestinationCcy
	exchangeRate, err := s.rates.Exchange(ctx, request.SourceCcy, request.DestinationCcy)
	if err != nil {
		return nil, fmt.Errorf("calculate quote rate: %w", err)
	}
	if exchangeRate == nil || exchangeRate.ID == uuid.Nil {
		return nil, errors.New("rate service returned a rate without a persisted ID")
	}

	var quoteFees fees.Fee
	storedFee, err := s.fee.GetByDirection(ctx, request.Amount, direction)
	switch {
	case err == nil:
		quoteFees = *storedFee
	case !errors.Is(err, fees.ErrNotFound):
		return nil, fmt.Errorf("read quote fee: %w", err)
	}

	return &Quote{
		Rate:       *exchangeRate,
		Identifier: request.Identifier,
		Amount:     request.Amount,
		Direction:  direction,
		Fees:       quoteFees,
	}, nil
}
