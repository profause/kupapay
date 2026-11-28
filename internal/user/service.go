package user

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/fx"
)

var ErrInvalidUser = errors.New("name, mobile number, and identifier are required")

type Service interface {
	Create(ctx context.Context, user User) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	List(ctx context.Context) ([]User, error)
	Update(ctx context.Context, user User) (*User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByIdentifier(ctx context.Context, identifier string) (*User, error)
}

var _ repository = (*Store)(nil)
var _ Service = (*service)(nil)

type service struct {
	store repository
}

type ServiceParams struct {
	fx.In

	Store repository
}

func NewService(p ServiceParams) (Service, error) {
	if p.Store == nil {
		return nil, errors.New("user store is required")
	}
	return &service{store: p.Store}, nil
}

func (s *service) Create(ctx context.Context, user User) (*User, error) {
	user = normalizeUser(user)
	if err := validateUser(user); err != nil {
		return nil, err
	}
	return s.store.Create(ctx, &user)
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return s.store.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context) ([]User, error) {
	return s.store.List(ctx)
}

func (s *service) Update(ctx context.Context, user User) (*User, error) {
	user = normalizeUser(user)
	if user.ID == uuid.Nil {
		return nil, ErrInvalidUser
	}
	if err := validateUser(user); err != nil {
		return nil, err
	}
	return s.store.Update(ctx, &user)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func normalizeUser(user User) User {
	user.Name = strings.TrimSpace(user.Name)
	user.MobileNumber = strings.TrimSpace(user.MobileNumber)
	user.Identifier = strings.TrimSpace(user.Identifier)
	return user
}

func validateUser(user User) error {
	if user.Name == "" || user.MobileNumber == "" || user.Identifier == "" {
		return ErrInvalidUser
	}
	return nil
}

func (s *service) GetByIdentifier(ctx context.Context, identifier string) (*User, error) {
	return s.store.GetByIdentifier(ctx, strings.TrimSpace(identifier))
}
