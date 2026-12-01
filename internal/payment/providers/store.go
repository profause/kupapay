package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	methods "github.com/profause/kupapay/internal/payment/methods"
	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
)

var (
	ErrNotFound      = errors.New("payment provider not found")
	ErrConflict      = errors.New("payment provider already exists")
	ErrProviderInUse = errors.New("payment provider has payment methods")
)

type Store struct {
	db *bun.DB
}

func NewStore(db *database.PostgresSQL) (*Store, error) {
	if db == nil || db.DB == nil {
		return nil, errors.New("payment provider database is required")
	}

	store := &Store{db: db.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*PaymentProviderModel)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create payment providers table: %w", err)
	}
	return store, nil
}

func (s *Store) Create(ctx context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	now := time.Now().UTC()
	model := &PaymentProviderModel{
		Code:      request.Code,
		Name:      request.Name,
		Status:    request.Status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := s.db.NewInsert().Model(model).Exec(ctx); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("insert payment provider: %w", err)
	}
	return model.ToResponse(), nil
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (*PaymentProviderResponse, error) {
	model := new(PaymentProviderModel)
	err := s.db.NewSelect().
		Model(model).
		Relation("PaymentMethods").
		Where("payment_provider.id = ?", id).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select payment provider: %w", err)
	}
	return model.ToResponse(), nil
}

func (s *Store) List(ctx context.Context) ([]PaymentProviderResponse, error) {
	models := make([]PaymentProviderModel, 0)
	if err := s.db.NewSelect().
		Model(&models).
		Relation("PaymentMethods").
		Order("payment_provider.created_at DESC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select payment providers: %w", err)
	}

	providers := make([]PaymentProviderResponse, 0, len(models))
	for i := range models {
		providers = append(providers, *models[i].ToResponse())
	}
	return providers, nil
}

func (s *Store) Update(ctx context.Context, id uuid.UUID, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	model := &PaymentProviderModel{
		ID:        id,
		Name:      request.Name,
		Code:      request.Code,
		Status:    request.Status,
		UpdatedAt: time.Now().UTC(),
	}
	result, err := s.db.NewUpdate().
		Model(model).
		Column("name", "code", "status", "updated_at").
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("update payment provider: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("get updated payment provider rows affected: %w", err)
	}
	if rows == 0 {
		return nil, ErrNotFound
	}
	return model.ToResponse(), nil
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	inUse, err := s.db.NewSelect().
		Model((*methods.PaymentMethodModel)(nil)).
		Where("provider_id = ?", id).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check payment methods for provider: %w", err)
	}
	if inUse {
		return ErrProviderInUse
	}

	result, err := s.db.NewDelete().
		Model((*PaymentProviderModel)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete payment provider: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted payment provider rows affected: %w", err)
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
