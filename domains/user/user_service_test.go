package user_test

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/not-empty/grit-bff/domains/user"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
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

type CacheMock struct {
	SetFunc  func(item *memcache.Item) error
	GetFunc  func(key string) (*memcache.Item, error)
	PingFunc func() error
}

func (c *CacheMock) Set(item *memcache.Item) error {
	if c.SetFunc != nil {
		return c.SetFunc(item)
	}

	return nil
}

func (c *CacheMock) Get(key string) (*memcache.Item, error) {
	if c.GetFunc != nil {
		return c.GetFunc(key)
	}

	return nil, nil
}

func (c *CacheMock) Ping() error {
	if c.PingFunc != nil {
		return c.PingFunc()
	}

	return nil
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

	cacheMock := &CacheMock{}

	service := user.UserService{Api: mock, Cache: cacheMock}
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

func TestUserService_Add_error_to_hash_password(t *testing.T) {
	var createdUser any

	mock := &MockApi{
		CreateFunc: func(data any) (any, error) {
			createdUser = data
			return nil, nil
		},
	}

	cacheMock := &CacheMock{}

	service := user.UserService{Api: mock, Cache: cacheMock}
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
	err := os.Setenv("JWT_SECRET", "my_test_secret")
	if err != nil {
		t.Fatalf("failed to set env: %v", err)
	}

	password := "secret123"
	hashed, _ := passwordhash.HashPassword(password)

	mock := &MockApi{
		ListFunc: func(filter string) ([]user.User, error) {
			return []user.User{
				{Email: "user@example.com", Password: hashed},
			}, nil
		},
	}

	cacheMock := &CacheMock{}

	service := user.UserService{Api: mock, Cache: cacheMock}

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

	cacheMock := &CacheMock{}

	service := user.UserService{Api: mock, Cache: cacheMock}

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

	cacheMock := &CacheMock{}

	service := user.UserService{Api: mock, Cache: cacheMock}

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

	cacheMock := &CacheMock{}

	service := user.UserService{Api: mock, Cache: cacheMock}

	_, _, err := service.Login("user@example.com", "password")
	if err == nil {
		t.Error("expected error when List returns error")
	}
}

func TestRefresh_Success(t *testing.T) {
	expectedUserID := "user-123"

	os.Setenv("JWT_SECRET", "teste-secret")
	refreshToken, _ := authjwt.GenerateToken("testeId", 15*time.Minute, true)

	cache := &CacheMock{
		GetFunc: func(key string) (*memcache.Item, error) {
			return &memcache.Item{Key: key, Value: []byte(expectedUserID)}, nil
		},
	}

	service := &user.UserService{
		Cache: cache,
		Api:   &MockApi{},
	}

	_, err := service.Refresh(refreshToken)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRefresh_InvidId(t *testing.T) {
	expectedUserID := ""

	os.Setenv("JWT_SECRET", "teste-secret")
	refreshToken, _ := authjwt.GenerateToken("", 15*time.Minute, true)

	cache := &CacheMock{
		GetFunc: func(key string) (*memcache.Item, error) {
			return &memcache.Item{Key: key, Value: []byte(expectedUserID)}, nil
		},
	}

	service := &user.UserService{
		Cache: cache,
		Api:   &MockApi{},
	}

	_, err := service.Refresh(refreshToken)
	if err == nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
