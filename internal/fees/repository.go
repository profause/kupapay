package fees

import (
	"context"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type repository interface {
	Create(ctx context.Context, fee *Fee) (*Fee, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Fee, error)
	List(ctx context.Context) ([]Fee, error)
	Update(ctx context.Context, fee *Fee) (*Fee, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByDirection(ctx context.Context, amount decimal.Decimal, direction string) (*Fee, error)
}
