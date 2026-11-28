package user

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type repositoryStub struct {
	created    *User
	updated    *User
	identifier string
	createErr  error
}

func (r *repositoryStub) Create(_ context.Context, user *User) (*User, error) {
	copy := *user
	r.created = &copy
	if r.createErr != nil {
		return nil, r.createErr
	}
	return &copy, nil
}

func (*repositoryStub) GetByID(context.Context, uuid.UUID) (*User, error) {
	return nil, nil
}

func (r *repositoryStub) GetByIdentifier(_ context.Context, identifier string) (*User, error) {
	r.identifier = identifier
	return nil, nil
}

func (*repositoryStub) List(context.Context) ([]User, error) {
	return nil, nil
}

func (r *repositoryStub) Update(_ context.Context, user *User) (*User, error) {
	copy := *user
	r.updated = &copy
	return &copy, nil
}

func (*repositoryStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func TestServiceCreateNormalizesUserFields(t *testing.T) {
	store := &repositoryStub{}
	svc := &service{store: store}

	created, err := svc.Create(context.Background(), User{
		Name:         " Ada Lovelace ",
		MobileNumber: " +1 555 0100 ",
		Identifier:   " ada-01 ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created == nil || store.created.Name != "Ada Lovelace" ||
		store.created.MobileNumber != "+1 555 0100" || store.created.Identifier != "ada-01" {
		t.Fatalf("Create() stored user = %+v", store.created)
	}
	if created.Name != store.created.Name {
		t.Fatalf("Create() returned user = %+v, want normalized data", created)
	}
}

func TestServiceCreateRejectsMissingFields(t *testing.T) {
	store := &repositoryStub{}
	svc := &service{store: store}

	_, err := svc.Create(context.Background(), User{
		Name:         "   ",
		MobileNumber: "+1 555 0100",
		Identifier:   "ada-01",
	})
	if !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("Create() error = %v, want ErrInvalidUser", err)
	}
	if store.created != nil {
		t.Fatal("Create() called repository with invalid user")
	}
}

func TestServiceUpdateRequiresID(t *testing.T) {
	store := &repositoryStub{}
	svc := &service{store: store}

	_, err := svc.Update(context.Background(), User{
		Name:         "Ada Lovelace",
		MobileNumber: "+1 555 0100",
		Identifier:   "ada-01",
	})
	if !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("Update() error = %v, want ErrInvalidUser", err)
	}
	if store.updated != nil {
		t.Fatal("Update() called repository without a user ID")
	}
}

func TestServiceGetByIdentifierTrimsInput(t *testing.T) {
	store := &repositoryStub{}
	svc := &service{store: store}

	if _, err := svc.GetByIdentifier(context.Background(), " ada-01 "); err != nil {
		t.Fatalf("GetByIdentifier() error = %v", err)
	}
	if store.identifier != "ada-01" {
		t.Fatalf("repository identifier = %q, want %q", store.identifier, "ada-01")
	}
}
