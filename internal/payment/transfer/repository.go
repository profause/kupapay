package transfer

import (
	"context"

	"github.com/google/uuid"
)

type repository interface {
	Create(ctx context.Context, transfer *TransferModel) (*TransferResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*TransferResponse, error)
	List(ctx context.Context) ([]TransferResponse, error)
	Update(ctx context.Context, transfer *TransferModel) (*TransferResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
