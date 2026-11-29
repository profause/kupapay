package rate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/cache"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/providers/frankfurter"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

var BASE_CCY = "USD"
var RATE_MARGIN = 0.5
var ErrExchangeRateFailed = errors.New("Unable to fetch exchange rate.")

const exchangeRateCacheTTL = 24 * time.Hour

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
	if s == nil {
		return nil, fmt.Errorf("%w: rate service is not configured", ErrExchangeRateFailed)
	}

	sourceCcy = strings.ToUpper(strings.TrimSpace(sourceCcy))
	destinationCcy = strings.ToUpper(strings.TrimSpace(destinationCcy))
	if sourceCcy == "" || destinationCcy == "" {
		return nil, fmt.Errorf("%w: source and destination currencies are required", ErrExchangeRateFailed)
	}
	direction := fmt.Sprintf("%s_%s", sourceCcy, destinationCcy)
	cacheKey := exchangeRateCacheKey(direction)

	if s.cache != nil {
		var cached RateModel
		err := s.cache.GetJSON(ctx, cacheKey, &cached)
		switch {
		case err == nil && cached.ID != uuid.Nil:
			return cached.toRate(), nil
		case err != nil && !errors.Is(err, cache.ErrKeyNotFound):
			s.logCacheError("read", cacheKey, err)
		}
	}

	if s.store == nil {
		return nil, fmt.Errorf("%w: rate store is not configured", ErrExchangeRateFailed)
	}
	storedRate, err := s.store.GetRateByDirection(ctx, direction)
	switch {
	case err == nil:
		if storedRate == nil {
			return nil, fmt.Errorf("%w: rate store returned no rate for %s", ErrExchangeRateFailed, direction)
		}
		s.cacheRate(ctx, cacheKey, storedRate)
		return storedRate, nil
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("read rate from store: %w", err)
	}

	if sourceCcy == destinationCcy {
		rateModel := rateFromDecimal(decimal.NewFromInt(1), direction)
		if err := s.persistRate(ctx, rateModel); err != nil {
			return nil, fmt.Errorf("persist identity exchange rate: %w", err)
		}
		rate := rateModel.toRate()
		s.cacheRate(ctx, cacheKey, rate)
		return rate, nil
	}

	quotes := make([]string, 0, 2)
	if sourceCcy != BASE_CCY {
		quotes = append(quotes, sourceCcy)
	}
	if destinationCcy != BASE_CCY {
		quotes = append(quotes, destinationCcy)
	}
	quoteCcy := strings.Join(quotes, ",")
	if s.rateSvr == nil {
		return nil, fmt.Errorf("%w: rate provider is not configured", ErrExchangeRateFailed)
	}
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
	if err := s.persistRate(ctx, rateToSave); err != nil {
		if s.logger != nil {
			s.logger.Errorf("persist exchange rate: %v", err)
		}
	}
	result := rateToSave.toRate()
	s.cacheRate(ctx, cacheKey, result)
	return result, nil
}

func (s *service) persistRate(ctx context.Context, rate *RateModel) error {
	existing, err := s.store.GetRateByDirection(ctx, rate.Direction)
	switch {
	case err == nil:
		if existing == nil {
			return fmt.Errorf("rate store returned no rate for %s", rate.Direction)
		}
		rate.ID = existing.ID
		return s.store.UpdateRate(ctx, rate)
	case !errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("check existing exchange rate: %w", err)
	}

	if err := s.store.SaveRate(ctx, rate); !errors.Is(err, ErrConflict) {
		return err
	}

	existing, err = s.store.GetRateByDirection(ctx, rate.Direction)
	if err != nil {
		return fmt.Errorf("read conflicting exchange rate: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("rate store returned no rate for %s after insert conflict", rate.Direction)
	}
	rate.ID = existing.ID
	return s.store.UpdateRate(ctx, rate)
}

func (s *service) cacheRate(ctx context.Context, key string, rate *Rate) {
	if s.cache == nil {
		return
	}
	entry := &RateModel{
		ID:        rate.ID,
		CrossRate: rate.CrossRate,
		BuyRate:   rate.BuyRate,
		MidRate:   rate.MidRate,
		SellRate:  rate.SellRate,
		Margin:    rate.Margin,
		Direction: rate.Direction,
		CreatedAt: rate.CreatedAt,
		UpdatedAt: rate.UpdatedAt,
	}
	if err := s.cache.SetJSON(ctx, key, entry, exchangeRateCacheTTL); err != nil {
		s.logCacheError("write", key, err)
	}
}

func exchangeRateCacheKey(direction string) string {
	return "exchange-rate:" + direction
}

func (s *service) logCacheError(operation, key string, err error) {
	if s.logger != nil {
		s.logger.Warnw("exchange rate cache operation failed", "operation", operation, "key", key, "error", err)
	}
}

func validRate(rate float64) bool {
	return rate > 0 && !math.IsNaN(rate) && !math.IsInf(rate, 0)
}

func rateFromDecimal(crossRate decimal.Decimal, direction string) *RateModel {
	margin := decimal.NewFromFloat(RATE_MARGIN)

	marginPercentage := margin.Div(decimal.NewFromInt(100))

	midRate := crossRate.Round(2)

	buyRate := midRate.Mul(
		decimal.NewFromInt(1).Sub(marginPercentage),
	).Round(2)

	sellRate := midRate.Mul(
		decimal.NewFromInt(1).Add(marginPercentage),
	).Round(2)

	return &RateModel{
		ID:        uuid.New(),
		CrossRate: crossRate,
		BuyRate:   buyRate,
		MidRate:   midRate,
		SellRate:  sellRate,
		Margin:    margin,
		Direction: direction,
	}
}
