package transfer

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/quote"
	"github.com/shopspring/decimal"
)

var testNow = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

type storeStub struct {
	createErr error
	updateErr error
	getErr    error
	deleteErr error

	created  *TransferModel
	updated  *TransferModel
	deleted  uuid.UUID
	list     []TransferResponse
	existing *TransferResponse
}

func (s *storeStub) Create(_ context.Context, transfer *TransferModel) (*TransferResponse, error) {
	s.created = transfer
	if s.createErr != nil {
		return nil, s.createErr
	}
	return transfer.ToResponse()
}

func (s *storeStub) GetByID(_ context.Context, id uuid.UUID) (*TransferResponse, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.existing != nil {
		return s.existing, nil
	}
	return &TransferResponse{ID: id, Status: StatusDraft}, nil
}

func (s *storeStub) List(context.Context) ([]TransferResponse, error) {
	return s.list, nil
}

func (s *storeStub) Update(_ context.Context, transfer *TransferModel) (*TransferResponse, error) {
	s.updated = transfer
	if s.updateErr != nil {
		return nil, s.updateErr
	}
	return transfer.ToResponse()
}

func (s *storeStub) Delete(_ context.Context, id uuid.UUID) error {
	s.deleted = id
	return s.deleteErr
}

type quoteSourceStub struct {
	created    *quote.GetQuoteResponse
	createErr  error
	createReqs []quote.GetQuoteDTO
}

func (s *quoteSourceStub) Create(_ context.Context, request quote.GetQuoteDTO) (*quote.GetQuoteResponse, error) {
	s.createReqs = append(s.createReqs, request)
	return s.created, s.createErr
}

func pricedQuote() *quote.GetQuoteResponse {
	return &quote.GetQuoteResponse{
		ID:         uuid.New(),
		Identifier: "merchant-1",
		Amount:     decimal.NewFromInt(500),
		Direction:  "GHS_XOF",
		ExpiresAt:  testNow.Add(time.Minute),
	}
}

func validTransferRequest() TransferRequest {
	return TransferRequest{
		Amount:     decimal.NewFromInt(500),
		Direction:  "GHS_XOF",
		Reference:  "KP-123456",
		Identifier: "merchant-1",
		Beneficiary: Beneficiary{
			Name:          "Ama Kone",
			Address:       "Abidjan",
			PaymentMethod: "BANK",
			AccountNumber: "CI-001",
		},
		Sender: Sender{Name: "Kofi Mensah", MobileNumber: "+233200000000"},
	}
}

func newServiceUnderTest(store *storeStub, quotes *quoteSourceStub) *service {
	return &service{store: store, quotes: quotes, now: func() time.Time { return testNow }}
}

func TestServiceCreateCreatesDraftTransfer(t *testing.T) {
	store := new(storeStub)
	pricing := pricedQuote()
	quotes := &quoteSourceStub{created: pricing}
	svc := newServiceUnderTest(store, quotes)

	request := validTransferRequest()
	request.Direction = " ghs_xof "
	request.Identifier = " merchant-1 "
	request.Reference = " KP-123456 "
	request.Beneficiary.PaymentMethod = " bank "

	got, err := svc.Create(context.Background(), request)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if store.created == nil {
		t.Fatal("Create() did not persist a transfer")
	}
	if store.created.Status != StatusDraft {
		t.Errorf("status = %q, want %q", store.created.Status, StatusDraft)
	}
	if store.created.QuoteID != pricing.ID {
		t.Errorf("quote ID = %s, want %s", store.created.QuoteID, pricing.ID)
	}
	if store.created.Direction != "GHS_XOF" || store.created.Reference != "KP-123456" ||
		store.created.Identifier != "merchant-1" || store.created.Beneficiary.PaymentMethod != "BANK" {
		t.Errorf("stored transfer was not normalized: %+v", store.created)
	}
	if !store.created.CreatedAt.Equal(testNow) || !store.created.UpdatedAt.Equal(testNow) {
		t.Errorf("timestamps = %s/%s, want %s", store.created.CreatedAt, store.created.UpdatedAt, testNow)
	}
	if got.Quote != pricing {
		t.Errorf("response quote = %+v, want the resolved quote", got.Quote)
	}
	if len(quotes.createReqs) != 1 {
		t.Fatalf("quote create calls = %d, want 1", len(quotes.createReqs))
	}
	createRequest := quotes.createReqs[0]
	if createRequest.Identifier != "merchant-1" || !createRequest.Amount.Equal(request.Amount) ||
		createRequest.SourceCcy != "GHS" || createRequest.DestinationCcy != "XOF" {
		t.Errorf("quote create request = %+v", createRequest)
	}
}

func TestServiceCreateGeneratesReconciliationID(t *testing.T) {
	store := new(storeStub)
	svc := newServiceUnderTest(store, &quoteSourceStub{created: pricedQuote()})

	got, err := svc.Create(context.Background(), validTransferRequest())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created == nil {
		t.Fatal("Create() did not persist a transfer")
	}
	if !regexp.MustCompile(`^\d{8}$`).MatchString(store.created.ReconcilisationID) {
		t.Errorf("stored reconciliation ID = %q, want 8 digits", store.created.ReconcilisationID)
	}
	if got.ReconcilisationID != store.created.ReconcilisationID {
		t.Errorf("response reconciliation ID = %q, want %q", got.ReconcilisationID, store.created.ReconcilisationID)
	}
}

func TestServiceCreateRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*TransferRequest)
	}{
		{name: "zero amount", mutate: func(r *TransferRequest) { r.Amount = decimal.Zero }},
		{name: "negative amount", mutate: func(r *TransferRequest) { r.Amount = decimal.NewFromInt(-1) }},
		{name: "malformed direction", mutate: func(r *TransferRequest) { r.Direction = "GHSXOF" }},
		{name: "empty reference", mutate: func(r *TransferRequest) { r.Reference = " " }},
		{name: "empty identifier", mutate: func(r *TransferRequest) { r.Identifier = " " }},
		{name: "empty beneficiary name", mutate: func(r *TransferRequest) { r.Beneficiary.Name = " " }},
		{name: "empty account number", mutate: func(r *TransferRequest) { r.Beneficiary.AccountNumber = " " }},
		{name: "empty sender name", mutate: func(r *TransferRequest) { r.Sender.Name = " " }},
		{name: "unknown status", mutate: func(r *TransferRequest) { r.Status = "UNKNOWN" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(storeStub)
			quotes := &quoteSourceStub{created: pricedQuote()}
			request := validTransferRequest()
			tt.mutate(&request)

			_, err := newServiceUnderTest(store, quotes).Create(context.Background(), request)
			if !errors.Is(err, ErrInvalidTransfer) {
				t.Fatalf("Create() error = %v, want %v", err, ErrInvalidTransfer)
			}
			if len(quotes.createReqs) != 0 {
				t.Errorf("quote create called %d times for an invalid request", len(quotes.createReqs))
			}
			if store.created != nil {
				t.Error("invalid request was persisted")
			}
		})
	}
}

func TestServiceCreatePricesAQuote(t *testing.T) {
	tests := []struct {
		name      string
		created   *quote.GetQuoteResponse
		createErr error
		want      error
	}{
		{name: "invalid quote request", createErr: quote.ErrInvalidQuote, want: ErrInvalidTransfer},
		{name: "empty priced quote", want: ErrQuoteNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(storeStub)
			svc := newServiceUnderTest(store, &quoteSourceStub{
				created:   tt.created,
				createErr: tt.createErr,
			})

			_, err := svc.Create(context.Background(), validTransferRequest())
			if !errors.Is(err, tt.want) {
				t.Fatalf("Create() error = %v, want %v", err, tt.want)
			}
			if store.created != nil {
				t.Error("transfer was persisted without a usable quote")
			}
		})
	}
}

func TestServiceCreatePropagatesQuoteErrors(t *testing.T) {
	store := new(storeStub)
	svc := newServiceUnderTest(store, &quoteSourceStub{createErr: errors.New("rate provider unavailable")})

	_, err := svc.Create(context.Background(), validTransferRequest())
	if err == nil {
		t.Fatal("Create() error = nil, want the quote error")
	}
	if errors.Is(err, ErrInvalidTransfer) || errors.Is(err, ErrQuoteNotFound) || errors.Is(err, ErrQuoteExpired) {
		t.Fatalf("Create() error = %v, want it wrapped as an internal failure", err)
	}
	if store.created != nil {
		t.Error("transfer was persisted after a quote failure")
	}
}

func TestServiceCreatePropagatesStoreErrors(t *testing.T) {
	store := new(storeStub)
	store.createErr = ErrConflict
	svc := newServiceUnderTest(store, &quoteSourceStub{created: pricedQuote()})

	_, err := svc.Create(context.Background(), validTransferRequest())
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Create() error = %v, want %v", err, ErrConflict)
	}
}

func TestServiceUpdateKeepsExistingStatus(t *testing.T) {
	id := uuid.New()
	store := new(storeStub)
	store.existing = &TransferResponse{ID: id, Status: StatusAwaitingPayment}
	pricing := pricedQuote()
	svc := newServiceUnderTest(store, &quoteSourceStub{created: pricing})

	got, err := svc.Update(context.Background(), id, validTransferRequest())
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if store.updated == nil {
		t.Fatal("Update() did not persist a transfer")
	}
	if store.updated.Status != StatusAwaitingPayment {
		t.Errorf("status = %q, want the existing %q", store.updated.Status, StatusAwaitingPayment)
	}
	if store.updated.QuoteID != pricing.ID {
		t.Errorf("quote ID = %s, want %s", store.updated.QuoteID, pricing.ID)
	}
	if !store.updated.UpdatedAt.Equal(testNow) {
		t.Errorf("updatedAt = %s, want %s", store.updated.UpdatedAt, testNow)
	}
	if got.Quote != pricing {
		t.Errorf("response quote = %+v, want the resolved quote", got.Quote)
	}
}

func TestServiceUpdateAppliesRequestedStatus(t *testing.T) {
	id := uuid.New()
	store := new(storeStub)
	store.existing = &TransferResponse{ID: id, Status: StatusDraft}
	svc := newServiceUnderTest(store, &quoteSourceStub{created: pricedQuote()})

	request := validTransferRequest()
	request.Status = "paid"

	if _, err := svc.Update(context.Background(), id, request); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if store.updated.Status != StatusPaid {
		t.Errorf("status = %q, want %q", store.updated.Status, StatusPaid)
	}
}

func TestServiceUpdateReturnsStoreLookupError(t *testing.T) {
	store := new(storeStub)
	store.getErr = ErrNotFound
	quotes := &quoteSourceStub{created: pricedQuote()}

	_, err := newServiceUnderTest(store, quotes).Update(context.Background(), uuid.New(), validTransferRequest())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update() error = %v, want %v", err, ErrNotFound)
	}
	if len(quotes.createReqs) != 0 {
		t.Errorf("quote create called %d times for a missing transfer", len(quotes.createReqs))
	}
}

func TestServiceReadAndDeleteDelegateToStore(t *testing.T) {
	id := uuid.New()
	store := new(storeStub)
	store.existing = &TransferResponse{ID: id, Status: StatusDraft}
	store.list = []TransferResponse{{ID: id}}
	svc := newServiceUnderTest(store, &quoteSourceStub{})

	got, err := svc.GetByID(context.Background(), id)
	if err != nil || got.ID != id {
		t.Fatalf("GetByID() = %+v, %v", got, err)
	}

	transfers, err := svc.List(context.Background())
	if err != nil || len(transfers) != 1 {
		t.Fatalf("List() = %+v, %v", transfers, err)
	}

	if err := svc.Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if store.deleted != id {
		t.Errorf("deleted ID = %s, want %s", store.deleted, id)
	}
}
