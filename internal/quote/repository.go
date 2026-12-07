package quote

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type repository interface {
	Create(ctx context.Context, quote *Quote) (*QuoteModel, error)
	GetByID(ctx context.Context, id uuid.UUID) (*QuoteModel, error)
	ListActive(ctx context.Context, now time.Time) ([]*QuoteModel, error)
	Update(ctx context.Context, quote *Quote) (*QuoteModel, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByIdentifier(ctx context.Context, identifier string, amount decimal.Decimal, direction string) (*QuoteModel, error)
}
