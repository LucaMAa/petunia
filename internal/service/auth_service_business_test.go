package service

import (
	"errors"
	"testing"

	"petunia/internal/dto"
	"petunia/internal/model"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type businessUserRepositoryStub struct {
	users     map[string]*model.User
	saveCalls int
}

func (r *businessUserRepositoryStub) Create(user *model.User) error {
	if r.users[user.Email] != nil {
		return errors.New("duplicate email")
	}
	r.users[user.Email] = user
	return nil
}

func (r *businessUserRepositoryStub) FindByID(id uuid.UUID) (*model.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, nil
}

func (r *businessUserRepositoryStub) FindByEmail(email string) (*model.User, error) {
	return r.users[email], nil
}

func (r *businessUserRepositoryStub) FindAll(dto.ListUsersParams) ([]model.User, int64, error) {
	return nil, 0, nil
}

func (r *businessUserRepositoryStub) FindByStatus(model.UserStatus) ([]model.User, error) {
	return nil, nil
}

func (r *businessUserRepositoryStub) ExistsByEmail(email string) (bool, error) {
	return r.users[email] != nil, nil
}

func (r *businessUserRepositoryStub) Save(user *model.User) error {
	r.users[user.Email] = user
	r.saveCalls++
	return nil
}

func (r *businessUserRepositoryStub) Delete(id uuid.UUID) error {
	for email, user := range r.users {
		if user.ID == id {
			delete(r.users, email)
		}
	}
	return nil
}

func (r *businessUserRepositoryStub) SearchByName(string, uuid.UUID) ([]model.User, error) {
	return nil, nil
}

func TestRegisterBusinessCreatesBusinessRoleAndIsIdempotent(t *testing.T) {
	users := &businessUserRepositoryStub{users: make(map[string]*model.User)}
	auth := NewAuthService(users, nil, nil)
	input := dto.RegisterDto{FirstName: "Ada", LastName: "Lovelace", Email: "ADA@example.test", Password: "test-password"}

	created, err := auth.RegisterBusiness(input)
	if err != nil {
		t.Fatal(err)
	}
	if created.Role != model.RoleBusiness || created.Status != model.StatusEnabled || created.Email != "ada@example.test" {
		t.Fatalf("unexpected business account: %+v", created)
	}
	if bcrypt.CompareHashAndPassword([]byte(created.Password), []byte(input.Password)) != nil {
		t.Fatal("business account password was not bcrypt hashed")
	}

	retried, err := auth.RegisterBusiness(input)
	if err != nil {
		t.Fatal(err)
	}
	if retried.ID != created.ID || len(users.users) != 1 {
		t.Fatalf("retry created a duplicate account: first=%s retry=%s count=%d", created.ID, retried.ID, len(users.users))
	}
}

func TestRegisterBusinessPromotesMatchingExistingAccount(t *testing.T) {
	password := "test-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	existing := &model.User{
		ID: uuid.New(), FirstName: "Ada", LastName: "Lovelace", Email: "ada@example.test",
		Password: string(hash), Status: model.StatusEnabled,
	}
	users := &businessUserRepositoryStub{users: map[string]*model.User{existing.Email: existing}}
	auth := NewAuthService(users, nil, nil)

	linked, err := auth.RegisterBusiness(dto.RegisterDto{
		FirstName: "Ada", LastName: "Lovelace", Email: existing.Email, Password: password,
	})
	if err != nil {
		t.Fatal(err)
	}
	if linked.ID != existing.ID || linked.Role != model.RoleBusiness || users.saveCalls != 1 || len(users.users) != 1 {
		t.Fatalf("existing account was not safely promoted: user=%+v saves=%d users=%d", linked, users.saveCalls, len(users.users))
	}
}
