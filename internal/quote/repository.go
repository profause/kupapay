package quote

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type repository interface {
	Create(ctx context.Context, quote *Quote) (*QuoteModel, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Quote, error)
	ListActive(ctx context.Context, now time.Time) ([]Quote, error)
	Update(ctx context.Context, quote *Quote) (*Quote, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByIdentifier(ctx context.Context, identifier string) (*Quote, error)
}
