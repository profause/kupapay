package quote

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/rate"
	"github.com/profause/kupapay/pkg/database"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
	"go.uber.org/fx"
)

var ErrNotFound = errors.New("quote not found")

type Store struct {
	db *bun.DB
}

type StoreParams struct {
	fx.In

	DB        *database.PostgresSQL
	RateStore *rate.Store
}

func NewStore(p StoreParams) (*Store, error) {
	if p.DB == nil || p.DB.DB == nil {
		return nil, errors.New("quote database is required")
	}

	store := &Store{db: p.DB.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*QuoteModel)(nil)).
		IfNotExists().
		WithForeignKeys().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create quotes table: %w", err)
	}
	return store, nil
}

func (s *Store) Create(ctx context.Context, quote *Quote) (*QuoteModel, error) {
	now := time.Now().UTC()
	feesJSON, err := json.Marshal(quote.Fees)
	if err != nil {
		return nil, fmt.Errorf("encode quote fees: %w", err)
	}
	model := &QuoteModel{
		ID:         uuid.New(),
		RateID:     quote.Rate.ID,
		Rate:       rateToModel(quote.Rate),
		Identifier: quote.Identifier,
		Amount:     quote.Amount,
		Direction:  quote.Direction,
		Fees:       feesJSON,
		CreatedAt:  now,
		UpdatedAt:  now,
		ExpiresAt:  quote.ExpiresAt,
	}
	if model.RateID == uuid.Nil {
		return nil, errors.New("quote rate ID is required")
	}
	if _, err := s.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return nil, fmt.Errorf("insert quote: %w", err)
	}
	return model, nil
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (*Quote, error) {
	model := new(QuoteModel)
	err := s.db.NewSelect().
		Model(model).
		Relation("Rate").
		Where("quote.id = ?", id).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select quote: %w", err)
	}
	return model.toQuote()
}

func (s *Store) GetByIdentifier(ctx context.Context, identifier string, amount decimal.Decimal, direction string) (*Quote, error) {
	model := new(QuoteModel)
	err := s.db.NewSelect().
		Model(model).
		Relation("Rate").
		Where("quote.identifier = ?", identifier).
		Where("quote.amount = ?", amount).
		Where("quote.direction = ?", direction).
		Order("quote.created_at DESC").
		Limit(1).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select quote: %w", err)
	}
	return model.toQuote()
}

func (s *Store) ListActive(ctx context.Context, now time.Time) ([]Quote, error) {
	models := make([]QuoteModel, 0)
	if err := s.db.NewSelect().
		Model(&models).
		Relation("Rate").
		Where("quote.expires_at > ?", now).
		Order("quote.created_at DESC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select active quotes: %w", err)
	}

	quotes := make([]Quote, 0, len(models))
	for i := range models {
		quote, err := models[i].toQuote()
		if err != nil {
			return nil, err
		}
		quotes = append(quotes, *quote)
	}
	return quotes, nil
}

func (s *Store) Update(ctx context.Context, quote *Quote) (*Quote, error) {
	feesJSON, err := json.Marshal(quote.Fees)
	if err != nil {
		return nil, fmt.Errorf("encode quote fees: %w", err)
	}
	model := &QuoteModel{
		ID:         quote.ID,
		RateID:     quote.Rate.ID,
		Rate:       rateToModel(quote.Rate),
		Identifier: quote.Identifier,
		Amount:     quote.Amount,
		Direction:  quote.Direction,
		Fees:       feesJSON,
		CreatedAt:  quote.CreatedAt,
		UpdatedAt:  quote.UpdatedAt,
		ExpiresAt:  quote.ExpiresAt,
	}
	if model.RateID == uuid.Nil {
		return nil, errors.New("quote rate ID is required")
	}
	result, err := s.db.NewUpdate().
		Model(model).
		Column("rate_id", "identifier", "amount", "direction", "fees", "updated_at", "expires_at").
		Where("id = ?", quote.ID).
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("update quote: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("get updated quote rows affected: %w", err)
	}
	if rows == 0 {
		return nil, ErrNotFound
	}
	return model.toQuote()
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.NewDelete().
		Model((*QuoteModel)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete quote: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted quote rows affected: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
