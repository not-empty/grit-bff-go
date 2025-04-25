package authjwt_test

import (
	"strings"
	"testing"
	"time"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

func TestNewDefaultJwtManager_Success(t *testing.T) {
	t.Setenv("JWT_SECRET", "my-secret")

	manager, err := authjwt.NewDefaultJwtManager()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if manager == nil {
		t.Fatal("expected manager instance, got nil")
	}
}

func TestNewDefaultJwtManager_MissingEnv(t *testing.T) {
	// Remove a variável de ambiente se estiver presente
	t.Setenv("JWT_SECRET", "")

	manager, err := authjwt.NewDefaultJwtManager()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET is not set") {
		t.Fatalf("expected JWT_SECRET error, got: %v", err)
	}

	if manager != nil {
		t.Error("expected nil manager when secret is missing")
	}
}

func TestGetJwtManager_NotSet(t *testing.T) {
	authjwt.JwtInstance = nil
	_, err := authjwt.GetJwtManager()
	if err == nil || !strings.Contains(err.Error(), "not setted") {
		t.Fatalf("expected JWT not set error, got: %v", err)
	}
}

func TestGetJwtManager_Set(t *testing.T) {
	mock := &MockJwtManager{}
	authjwt.SetJwtManager(mock)
	instance, err := authjwt.GetJwtManager()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if instance != mock {
		t.Errorf("expected instance to equal mock")
	}
}

func TestGenerateAndValidateToken_Success(t *testing.T) {
	manager := &authjwt.DefaultJwtManager{Secret: "testsecret"}
	token, err := manager.GenerateToken("user123", 15*time.Minute, true)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	sub, min, err := manager.ValidateToken(token, true)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if sub != "user123" {
		t.Errorf("expected subject to be user123, got %s", sub)
	}
	if min <= 0 {
		t.Errorf("expected minutes left > 0, got %d", min)
	}
}

func TestValidateToken_Expired(t *testing.T) {
	manager := &authjwt.DefaultJwtManager{Secret: "testsecret"}
	token, err := manager.GenerateToken("user123", -1*time.Minute, true)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	_, _, err = manager.ValidateToken(token, true)

	if err == nil || !strings.Contains(err.Error(), "token is expired") {
		t.Fatalf("expected token expired error, got: %v", err)
	}
}

func TestValidateToken_WrongType(t *testing.T) {
	manager := &authjwt.DefaultJwtManager{Secret: "testsecret"}
	token, err := manager.GenerateToken("user123", 15*time.Minute, false)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	_, _, err = manager.ValidateToken(token, true)
	if err == nil || !strings.Contains(err.Error(), "token type mismatch") {
		t.Fatalf("expected token type mismatch error, got: %v", err)
	}
}

func TestValidateToken_InvalidSigningMethod(t *testing.T) {
	manager := &authjwt.DefaultJwtManager{Secret: "testsecret"}

	// Token inválido com header `alg: none` (não suportado)
	// Simula um token forjado manualmente
	token := "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ1c2VyMTIzIn0." // alg: none, sem assinatura

	_, _, err := manager.ValidateToken(token, true)

	if err == nil || !strings.Contains(err.Error(), "invalid signing method") {
		t.Fatalf("expected invalid signing method error, got: %v", err)
	}
}

// MockJwtManager for GetJwtManager test
type MockJwtManager struct{}

func (m *MockJwtManager) GenerateToken(userID string, expiresIn time.Duration, isRefreshToken bool) (string, error) {
	return "mocktoken", nil
}

func (m *MockJwtManager) ValidateToken(token string, isRefreshToken bool) (string, int64, error) {
	return "mockuser", 10, nil
}
