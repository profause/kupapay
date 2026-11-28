package rate

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/profause/kupapay/pkg/cache"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/providers/frankfurter"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

var BASE_CCY = "USD"
var RATE_MARGIN = 0.5
var ErrExchangeRateFailed = errors.New("Unable to fetch exchange rate.")

type Service interface {
	FetchRates(ctx context.Context, quoteCcy string) (*[]frankfurter.RateObject, error)
	Exchange(ctx context.Context, sourceCcy, destinationCcy string) (*Rate, error)
}

var _ Service = (*service)(nil)

type service struct {
	store   repository
	logger  *logger.Logger
	rateSvr frankfurter.Client
	cache   cache.Cache
}

type ServiceParams struct {
	fx.In
	Store      *Store
	Logger     *logger.Logger
	RateClient frankfurter.Client
	Cache      cache.Cache
}

func NewService(p ServiceParams) (Service, error) {

	if p.Store == nil {
		return nil, errors.New("rate store is required")
	}
	if p.RateClient == nil {
		return nil, errors.New("frankfurter rate client is required")
	}

	return &service{
		store:   p.Store,
		cache:   p.Cache,
		logger:  p.Logger,
		rateSvr: p.RateClient,
	}, nil
}

func (s *service) FetchRates(ctx context.Context, quoteCcy string) (*[]frankfurter.RateObject, error) {
	if s == nil || s.rateSvr == nil {
		return nil, fmt.Errorf("%w: rate provider is not configured", ErrExchangeRateFailed)
	}
	return s.rateSvr.Rates(ctx, BASE_CCY, quoteCcy)
}

func (s *service) Exchange(ctx context.Context, sourceCcy, destinationCcy string) (*Rate, error) {
	if s == nil || s.rateSvr == nil {
		return nil, fmt.Errorf("%w: rate provider is not configured", ErrExchangeRateFailed)
	}

	sourceCcy = strings.ToUpper(strings.TrimSpace(sourceCcy))
	destinationCcy = strings.ToUpper(strings.TrimSpace(destinationCcy))
	if sourceCcy == "" || destinationCcy == "" {
		return nil, fmt.Errorf("%w: source and destination currencies are required", ErrExchangeRateFailed)
	}
	direction := fmt.Sprintf("%s_%s", sourceCcy, destinationCcy)
	if sourceCcy == destinationCcy {
		return rateFromDecimal(decimal.NewFromInt(1), direction).toRate(), nil
	}

	quotes := make([]string, 0, 2)
	if sourceCcy != BASE_CCY {
		quotes = append(quotes, sourceCcy)
	}
	if destinationCcy != BASE_CCY {
		quotes = append(quotes, destinationCcy)
	}
	quoteCcy := strings.Join(quotes, ",")
	rates, err := s.rateSvr.Rates(ctx, BASE_CCY, quoteCcy)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExchangeRateFailed, err)
	}
	if rates == nil {
		return nil, fmt.Errorf("%w: provider returned no rates", ErrExchangeRateFailed)
	}

	sourceRate, sourceFound := 1.0, sourceCcy == BASE_CCY
	destinationRate, destinationFound := 1.0, destinationCcy == BASE_CCY
	for _, rate := range *rates {
		switch strings.ToUpper(strings.TrimSpace(rate.Quote)) {
		case sourceCcy:
			sourceRate, sourceFound = rate.Rate, true
		case destinationCcy:
			destinationRate, destinationFound = rate.Rate, true
		}
	}

	if !sourceFound {
		return nil, fmt.Errorf("%w: quote for %s was not returned", ErrExchangeRateFailed, sourceCcy)
	}
	if !destinationFound {
		return nil, fmt.Errorf("%w: quote for %s was not returned", ErrExchangeRateFailed, destinationCcy)
	}
	if !validRate(sourceRate) || !validRate(destinationRate) {
		return nil, fmt.Errorf("%w: provider returned an invalid rate", ErrExchangeRateFailed)
	}

	crossRate := decimal.NewFromFloat(destinationRate).Div(decimal.NewFromFloat(sourceRate)).Round(2)
	rateToSave := rateFromDecimal(crossRate, direction)
	err = s.store.SaveRate(ctx, rateToSave)
	if err != nil {
		s.logger.Errorf(err.Error())
	}
	return rateToSave.toRate(), nil
}

func validRate(rate float64) bool {
	return rate > 0 && !math.IsNaN(rate) && !math.IsInf(rate, 0)
}

func rateFromDecimal(baseRate decimal.Decimal, direction string) *RateModel {
	margin := decimal.NewFromFloat(RATE_MARGIN)

	marginPercentage := margin.Div(decimal.NewFromInt(100))

	midRate := baseRate

	buyRate := midRate.Mul(
		decimal.NewFromInt(1).Sub(marginPercentage),
	).Round(2)

	sellRate := midRate.Mul(
		decimal.NewFromInt(1).Add(marginPercentage),
	).Round(2)

	return &RateModel{
		BaseRate:  baseRate,
		BuyRate:   buyRate,
		MidRate:   midRate,
		SellRate:  sellRate,
		Margin:    margin,
		Direction: direction,
	}
}
