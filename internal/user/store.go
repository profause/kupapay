package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/database"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
)

var (
	ErrNotFound = errors.New("user not found")
	ErrConflict = errors.New("user identifier already exists")
)

type Store struct {
	db *bun.DB
}

func NewStore(db *database.PostgresSQL) (*Store, error) {
	if db == nil || db.DB == nil {
		return nil, errors.New("user database is required")
	}

	store := &Store{db: db.DB}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := store.db.NewCreateTable().
		Model((*UserModel)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("create users table: %w", err)
	}
	return store, nil
}

func (s *Store) Create(ctx context.Context, user *User) (*User, error) {
	model := &UserModel{
		ID:           uuid.New(),
		Name:         user.Name,
		MobileNumber: user.MobileNumber,
		Identifier:   user.Identifier,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if _, err := s.db.NewInsert().Model(model).Exec(ctx); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}
	return model.toUser(), nil
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	model := new(UserModel)
	err := s.db.NewSelect().
		Model(model).
		Where("id = ?", id).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select user: %w", err)
	}
	return model.toUser(), nil
}

func (s *Store) GetByIdentifier(ctx context.Context, identifier string) (*User, error) {
	model := new(UserModel)
	err := s.db.NewSelect().
		Model(model).
		Where("identifier = ?", identifier).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select user: %w", err)
	}
	return model.toUser(), nil
}

func (s *Store) List(ctx context.Context) ([]User, error) {
	models := make([]UserModel, 0)
	if err := s.db.NewSelect().
		Model(&models).
		Order("created_at DESC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}

	users := make([]User, 0, len(models))
	for i := range models {
		users = append(users, *models[i].toUser())
	}
	return users, nil
}

func (s *Store) Update(ctx context.Context, user *User) (*User, error) {
	model := &UserModel{
		ID:           user.ID,
		Name:         user.Name,
		MobileNumber: user.MobileNumber,
		Identifier:   user.Identifier,
		UpdatedAt:    time.Now().UTC(),
	}
	result, err := s.db.NewUpdate().
		Model(model).
		Column("name", "mobile_number", "identifier", "updated_at").
		Where("id = ?", user.ID).
		Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("update user: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("get updated user rows affected: %w", err)
	}
	if rows == 0 {
		return nil, ErrNotFound
	}
	return model.toUser(), nil
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.NewDelete().
		Model((*UserModel)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted user rows affected: %w", err)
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
