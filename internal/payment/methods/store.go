package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/fees"
	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"go.uber.org/fx"
)

var (
	ErrNotFound         = errors.New("payment method not found")
	ErrProviderNotFound = errors.New("payment provider not found")
	ErrFeeNotFound      = errors.New("fee not found")
)

type Store struct {
	db   *bun.DB
	fees *fees.Store
}

type StoreParams struct {
	fx.In

	DB *database.PostgresSQL
	// Fees ensures the rates/fees tables exist before payment_methods is
	// created with its fee_id foreign key.
	Fees *fees.Store
}

func NewStore(p StoreParams) (*Store, error) {
	if p.DB == nil || p.DB.DB == nil {
		return nil, errors.New("payment method database is required")
	}
	if p.Fees == nil {
		return nil, errors.New("fee store is required")
	}

	store := &Store{db: p.DB.DB, fees: p.Fees}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*PaymentMethodModel)(nil)).
		IfNotExists().
		WithForeignKeys().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create payment methods table: %w", err)
	}
	return store, nil
}

func (s *Store) Create(ctx context.Context, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error) {
	if err := s.requireProvider(ctx, request.ProviderId); err != nil {
		return nil, err
	}
	if err := s.requireFee(ctx, request.FeeId); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	model := &PaymentMethodModel{
		ID:                uuid.New(),
		Name:              request.Name,
		Type:              request.Type,
		ProviderID:        request.ProviderId,
		Alias:             request.Alias,
		Description:       request.Description,
		SupportedCurrency: request.SupportedCurrency,
		Status:            request.Status,
		FeeAccount:        request.FeeAccount,
		PoolAccount:       request.PoolAccount,
		FeeID:             request.FeeId,
		ReferenceFormat:   request.ReferenceFormat,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if _, err := s.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return nil, fmt.Errorf("insert payment method: %w", err)
	}
	return model.ToResponse(), nil
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (*CreatePaymentMethodResponse, error) {
	model := new(PaymentMethodModel)
	err := s.db.NewSelect().
		Model(model).
		Where("payment_method.id = ?", id).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select payment method: %w", err)
	}
	return model.ToResponse(), nil
}

func (s *Store) List(ctx context.Context, filter *PaymentMethodFilter) ([]CreatePaymentMethodResponse, error) {
	models := make([]PaymentMethodModel, 0)
	query := s.db.NewSelect().Model(&models).Order("payment_method.created_at DESC")

	if filter != nil {
		if filter.Name != "" {
			query = query.Where("payment_method.name ILIKE ? AND status = 'ACTIVE'", "%"+filter.Name+"%")
		}
		if filter.Type != "" {
			query = query.Where("payment_method.type = ? AND status = 'ACTIVE'", filter.Type)
		}
		if filter.SupportedCurrency != "" {
			query = query.Where("payment_method.supported_currency = ? AND status = 'ACTIVE'", filter.SupportedCurrency)
		}
		if filter.Status != "" {
			query = query.Where("payment_method.status = ? AND status = 'ACTIVE'", filter.Status)
		}
		if filter.Direction != "" {

			ccy := strings.Split(filter.Direction, "_")[1]

			query = query.Where("payment_method.supported_currency = ? AND status = 'ACTIVE'", ccy)
		}
	}

	if err := query.Scan(ctx); err != nil {
		return nil, fmt.Errorf("select payment methods: %w", err)
	}

	methods := make([]CreatePaymentMethodResponse, 0, len(models))
	for i := range models {
		methods = append(methods, *models[i].ToResponse())
	}
	return methods, nil
}

func (s *Store) Update(ctx context.Context, id uuid.UUID, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error) {
	if err := s.requireProvider(ctx, request.ProviderId); err != nil {
		return nil, err
	}
	if err := s.requireFee(ctx, request.FeeId); err != nil {
		return nil, err
	}

	model := &PaymentMethodModel{
		ID:                id,
		Name:              request.Name,
		Type:              request.Type,
		ProviderID:        request.ProviderId,
		Alias:             request.Alias,
		Description:       request.Description,
		SupportedCurrency: request.SupportedCurrency,
		Status:            request.Status,
		FeeAccount:        request.FeeAccount,
		PoolAccount:       request.PoolAccount,
		FeeID:             request.FeeId,
		ReferenceFormat:   request.ReferenceFormat,
		UpdatedAt:         time.Now().UTC(),
	}
	result, err := s.db.NewUpdate().
		Model(model).
		Column(
			"name",
			"type",
			"provider_id",
			"alias",
			"description",
			"supported_currency",
			"status",
			"fee_account",
			"pool_account",
			"fee_id",
			"reference_format",
			"updated_at",
		).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("update payment method: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("get updated payment method rows affected: %w", err)
	}
	if rows == 0 {
		return nil, ErrNotFound
	}
	return model.ToResponse(), nil
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.NewDelete().
		Model((*PaymentMethodModel)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete payment method: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted payment method rows affected: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) requireProvider(ctx context.Context, providerID string) error {
	exists, err := s.db.NewSelect().
		Table("payment_providers").
		Where("id = ?", providerID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check payment provider: %w", err)
	}
	if !exists {
		return ErrProviderNotFound
	}
	return nil
}

func (s *Store) requireFee(ctx context.Context, feeID uuid.UUID) error {
	if feeID == uuid.Nil {
		return nil
	}
	if _, err := s.fees.GetByID(ctx, feeID); err != nil {
		if errors.Is(err, fees.ErrNotFound) {
			return ErrFeeNotFound
		}
		return fmt.Errorf("check fee: %w", err)
	}
	return nil
}
