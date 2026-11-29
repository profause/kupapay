package quote

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/fees"
	"github.com/profause/kupapay/internal/rate"
	"github.com/profause/kupapay/pkg/providers/frankfurter"
	"github.com/shopspring/decimal"
)

type repositoryStub struct {
	existing    *Quote
	lookupErr   error
	created     *Quote
	updated     *Quote
	lookupCalls int
	identifier  string
	amount      decimal.Decimal
	direction   string
}

func (s *repositoryStub) Create(_ context.Context, quote *Quote) (*QuoteModel, error) {
	s.created = quote
	feesJSON, err := json.Marshal(quote.Fees)
	if err != nil {
		return nil, err
	}
	return &QuoteModel{
		ID:         quote.ID,
		Identifier: quote.Identifier,
		Amount:     quote.Amount,
		Direction:  quote.Direction,
		Fees:       feesJSON,
		Rate:       &rate.RateModel{MidRate: decimal.NewFromInt(12)},
		CreatedAt:  quote.CreatedAt,
		UpdatedAt:  quote.UpdatedAt,
		ExpiresAt:  quote.ExpiresAt,
	}, nil
}

func (s *repositoryStub) GetByID(context.Context, uuid.UUID) (*Quote, error) {
	return s.existing, nil
}

func (s *repositoryStub) ListActive(context.Context, time.Time) ([]Quote, error) {
	return nil, nil
}

func (s *repositoryStub) Update(_ context.Context, quote *Quote) (*Quote, error) {
	s.updated = quote
	return quote, nil
}

func (*repositoryStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func (s *repositoryStub) GetByIdentifier(_ context.Context, identifier string, amount decimal.Decimal, direction string) (*Quote, error) {
	s.lookupCalls++
	s.identifier = identifier
	s.amount = amount
	s.direction = direction
	if s.lookupErr != nil {
		return nil, s.lookupErr
	}
	if s.existing == nil {
		return nil, ErrNotFound
	}
	return s.existing, nil
}

type rateStub struct {
	exchanges int
}

func (*rateStub) FetchRates(context.Context, string) (*[]frankfurter.RateObject, error) {
	return nil, nil
}

func (s *rateStub) Exchange(context.Context, string, string) (*rate.Rate, error) {
	s.exchanges++
	return &rate.Rate{ID: uuid.New(), MidRate: decimal.NewFromInt(12)}, nil
}

type feesStub struct {
	fee *fees.Fee
}

func (*feesStub) Create(context.Context, fees.FeeRequest) (*fees.Fee, error) {
	return nil, nil
}

func (*feesStub) GetByID(context.Context, uuid.UUID) (*fees.Fee, error) {
	return nil, nil
}

func (*feesStub) List(context.Context) ([]fees.Fee, error) {
	return nil, nil
}

func (*feesStub) Update(context.Context, uuid.UUID, fees.FeeRequest) (*fees.Fee, error) {
	return nil, nil
}

func (*feesStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func (s *feesStub) GetByDirection(context.Context, decimal.Decimal, string) (*fees.Fee, error) {
	if s.fee == nil {
		return nil, fees.ErrNotFound
	}
	return s.fee, nil
}

var quoteRequest = GetQuoteDTO{
	Amount:         decimal.NewFromInt(100),
	Identifier:     "merchant-1",
	SourceCcy:      "usd",
	DestinationCcy: "ghs",
}

func TestCreateReturnsActiveExistingQuote(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	existing := &Quote{
		ID:         uuid.New(),
		Identifier: "merchant-1",
		Amount:     decimal.NewFromInt(100),
		Direction:  "USD_GHS",
		Rate:       rate.Rate{ID: uuid.New(), MidRate: decimal.NewFromInt(12)},
		Fees:       fees.Fee{Type: fees.FeeTypePercent, Value: decimal.NewFromInt(1)},
		CreatedAt:  now.Add(-2 * time.Minute),
		ExpiresAt:  now.Add(time.Minute),
	}
	store := &repositoryStub{existing: existing}
	rates := new(rateStub)
	svc := &service{store: store, rates: rates, fee: new(feesStub), now: func() time.Time { return now }}

	got, err := svc.Create(context.Background(), quoteRequest)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.lookupCalls != 1 {
		t.Fatalf("GetByIdentifier calls = %d, want 1", store.lookupCalls)
	}
	if store.identifier != "merchant-1" || store.direction != "USD_GHS" ||
		!store.amount.Equal(decimal.NewFromInt(100)) {
		t.Fatalf("GetByIdentifier args = %q, %s, %q", store.identifier, store.amount, store.direction)
	}
	if !got.Fee.Equal(decimal.NewFromInt(1)) {
		t.Fatalf("Create() fee = %s, want 1", got.Fee)
	}
	if !got.ExpiresAt.Equal(existing.ExpiresAt) {
		t.Fatalf("Create() expiresAt = %s, want %s", got.ExpiresAt, existing.ExpiresAt)
	}
	if store.created != nil || store.updated != nil {
		t.Fatal("Create() wrote an existing active quote")
	}
	if rates.exchanges != 0 {
		t.Fatalf("Exchange calls = %d, want 0", rates.exchanges)
	}
}

func TestCreateRefreshesExpiredQuote(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	existing := &Quote{
		ID:         uuid.New(),
		Identifier: "merchant-1",
		Amount:     decimal.NewFromInt(100),
		Direction:  "USD_GHS",
		Rate:       rate.Rate{ID: uuid.New(), MidRate: decimal.NewFromInt(11)},
		CreatedAt:  now.Add(-time.Hour),
		ExpiresAt:  now.Add(-time.Minute),
	}
	store := &repositoryStub{existing: existing}
	svc := &service{
		store: store,
		rates: new(rateStub),
		fee:   &feesStub{fee: &fees.Fee{Type: fees.FeeTypeFixed, Value: decimal.NewFromInt(2)}},
		now:   func() time.Time { return now },
	}

	got, err := svc.Create(context.Background(), quoteRequest)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created != nil {
		t.Fatal("Create() inserted a new quote instead of refreshing the expired one")
	}
	if store.updated == nil {
		t.Fatal("Create() did not update the expired quote")
	}
	if store.updated.ID != existing.ID {
		t.Fatalf("Create() updated quote ID = %s, want %s", store.updated.ID, existing.ID)
	}
	if !store.updated.CreatedAt.Equal(existing.CreatedAt) {
		t.Fatalf("Create() createdAt = %s, want %s", store.updated.CreatedAt, existing.CreatedAt)
	}
	wantExpiry := now.Add(QuoteLifetime)
	if !store.updated.ExpiresAt.Equal(wantExpiry) || !got.ExpiresAt.Equal(wantExpiry) {
		t.Fatalf("Create() expiresAt = %s / %s, want %s", store.updated.ExpiresAt, got.ExpiresAt, wantExpiry)
	}
	if !got.Fee.Equal(decimal.NewFromInt(2)) {
		t.Fatalf("Create() fee = %s, want 2", got.Fee)
	}
}

func TestCreateStoresNewQuoteWhenNoMatch(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	store := &repositoryStub{}
	svc := &service{store: store, rates: new(rateStub), fee: new(feesStub), now: func() time.Time { return now }}

	got, err := svc.Create(context.Background(), quoteRequest)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.lookupCalls != 1 {
		t.Fatalf("GetByIdentifier calls = %d, want 1", store.lookupCalls)
	}
	if store.created == nil {
		t.Fatal("Create() did not insert a new quote")
	}
	if store.updated != nil {
		t.Fatal("Create() updated a quote that does not exist")
	}
	if !store.created.CreatedAt.Equal(now) || !store.created.ExpiresAt.Equal(now.Add(QuoteLifetime)) {
		t.Fatalf("Create() stored timestamps = %s / %s", store.created.CreatedAt, store.created.ExpiresAt)
	}
	if !got.ExpiresAt.Equal(now.Add(QuoteLifetime)) {
		t.Fatalf("Create() expiresAt = %s, want %s", got.ExpiresAt, now.Add(QuoteLifetime))
	}
}

func TestCreateReturnsLookupError(t *testing.T) {
	store := &repositoryStub{lookupErr: errors.New("database unavailable")}
	rates := new(rateStub)
	svc := &service{store: store, rates: rates, fee: new(feesStub), now: time.Now}

	_, err := svc.Create(context.Background(), quoteRequest)
	if err == nil || !strings.Contains(err.Error(), "read existing quote") {
		t.Fatalf("Create() error = %v, want existing quote error", err)
	}
	if rates.exchanges != 0 || store.created != nil {
		t.Fatal("Create() continued after a lookup failure")
	}
}

func TestCreateRejectsInvalidRequestBeforeLookup(t *testing.T) {
	store := &repositoryStub{}
	svc := &service{store: store, rates: new(rateStub), fee: new(feesStub), now: time.Now}

	request := quoteRequest
	request.Amount = decimal.Zero
	if _, err := svc.Create(context.Background(), request); !errors.Is(err, ErrInvalidQuote) {
		t.Fatalf("Create() error = %v, want %v", err, ErrInvalidQuote)
	}
	if store.lookupCalls != 0 {
		t.Fatalf("GetByIdentifier calls = %d, want 0", store.lookupCalls)
	}
}
