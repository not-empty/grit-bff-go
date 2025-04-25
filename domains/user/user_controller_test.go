package user_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/not-empty/grit-bff/domains/user"
)

// Mock do serviço
type MockService struct {
	AddFunc     func(user.UserRegister) error
	LoginFunc   func(email, password string) (string, string, error)
	RefreshFunc func(token string) (string, error)
}

func (m *MockService) Add(u user.UserRegister) error {
	if m.AddFunc != nil {
		return m.AddFunc(u)
	}
	return nil
}

func (m *MockService) Login(email, password string) (string, string, error) {
	if m.LoginFunc != nil {
		return m.LoginFunc(email, password)
	}
	return "mock-token", "mock-refresh-token", nil
}

func (m *MockService) Refresh(refreshToken string) (token string, err error) {
	if m.RefreshFunc != nil {
		return m.RefreshFunc(token)
	}

	return "", nil
}

func TestRegister_Success(t *testing.T) {
	mockService := &MockService{
		AddFunc: func(u user.UserRegister) error {
			return nil
		},
	}

	controller := user.NewUserController(mockService)

	body := `{"email": "test@example.com", "password": "123456"}`
	req := httptest.NewRequest("POST", "/user/add", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	controller.Register(rr, req)

	if rr.Code != http.StatusOK && rr.Code != http.StatusNoContent {
		t.Errorf("expected 200 or 204, got: %d", rr.Code)
	}
}

func TestRegister_InvalidPayload(t *testing.T) {
	mockService := &MockService{
		AddFunc: func(u user.UserRegister) error {
			return nil
		},
	}

	controller := user.NewUserController(mockService)

	body := `{"email": nil, "password": nil}`
	req := httptest.NewRequest("POST", "/user/add", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	controller.Register(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got: %d", rr.Code)
	}
}

func TestRegister_ServiceError(t *testing.T) {
	mockService := &MockService{
		AddFunc: func(u user.UserRegister) error {
			return fmt.Errorf("Error to save user data")
		},
	}

	controller := user.NewUserController(mockService)

	body := `{"email": "teste@example.com", "password": "123456"}`
	req := httptest.NewRequest("POST", "/user/add", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	controller.Register(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got: %d", rr.Code)
	}
}

func TestLogin_InvalidPayload(t *testing.T) {
	mockService := &MockService{
		LoginFunc: func(email, password string) (string, string, error) {
			return "fake-token", "fake-refresh-token", nil
		},
	}

	controller := user.NewUserController(mockService)

	payload := []byte(`"email": nil,"Password": nil}`)
	req := httptest.NewRequest("POST", "/user/login", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	controller.Login(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got: %d", rr.Code)
	}
}

func TestLogin_ErrorToLogin(t *testing.T) {
	mockService := &MockService{
		LoginFunc: func(email, password string) (string, string, error) {
			return "", "", fmt.Errorf("Error to generate token")
		},
	}

	controller := user.NewUserController(mockService)

	payload := map[string]string{
		"email":    "test@example.com",
		"Password": "123456",
	}

	jsonData, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/user/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	controller.Login(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got: %d", rr.Code)
	}
}

func TestLogin_Success(t *testing.T) {
	mockService := &MockService{
		LoginFunc: func(email, password string) (string, string, error) {
			return "fake-token", "fake-refresh-token", nil
		},
	}

	controller := user.NewUserController(mockService)

	payload := map[string]string{
		"email":    "test@example.com",
		"Password": "123456",
	}

	jsonData, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/user/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	controller.Login(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got: %d", rr.Code)
	}

	// Verifica se o cookie foi setado
	cookies := rr.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == "X-refresh-token" && c.Value == "fake-refresh-token" {
			found = true
		}
	}
	if !found {
		t.Error("expected X-refresh-token cookie with value 'fake-refresh-token'")
	}
}

func TestUserController_Refresh_Success(t *testing.T) {
	mockService := &MockService{
		RefreshFunc: func(token string) (string, error) {
			return "new-token", nil
		},
	}

	userController := user.NewUserController(mockService)

	req := httptest.NewRequest("POST", "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  "X-refresh-token",
		Value: "valid-refresh-token",
	})

	rec := httptest.NewRecorder()

	userController.Refresh(rec, req)

	resp := rec.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestUserController_Refresh_Missing_Token(t *testing.T) {
	mockService := &MockService{
		RefreshFunc: func(token string) (string, error) {
			return "new-token", nil
		},
	}

	userController := user.NewUserController(mockService)

	req := httptest.NewRequest("POST", "/auth/refresh", nil)

	rec := httptest.NewRecorder()

	userController.Refresh(rec, req)

	resp := rec.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", resp.StatusCode)
	}
}

func TestUserController_Refresh_Error(t *testing.T) {
	mockService := &MockService{
		RefreshFunc: func(token string) (string, error) {
			return "", fmt.Errorf("Error to generate new token")
		},
	}

	userController := user.NewUserController(mockService)

	req := httptest.NewRequest("POST", "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  "X-refresh-token",
		Value: "valid-refresh-token",
	})

	rec := httptest.NewRecorder()

	userController.Refresh(rec, req)

	resp := rec.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", resp.StatusCode)
	}
}
