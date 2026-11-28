package rate

import (
	"context"
	"errors"
	"testing"

	"github.com/profause/kupapay/pkg/providers/frankfurter"
	"github.com/shopspring/decimal"
)

type rateClientStub struct {
	rates *[]frankfurter.RateObject
	base  string
	quote string
	err   error
}

func (c *rateClientStub) Rates(_ context.Context, base, quote string) (*[]frankfurter.RateObject, error) {
	c.base, c.quote = base, quote
	return c.rates, c.err
}

func TestExchangeFindsBothQuotesAndCalculatesCrossRate(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Date: "2026-11-27", Base: "USD", Quote: "GHS", Rate: 11.8117},
		{Date: "2026-11-27", Base: "USD", Quote: "XOF", Rate: 598.02},
	}
	client := &rateClientStub{rates: &rates}
	svc := &service{rateSvr: client}

	got, err := svc.Exchange(context.Background(), "ghs", "XOF")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	baseRate := decimal.NewFromFloat(598.02).Div(decimal.NewFromFloat(11.8117))
	margin := decimal.NewFromFloat(RATE_MARGIN)
	wantMid := baseRate.Add(baseRate.Mul(margin).Div(decimal.NewFromInt(100)))
	if !got.BaseRate.Equal(baseRate) || !got.MidRate.Equal(wantMid) {
		t.Fatalf("Exchange() base/mid rates = %s/%s; want %s/%s", got.BaseRate, got.MidRate, baseRate, wantMid)
	}
	if !got.BuyRate.Equal(baseRate) || !got.SellRate.Equal(baseRate) || !got.Margin.Equal(margin) {
		t.Fatalf("Exchange() buy/sell/margin = %s/%s/%s; want %s/%s/%s",
			got.BuyRate, got.SellRate, got.Margin, baseRate, baseRate, margin)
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
	got, err := (&service{rateSvr: client}).Exchange(context.Background(), "USD", "GHS")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	baseRate := decimal.NewFromFloat(11.8117)
	wantMid := baseRate.Add(baseRate.Mul(decimal.NewFromFloat(RATE_MARGIN)).Div(decimal.NewFromInt(100)))
	if !got.MidRate.Equal(wantMid) {
		t.Fatalf("Exchange() mid = %s, want %s", got.MidRate, wantMid)
	}
	if client.quote != "GHS" {
		t.Fatalf("provider quotes = %q, want GHS", client.quote)
	}
}

func TestExchangeReturnsErrorWhenQuoteIsMissing(t *testing.T) {
	rates := []frankfurter.RateObject{
		{Base: "USD", Quote: "GHS", Rate: 11.8117},
	}
	_, err := (&service{rateSvr: &rateClientStub{rates: &rates}}).
		Exchange(context.Background(), "GHS", "XOF")
	if !errors.Is(err, ErrExchangeRateFailed) {
		t.Fatalf("Exchange() error = %v, want ErrExchangeRateFailed", err)
	}
}

func TestRateFromDecimalRoundsMidRateToTwoPlaces(t *testing.T) {
	got := rateFromDecimal(decimal.RequireFromString("10.12345"), "GHS_XOF")
	want := decimal.RequireFromString("10.17")
	if !got.MidRate.Equal(want) {
		t.Fatalf("MidRate = %s, want %s", got.MidRate, want)
	}
	if got.MidRate.Exponent() != -2 {
		t.Fatalf("MidRate exponent = %d, want -2", got.MidRate.Exponent())
	}
}
