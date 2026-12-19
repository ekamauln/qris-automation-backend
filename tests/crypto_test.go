package tests

import (
	"testing"

	"qris-automation-backend/internal/platform/crypto"
)

func TestArgon2PasswordHashing(t *testing.T) {
	rawPass := "MySecretPassword123!"

	hash, err := crypto.HashPassword(rawPass)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	valid, err := crypto.CheckPasswordHash(rawPass, hash)
	if err != nil {
		t.Fatalf("error checking password hash: %v", err)
	}
	if !valid {
		t.Fatalf("password should match hash")
	}

	wrongValid, _ := crypto.CheckPasswordHash("WrongPassword", hash)
	if wrongValid {
		t.Fatalf("wrong password should not match hash")
	}
}

func TestHMACSHA256(t *testing.T) {
	secret := "test-secret-key"
	payload := `{"invoice_id":"123","status":"PAID"}`

	sig := crypto.ComputeHMACSHA256(payload, secret)
	if sig == "" {
		t.Fatalf("expected non-empty HMAC signature")
	}

	if !crypto.VerifyHMACSHA256(payload, sig, secret) {
		t.Fatalf("HMAC signature verification failed")
	}

	if crypto.VerifyHMACSHA256(payload, "invalid_signature", secret) {
		t.Fatalf("invalid HMAC signature should fail")
	}
}

func TestSHA256Hex(t *testing.T) {
	key := "csk_live_12345678"
	hash := crypto.SHA256Hex(key)
	if len(hash) != 64 {
		t.Fatalf("expected 64 character hex sha256, got len %d", len(hash))
	}
}
