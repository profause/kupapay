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
	list        []*QuoteModel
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

func (s *repositoryStub) GetByID(context.Context, uuid.UUID) (*QuoteModel, error) {
	return quoteModelFromQuote(s.existing), nil
}

func (s *repositoryStub) ListActive(context.Context, time.Time) ([]*QuoteModel, error) {
	return s.list, nil
}

func (s *repositoryStub) Update(_ context.Context, quote *Quote) (*QuoteModel, error) {
	s.updated = quote
	return quoteModelFromQuote(quote), nil
}

func (*repositoryStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func (s *repositoryStub) GetByIdentifier(_ context.Context, identifier string, amount decimal.Decimal, direction string) (*QuoteModel, error) {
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
	return quoteModelFromQuote(s.existing), nil
}

// quoteModelFromQuote builds the stored representation the repository returns
// from a domain quote, mirroring what the bun store would load.
func quoteModelFromQuote(quote *Quote) *QuoteModel {
	if quote == nil {
		return nil
	}
	feesJSON, err := json.Marshal(quote.Fees)
	if err != nil {
		feesJSON = nil
	}
	return &QuoteModel{
		ID:         quote.ID,
		RateID:     quote.Rate.ID,
		Rate:       rateToModel(quote.Rate),
		Identifier: quote.Identifier,
		Amount:     quote.Amount,
		Direction:  quote.Direction,
		Fees:       feesJSON,
		CreatedAt:  quote.CreatedAt,
		UpdatedAt:  quote.UpdatedAt,
		ExpiresAt:  quote.ExpiresAt,
	}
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

func TestListConvertsModelsAndFiltersExpired(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	active := &Quote{
		ID:         uuid.New(),
		Identifier: "merchant-1",
		Amount:     decimal.NewFromInt(100),
		Direction:  "GHS_XOF",
		ExpiresAt:  now.Add(time.Minute),
	}
	expired := &Quote{
		ID:        uuid.New(),
		ExpiresAt: now.Add(-time.Minute),
	}
	store := &repositoryStub{list: []*QuoteModel{
		quoteModelFromQuote(active),
		quoteModelFromQuote(expired),
	}}
	svc := &service{store: store, rates: new(rateStub), fee: new(feesStub), now: func() time.Time { return now }}

	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("List() returned %d quotes, want 1", len(got))
	}
	if got[0].ID != active.ID {
		t.Errorf("List() quote ID = %s, want %s", got[0].ID, active.ID)
	}
}

func TestListPropagatesMalformedFeeSnapshot(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	store := &repositoryStub{list: []*QuoteModel{{
		ID:        uuid.New(),
		Fees:      json.RawMessage(`{`),
		ExpiresAt: now.Add(time.Minute),
	}}}
	svc := &service{store: store, rates: new(rateStub), fee: new(feesStub), now: func() time.Time { return now }}

	if _, err := svc.List(context.Background()); err == nil {
		t.Fatal("List() error = nil, want malformed fee snapshot error")
	}
}
