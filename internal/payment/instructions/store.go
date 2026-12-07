package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"go.uber.org/fx"
)

var ErrNotFound = errors.New("payment method not found")

type Store struct {
	db *bun.DB
}

type StoreParams struct {
	fx.In

	DB *database.PostgresSQL
	// Methods and Providers ensure their tables exist before this store reads
	// from them.
	Methods   *methods.Store
	Providers *providers.Store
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
	return &Store{db: p.DB.DB}, nil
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
