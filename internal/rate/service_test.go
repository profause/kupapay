package rate

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/cache"
	"github.com/profause/kupapay/pkg/providers/frankfurter"
	"github.com/shopspring/decimal"
)

type rateClientStub struct {
	rates *[]frankfurter.RateObject
	base  string
	quote string
	err   error
	calls int
}

type rateRepositoryStub struct {
	rate       *Rate
	getErr     error
	getCalls   int
	getResults []rateLookupResult
	savedRates []*RateModel
	updated    []*RateModel
	saveErr    error
}

type rateLookupResult struct {
	rate *Rate
	err  error
}

func (c *rateClientStub) Rates(_ context.Context, base, quote string) (*[]frankfurter.RateObject, error) {
	c.base, c.quote = base, quote
	c.calls++
	return c.rates, c.err
}

func (r *rateRepositoryStub) SaveRate(_ context.Context, model *RateModel) error {
	r.savedRates = append(r.savedRates, model)
	return r.saveErr
}

func (r *rateRepositoryStub) UpdateRate(_ context.Context, model *RateModel) error {
	r.updated = append(r.updated, model)
	return nil
}

func (r *rateRepositoryStub) GetRateByDirection(context.Context, string) (*Rate, error) {
	r.getCalls++
	if r.getCalls <= len(r.getResults) {
		result := r.getResults[r.getCalls-1]
		return result.rate, result.err
	}
	return r.rate, r.getErr
}

func newTestService(t *testing.T, store *rateRepositoryStub, client *rateClientStub) (*service, *cache.MemoryCache) {
	t.Helper()
	mc, err := cache.NewMemoryCache(cache.MemoryCacheConfig{})
	if err != nil {
		t.Fatalf("new memory cache: %v", err)
	}
	t.Cleanup(func() { _ = mc.Close() })
	return &service{store: store, rateSvr: client, cache: mc}, mc
}

func TestExchangeFindsBothQuotesAndCalculatesCrossRate(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Date: "2026-11-27", Base: "USD", Quote: "GHS", Rate: 11.8117},
		{Date: "2026-11-27", Base: "USD", Quote: "XOF", Rate: 598.02},
	}
	client := &rateClientStub{rates: &rates}
	store := &rateRepositoryStub{getErr: sql.ErrNoRows}
	svc, _ := newTestService(t, store, client)

	got, err := svc.Exchange(context.Background(), "ghs", "XOF")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	baseRate := decimal.NewFromFloat(598.02).Div(decimal.NewFromFloat(11.8117)).Round(2)
	margin := decimal.NewFromFloat(RATE_MARGIN)
	wantBuy := baseRate.Mul(decimal.NewFromFloat(0.995)).Round(2)
	wantSell := baseRate.Mul(decimal.NewFromFloat(1.005)).Round(2)
	if !got.CrossRate.Equal(baseRate) || !got.MidRate.Equal(baseRate) {
		t.Fatalf("Exchange() base/mid rates = %s/%s; want %s/%s", got.CrossRate, got.MidRate, baseRate, baseRate)
	}
	if !got.BuyRate.Equal(wantBuy) || !got.SellRate.Equal(wantSell) || !got.Margin.Equal(margin) {
		t.Fatalf("Exchange() buy/sell/margin = %s/%s/%s; want %s/%s/%s",
			got.BuyRate, got.SellRate, got.Margin, wantBuy, wantSell, margin)
	}
	if client.base != BASE_CCY || client.quote != "GHS,XOF" {
		t.Fatalf("provider request = base %q, quotes %q; want %q, %q", client.base, client.quote, BASE_CCY, "GHS,XOF")
	}
}

func TestExchangeUsesBaseCurrencyRateOfOne(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Base: "USD", Quote: "GHS", Rate: 11.8117},
	}
	client := &rateClientStub{rates: &rates}
	store := &rateRepositoryStub{getErr: sql.ErrNoRows}
	svc, _ := newTestService(t, store, client)
	got, err := svc.Exchange(context.Background(), "USD", "GHS")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	baseRate := decimal.NewFromFloat(11.8117).Round(2)
	wantMid := baseRate
	if !got.MidRate.Equal(wantMid) {
		t.Fatalf("Exchange() mid = %s, want %s", got.MidRate, wantMid)
	}
	if client.quote != "GHS" {
		t.Fatalf("provider quotes = %q, want GHS", client.quote)
	}
}

func TestExchangePersistsIdentityRateWithID(t *testing.T) {
	store := &rateRepositoryStub{getErr: sql.ErrNoRows}
	svc := &service{store: store}

	got, err := svc.Exchange(context.Background(), "USD", "USD")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	if got.ID == uuid.Nil {
		t.Fatal("Exchange() returned identity rate without ID")
	}
	if len(store.savedRates) != 1 || store.savedRates[0].ID != got.ID {
		t.Fatalf("saved rates = %+v, returned ID = %s", store.savedRates, got.ID)
	}
}

func TestExchangeReturnsErrorWhenQuoteIsMissing(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Base: "USD", Quote: "GHS", Rate: 11.8117},
	}
	store := &rateRepositoryStub{getErr: sql.ErrNoRows}
	svc, _ := newTestService(t, store, &rateClientStub{rates: &rates})
	_, err := svc.Exchange(context.Background(), "GHS", "XOF")
	if !errors.Is(err, ErrExchangeRateFailed) {
		t.Fatalf("Exchange() error = %v, want ErrExchangeRateFailed", err)
	}
}

func TestExchangeReturnsCachedRateBeforeStoreAndProvider(t *testing.T) {
	ctx := context.Background()
	store := &rateRepositoryStub{getErr: errors.New("store should not be called")}
	client := &rateClientStub{err: errors.New("provider should not be called")}
	svc, mc := newTestService(t, store, client)
	want := &RateModel{
		ID:        uuid.New(),
		Direction: "GHS_XOF",
		CrossRate: decimal.NewFromInt(50),
	}
	if err := mc.SetJSON(ctx, exchangeRateCacheKey(want.Direction), want, exchangeRateCacheTTL); err != nil {
		t.Fatalf("seed cache: %v", err)
	}

	got, err := svc.Exchange(ctx, "ghs", "xof")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	if !got.CrossRate.Equal(want.CrossRate) || store.getCalls != 0 || client.calls != 0 {
		t.Fatalf("Exchange() = %+v, store calls = %d, provider calls = %d", got, store.getCalls, client.calls)
	}
}

func TestExchangeReadsStoreAndCachesRate(t *testing.T) {
	store := &rateRepositoryStub{
		rate: &Rate{
			ID:        uuid.New(),
			Direction: "GHS_XOF",
			CrossRate: decimal.NewFromInt(50),
		},
	}
	client := &rateClientStub{err: errors.New("provider should not be called")}
	svc, _ := newTestService(t, store, client)

	for i := 0; i < 2; i++ {
		if _, err := svc.Exchange(context.Background(), "GHS", "XOF"); err != nil {
			t.Fatalf("Exchange() call %d error = %v", i+1, err)
		}
	}
	if store.getCalls != 1 || client.calls != 0 {
		t.Fatalf("store calls = %d, provider calls = %d; want 1 and 0", store.getCalls, client.calls)
	}
}

func TestExchangeFetchesAndCachesRateWhenStoreMisses(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Base: "USD", Quote: "GHS", Rate: 10},
		{Base: "USD", Quote: "XOF", Rate: 500},
	}
	store := &rateRepositoryStub{getErr: sql.ErrNoRows}
	client := &rateClientStub{rates: &rates}
	svc, _ := newTestService(t, store, client)

	for i := 0; i < 2; i++ {
		if _, err := svc.Exchange(context.Background(), "GHS", "XOF"); err != nil {
			t.Fatalf("Exchange() call %d error = %v", i+1, err)
		}
	}
	if store.getCalls != 2 || client.calls != 1 || len(store.savedRates) != 1 || len(store.updated) != 0 {
		t.Fatalf("store reads = %d, provider calls = %d, inserts = %d, updates = %d; want 2, 1, 1, 0",
			store.getCalls, client.calls, len(store.savedRates), len(store.updated))
	}
}

func TestExchangeUpdatesRateIfItAppearsBeforePersistence(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Base: "USD", Quote: "GHS", Rate: 10},
		{Base: "USD", Quote: "XOF", Rate: 500},
	}
	existingID := uuid.New()
	store := &rateRepositoryStub{
		getErr: sql.ErrNoRows,
		getResults: []rateLookupResult{
			{err: sql.ErrNoRows},
			{rate: &Rate{ID: existingID, Direction: "GHS_XOF"}},
		},
	}
	client := &rateClientStub{rates: &rates}
	svc, _ := newTestService(t, store, client)

	if _, err := svc.Exchange(context.Background(), "GHS", "XOF"); err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	if len(store.savedRates) != 0 || len(store.updated) != 1 {
		t.Fatalf("inserts = %d, updates = %d; want 0 inserts and 1 update", len(store.savedRates), len(store.updated))
	}
	if store.updated[0].ID != existingID {
		t.Fatalf("updated rate ID = %s, want %s", store.updated[0].ID, existingID)
	}
}

func TestRateFromDecimalRoundsMidRateToTwoPlaces(t *testing.T) {
	got := rateFromDecimal(decimal.RequireFromString("10.12345"), "GHS_XOF")
	want := decimal.RequireFromString("10.12")
	if !got.MidRate.Equal(want) {
		t.Fatalf("MidRate = %s, want %s", got.MidRate, want)
	}
	if got.MidRate.Exponent() != -2 {
		t.Fatalf("MidRate exponent = %d, want -2", got.MidRate.Exponent())
	}
}
