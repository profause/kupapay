package fees

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/database"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
)

var ErrNotFound = errors.New("fee not found")

type Store struct {
	db *bun.DB
}

func NewStore(db *database.PostgresSQL) (*Store, error) {
	if db == nil || db.DB == nil {
		return nil, errors.New("fee database is required")
	}

	store := &Store{db: db.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*FeeModel)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create fees table: %w", err)
	}
	if _, err := store.db.NewCreateTable().
		Model((*FeeRangeModel)(nil)).
		IfNotExists().
		WithForeignKeys().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create fee ranges table: %w", err)
	}
	return store, nil
}

func (s *Store) Create(ctx context.Context, fee *Fee) (*Fee, error) {
	model := feeToModel(fee)
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(model).Exec(ctx); err != nil {
			return fmt.Errorf("insert fee: %w", err)
		}
		if len(model.Ranges) > 0 {
			if _, err := tx.NewInsert().Model(&model.Ranges).Exec(ctx); err != nil {
				return fmt.Errorf("insert fee ranges: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return model.toFee(), nil
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (*Fee, error) {
	model := new(FeeModel)
	err := s.db.NewSelect().
		Model(model).
		Relation("Ranges").
		Where("fee.id = ?", id).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select fee: %w", err)
	}
	return model.toFee(), nil
}

func (s *Store) List(ctx context.Context) ([]Fee, error) {
	models := make([]FeeModel, 0)
	if err := s.db.NewSelect().
		Model(&models).
		Relation("Ranges").
		Order("fee.created_at DESC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select fees: %w", err)
	}

	fees := make([]Fee, 0, len(models))
	for i := range models {
		fees = append(fees, *models[i].toFee())
	}
	return fees, nil
}

func (s *Store) Update(ctx context.Context, fee *Fee) (*Fee, error) {
	model := feeToModel(fee)
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		result, err := tx.NewUpdate().
			Model(model).
			Column("direction", "type", "payment_method", "value", "updated_at").
			Where("id = ?", model.ID).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update fee: %w", err)
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("get updated fee rows affected: %w", err)
		}
		if rows == 0 {
			return ErrNotFound
		}

		if _, err := tx.NewDelete().
			Model((*FeeRangeModel)(nil)).
			Where("fee_id = ?", model.ID).
			Exec(ctx); err != nil {
			return fmt.Errorf("delete fee ranges: %w", err)
		}
		if len(model.Ranges) > 0 {
			if _, err := tx.NewInsert().Model(&model.Ranges).Exec(ctx); err != nil {
				return fmt.Errorf("insert fee ranges: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return model.toFee(), nil
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().
			Model((*FeeRangeModel)(nil)).
			Where("fee_id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("delete fee ranges: %w", err)
		}

		result, err := tx.NewDelete().
			Model((*FeeModel)(nil)).
			Where("id = ?", id).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("delete fee: %w", err)
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("get deleted fee rows affected: %w", err)
		}
		if rows == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func feeToModel(fee *Fee) *FeeModel {
	now := time.Now().UTC()
	model := &FeeModel{
		ID:            fee.ID,
		Direction:     fee.Direction,
		Type:          fee.Type,
		PaymentMethod: fee.PaymentMethod,
		Value:         fee.Value,
		Ranges:        make([]FeeRangeModel, 0, len(fee.Ranges)),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if model.ID == uuid.Nil {
		model.ID = uuid.New()
	}
	for _, feeRange := range fee.Ranges {
		rangeModel := FeeRangeModel{
			ID:            feeRange.ID,
			FeeID:         model.ID,
			Type:          feeRange.Type,
			MinimumAmount: feeRange.MinimumAmount,
			MaximumAmount: feeRange.MaximumAmount,
			Value:         feeRange.Value,
		}
		if rangeModel.ID == uuid.Nil {
			rangeModel.ID = uuid.New()
		}
		model.Ranges = append(model.Ranges, rangeModel)
	}
	return model
}

func (s *Store) GetByDirection(ctx context.Context, amount decimal.Decimal, direction string) (*Fee, error) {
	model := new(FeeModel)
	err := s.db.NewSelect().
		Model(model).
		Where("fee.direction = ?", strings.ToUpper(strings.TrimSpace(direction))).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select fee by direction: %w", err)
	}
	if !strings.EqualFold(model.Type, FeeTypeRange) {
		return model.toFee(), nil
	}

	ranges := make([]FeeRangeModel, 0)
	if err := s.db.NewSelect().
		Model(&ranges).
		Where("fee_range.fee_id = ?", model.ID).
		Where("fee_range.minimum_amount <= ?", amount).
		Where("fee_range.maximum_amount >= ?", amount).
		Order("fee_range.minimum_amount ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select fee ranges: %w", err)
	}
	model.Ranges = ranges
	return model.toFee(), nil
}
