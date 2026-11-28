package rate

import "context"

type repository interface {
	SaveRate(ctx context.Context, rateMode *RateModel) error
	UpdateRate(ctx context.Context, rateMode *RateModel) error
	GetRateByDirection(ctx context.Context, direction string) (*Rate, error)
}
