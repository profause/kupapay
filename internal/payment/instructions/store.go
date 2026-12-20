package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
	transfer "github.com/profause/kupapay/internal/payment/transfer"
	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"go.uber.org/fx"
)

var (
	ErrNotFound            = errors.New("payment method not found")
	ErrInstructionNotFound = errors.New("payment instruction not found")
)

type Store struct {
	db *bun.DB
}

type StoreParams struct {
	fx.In

	DB *database.PostgresSQL
	// Methods, Providers, and Transfers ensure their tables exist before this
	// store reads from them.
	Methods   *methods.Store
	Providers *providers.Store
	Transfers *transfer.Store
}

func NewStore(p StoreParams) (*Store, error) {
	if p.DB == nil || p.DB.DB == nil {
		return nil, errors.New("payment instructions database is required")
	}
	if p.Methods == nil {
		return nil, errors.New("payment method store is required")
	}
	if p.Providers == nil {
		return nil, errors.New("payment provider store is required")
	}
	if p.Transfers == nil {
		return nil, errors.New("transfer store is required")
	}
	store := &Store{db: p.DB.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*PaymentInstructionModel)(nil)).
		IfNotExists().
		WithForeignKeys().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create payment instructions table: %w", err)
	}
	return store, nil
}

// GetActiveMethod resolves an active payment method for the currency by ID,
// alias, or name, and attaches its provider when the provider reference is
// resolvable.
func (s *Store) GetActiveMethod(ctx context.Context, currency, method string) (*ResolvedMethod, error) {
	model := new(methods.PaymentMethodModel)
	query := s.db.NewSelect().
		Model(model).
		Where("payment_method.supported_currency = ?", currency).
		Where("payment_method.status = ?", methods.StatusActive).
		Order("payment_method.created_at DESC").
		Limit(1)

	if id, err := uuid.Parse(method); err == nil {
		query = query.Where("payment_method.id = ?", id)
	} else {
		needle := strings.ToLower(method)
		query = query.Where(
			"(LOWER(payment_method.name) = ? OR LOWER(payment_method.alias) = ?)",
			needle, needle,
		)
	}

	if err := query.Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("select payment method: %w", err)
	}

	resolved := &ResolvedMethod{Method: *model}
	providerID, err := uuid.Parse(model.ProviderID)
	if err != nil {
		// Legacy rows can reference a provider by code; the instructions still
		// work without the provider display fields.
		return resolved, nil
	}

	provider := new(providers.PaymentProviderModel)
	err = s.db.NewSelect().
		Model(provider).
		Where("payment_provider.id = ?", providerID).
		Scan(ctx)
	switch {
	case err == nil:
		resolved.Provider = provider
	case errors.Is(err, sql.ErrNoRows):
	default:
		return nil, fmt.Errorf("select payment provider: %w", err)
	}
	return resolved, nil
}

// GetInstruction resolves the stored payment instruction for a direction and
// active payment method by ID, alias, or name. It attaches the resolved method
// and provider details needed to render the instruction response.
func (s *Store) GetInstruction(ctx context.Context, direction, method string) (*ResolvedInstruction, error) {
	_, currency, _ := strings.Cut(direction, "_")
	resolved, err := s.GetActiveMethod(ctx, currency, method)
	if err != nil {
		return nil, err
	}

	instruction := new(PaymentInstructionModel)
	err = s.db.NewSelect().
		Model(instruction).
		Where("pi.direction = ?", direction).
		Where("pi.method_id = ?", resolved.Method.ID).
		Order("pi.created_at DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInstructionNotFound
		}
		return nil, fmt.Errorf("select payment instruction: %w", err)
	}
	instruction.Method = &resolved.Method
	return &ResolvedInstruction{Instruction: *instruction, Provider: resolved.Provider}, nil
}

// GetDraftTransfer returns the most recent non-deleted draft transfer for an
// identifier and direction, or nil when none matches.
func (s *Store) GetDraftTransfer(ctx context.Context, identifier, direction string) (*transfer.TransferModel, error) {
	model := new(transfer.TransferModel)
	err := s.db.NewSelect().
		Model(model).
		Where("transfers.identifier = ?", identifier).
		Where("transfers.direction = ?", direction).
		Where("transfers.status = ?", transfer.StatusDraft).
		Where("transfers.deleted_at IS NULL").
		Order("transfers.created_at DESC").
		Limit(1).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("select draft transfer: %w", err)
	}
	return model, nil
}

func (s *Store) Create(ctx context.Context, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error) {
	methodID, err := uuid.Parse(request.MethodID)
	if err != nil {
		return nil, ErrInvalidPaymentInstruction
	}
	if err := s.requireMethod(ctx, methodID); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	model := &PaymentInstructionModel{
		UUID:            uuid.New(),
		Direction:       request.Direction,
		MethodID:        methodID,
		Account:         request.Account,
		AccountName:     request.AccountName,
		ReferenceFormat: request.ReferenceFormat,
		Provider:        request.Provider,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if _, err := s.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return nil, fmt.Errorf("insert payment instruction: %w", err)
	}
	return model.ToResponse(), nil
}

func (s *Store) Update(ctx context.Context, id uuid.UUID, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error) {
	methodID, err := uuid.Parse(request.MethodID)
	if err != nil {
		return nil, ErrInvalidPaymentInstruction
	}
	if err := s.requireMethod(ctx, methodID); err != nil {
		return nil, err
	}

	model := &PaymentInstructionModel{
		UUID:            id,
		Direction:       request.Direction,
		MethodID:        methodID,
		Account:         request.Account,
		AccountName:     request.AccountName,
		ReferenceFormat: request.ReferenceFormat,
		Provider:        request.Provider,
		UpdatedAt:       time.Now().UTC(),
	}
	result, err := s.db.NewUpdate().
		Model(model).
		Column(
			"direction",
			"method_id",
			"account",
			"account_name",
			"reference_format",
			"provider",
			"updated_at",
		).
		Where("uuid = ?", id).
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("update payment instruction: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("get updated payment instruction rows affected: %w", err)
	}
	if rows == 0 {
		return nil, ErrInstructionNotFound
	}

	updated := new(PaymentInstructionModel)
	if err := s.db.NewSelect().
		Model(updated).
		Where("pi.uuid = ?", id).
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select updated payment instruction: %w", err)
	}
	return updated.ToResponse(), nil
}

func (s *Store) requireMethod(ctx context.Context, methodID uuid.UUID) error {
	exists, err := s.db.NewSelect().
		Table("payment_methods").
		Where("id = ?", methodID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check payment method: %w", err)
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}
