package user_test

import (
	"errors"
	"testing"

	"github.com/not-empty/grit-bff/domains/user"
	passwordhash "github.com/not-empty/grit-bff/util/password_hash"
)

// ---------- MOCK COMPLETO ----------

type MockApi struct {
	CreateFunc func(data any) (any, error)
	ListFunc   func(filter string) ([]user.User, error)
	DeleteFunc func(id string) (any, error)
	GetOneFunc func(id string) (user.User, error)
	UpdateFunc func(id string, data any) (any, error)
}

func (m *MockApi) Create(data any) (any, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(data)
	}
	return nil, nil
}

func (m *MockApi) List(filter string) ([]user.User, error) {
	if m.ListFunc != nil {
		return m.ListFunc(filter)
	}
	return nil, nil
}

func (m *MockApi) Delete(id string) (any, error) {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(id)
	}
	return nil, nil
}

func (m *MockApi) GetOne(id string) (user.User, error) {
	if m.GetOneFunc != nil {
		return m.GetOneFunc(id)
	}
	return user.User{}, nil
}

func (m *MockApi) Update(id string, data any) (any, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(id, data)
	}
	return nil, nil
}

// ---------- TESTES ----------

func TestUserService_Add(t *testing.T) {
	var createdUser any

	mock := &MockApi{
		CreateFunc: func(data any) (any, error) {
			createdUser = data
			return nil, nil
		},
	}

	service := user.UserService{Api: mock}
	input := user.UserRegister{
		Email:    "test@example.com",
		Password: "plaintext",
	}

	err := service.Add(input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if createdUser == nil {
		t.Fatal("expected user to be passed to Create")
	}

	userCreated := createdUser.(user.UserRegister)
	if userCreated.Password == "plaintext" {
		t.Error("expected hashed password, got plaintext")
	}
}

func TestUserService_Login_Success(t *testing.T) {
	password := "secret123"
	hashed, _ := passwordhash.HashPassword(password)

	mock := &MockApi{
		ListFunc: func(filter string) ([]user.User, error) {
			return []user.User{
				{Email: "user@example.com", Password: hashed},
			}, nil
		},
	}

	service := user.UserService{Api: mock}

	token, _, err := service.Login("user@example.com", password)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if token == "" {
		t.Error("expected token, got empty string")
	}
}

func TestUserService_Login_InvalidPassword(t *testing.T) {
	password := "correct123"
	hashed, _ := passwordhash.HashPassword(password)

	mock := &MockApi{
		ListFunc: func(filter string) ([]user.User, error) {
			return []user.User{
				{Email: "user@example.com", Password: hashed},
			}, nil
		},
	}

	service := user.UserService{Api: mock}

	_, _, err := service.Login("user@example.com", "wrongpassword")
	if err == nil || err.Error() != "invalid password" {
		t.Errorf("expected 'invalid password' error, got: %v", err)
	}
}

func TestUserService_Login_UserNotFound(t *testing.T) {
	mock := &MockApi{
		ListFunc: func(filter string) ([]user.User, error) {
			return []user.User{}, nil
		},
	}

	service := user.UserService{Api: mock}

	token, _, err := service.Login("notfound@example.com", "password")

	if err != nil {
		t.Fatalf("expected no error for missing user, got: %v", err)
	}

	if token != "" {
		t.Errorf("expected empty token, got: %s", token)
	}
}

func TestUserService_Login_ListError(t *testing.T) {
	mock := &MockApi{
		ListFunc: func(filter string) ([]user.User, error) {
			return nil, errors.New("db error")
		},
	}

	service := user.UserService{Api: mock}

	_, _, err := service.Login("user@example.com", "password")
	if err == nil {
		t.Error("expected error when List returns error")
	}
}
