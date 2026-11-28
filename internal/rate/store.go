package rate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
)

var (
	ErrConflict = errors.New("rate already exists")
)

type Store struct {
	db *bun.DB
}

// NewStore creates a new API-key store.
func NewStore(db *database.PostgresSQL) (*Store, error) {
	if db == nil || db.DB == nil {
		return nil, errors.New("database is required")
	}

	store := &Store{db: db.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := store.db.NewCreateTable().
		Model((*RateModel)(nil)).
		IfNotExists().
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("create rates table: %w", err)
	}

	return store, nil
}

func (s *Store) BeginTx(ctx context.Context, fn func(ctx context.Context, tx bun.Tx) error) error {
	if s == nil || s.db == nil {
		return errors.New("database is required")
	}
	return s.db.RunInTx(ctx, nil, fn)
}

func (s Store) SaveRate(ctx context.Context, rateModel *RateModel) error {
	_, err := s.db.NewInsert().Model(rateModel).Exec(ctx)
	if err != nil {
		var postgresErr pgdriver.Error
		if errors.As(err, &postgresErr) && postgresErr.Field('C') == "23505" {
			return ErrConflict
		}
		return fmt.Errorf("insert rate: %w", err)
	}
	return nil
}

func (s *Store) UpdateRate(ctx context.Context, rateModel *RateModel) error {

	err := s.BeginTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewUpdate().
			Model(rateModel).
			OmitZero().
			Where("id = ? AND direction = ?", rateModel.ID, rateModel.Direction).
			WherePK().
			Exec(ctx)
		return err
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return err
	}

	return nil
}

func (s Store) GetRateByDirection(ctx context.Context, direction string) (*Rate, error) {
	var model RateModel
	err := s.db.NewSelect().
		Model(&model).
		//Column("id", "username", "api_key_hash", "password_hash", "roles").
		Where("direction = ?", direction).
		Scan(ctx)
	return model.toRate(), err
}
