package transfer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/quote"
	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
	"go.uber.org/fx"
)

var (
	ErrNotFound = errors.New("transfer not found")
	ErrConflict = errors.New("transfer reference already exists")
)

type Store struct {
	db *bun.DB
}

type StoreParams struct {
	fx.In

	DB *database.PostgresSQL
	// Quotes ensures the quotes table exists before transfers is created with
	// its quote_id foreign key.
	Quotes *quote.Store
}

func NewStore(p StoreParams) (*Store, error) {
	if p.DB == nil || p.DB.DB == nil {
		return nil, errors.New("transfer database is required")
	}
	if p.Quotes == nil {
		return nil, errors.New("quote store is required")
	}

	store := &Store{db: p.DB.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*TransferModel)(nil)).
		IfNotExists().
		WithForeignKeys().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create transfers table: %w", err)
	}
	return store, nil
}

func (s *Store) Create(ctx context.Context, transfer *TransferModel) (*TransferResponse, error) {
	if _, err := s.db.NewInsert().Model(transfer).Exec(ctx); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("insert transfer: %w", err)
	}
	return transfer.ToResponse()
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (*TransferResponse, error) {
	model := new(TransferModel)
	err := s.db.NewSelect().
		Model(model).
		Relation("Quote").
		Relation("Quote.Rate").
		Where("transfers.id = ?", id).
		Where("transfers.deleted_at IS NULL").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select transfer: %w", err)
	}
	return model.ToResponse()
}

func (s *Store) List(ctx context.Context) ([]TransferResponse, error) {
	models := make([]TransferModel, 0)
	if err := s.db.NewSelect().
		Model(&models).
		Relation("Quote").
		Relation("Quote.Rate").
		Where("transfers.deleted_at IS NULL").
		Order("transfers.created_at DESC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select transfers: %w", err)
	}

	transfers := make([]TransferResponse, 0, len(models))
	for i := range models {
		response, err := models[i].ToResponse()
		if err != nil {
			return nil, err
		}
		transfers = append(transfers, *response)
	}
	return transfers, nil
}

func (s *Store) Update(ctx context.Context, transfer *TransferModel) (*TransferResponse, error) {
	result, err := s.db.NewUpdate().
		Model(transfer).
		Column("amount", "direction", "reference", "identifier", "beneficiary", "sender", "quote_id", "status", "updated_at").
		Where("id = ?", transfer.ID).
		Where("deleted_at IS NULL").
		Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("update transfer: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("get updated transfer rows affected: %w", err)
	}
	if rows == 0 {
		return nil, ErrNotFound
	}
	return s.GetByID(ctx, transfer.ID)
}

// Delete soft-deletes the transfer so its reference and history stay auditable.
func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result, err := s.db.NewUpdate().
		Model((*TransferModel)(nil)).
		Set("deleted_at = ?", now).
		Set("updated_at = ?", now).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete transfer: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted transfer rows affected: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var postgresErr pgdriver.Error
	return errors.As(err, &postgresErr) && postgresErr.Field('C') == "23505"
}
