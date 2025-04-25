package passwordhash_test

import (
	"testing"

	passwordhash "github.com/not-empty/grit-bff/util/password_hash"
)

func TestHashPassword_Success(t *testing.T) {
	password := "my-secret-password"
	hash, err := passwordhash.HashPassword(password)

	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}

	if hash == "" {
		t.Errorf("expected non-empty hash")
	}

	if hash == password {
		t.Errorf("expected hash to be different from the password")
	}
}

func TestCheckPasswordHash_Valid(t *testing.T) {
	password := "test123"
	hash, err := passwordhash.HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	if !passwordhash.CheckPasswordHash(password, hash) {
		t.Errorf("expected password to match the hash")
	}
}

func TestCheckPasswordHash_Invalid(t *testing.T) {
	password := "test123"
	wrongPassword := "wrongpass"
	hash, err := passwordhash.HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	if passwordhash.CheckPasswordHash(wrongPassword, hash) {
		t.Errorf("expected password NOT to match the hash")
	}
}
