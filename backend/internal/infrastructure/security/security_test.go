package security

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBcryptHasher(t *testing.T) {
	hasher := NewBcryptHasher(bcrypt.MinCost)

	hash1, err := hasher.Hash("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("unexpected hash error: %v", err)
	}
	hash2, err := hasher.Hash("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("unexpected second hash error: %v", err)
	}

	if hash1 == hash2 {
		t.Fatal("expected distinct salts for identical passwords")
	}
	if !hasher.Verify(hash1, "correct-horse-battery-staple") {
		t.Fatal("expected verification to succeed for matching password")
	}
	if hasher.Verify(hash1, "wrong-password") {
		t.Fatal("expected verification to fail for wrong password")
	}
	if hasher.Verify(hash1, "") {
		t.Fatal("expected verification to fail for empty password")
	}
	if hasher.Verify("", "correct-horse-battery-staple") {
		t.Fatal("expected verification to fail for empty hash")
	}
	if _, err := hasher.Hash(""); err == nil {
		t.Fatal("expected error when hashing empty password")
	}
}

func TestBcryptHasherDefaultCostFallback(t *testing.T) {
	hasher := NewBcryptHasher(0)
	if hasher.cost != bcrypt.DefaultCost {
		t.Fatalf("expected default cost %d, got %d", bcrypt.DefaultCost, hasher.cost)
	}
}

func TestTokenGeneratorSessionTokenAndHash(t *testing.T) {
	gen := NewTokenGenerator()

	token1, err := gen.GenerateSessionToken()
	if err != nil {
		t.Fatalf("unexpected token error: %v", err)
	}
	token2, err := gen.GenerateSessionToken()
	if err != nil {
		t.Fatalf("unexpected second token error: %v", err)
	}
	if token1 == token2 {
		t.Fatal("expected unique session tokens")
	}

	decoded, err := base64.RawURLEncoding.DecodeString(token1)
	if err != nil {
		t.Fatalf("expected valid raw URL base64 token: %v", err)
	}
	if len(decoded) < MinRandomBytes {
		t.Fatalf("expected at least %d random bytes (128 bits), got %d", MinRandomBytes, len(decoded))
	}

	hash1 := gen.HashToken(token1)
	hash1Repeat := gen.HashToken(token1)
	hash2 := gen.HashToken(token2)

	if len(hash1) != 64 {
		t.Fatalf("expected 64-char SHA-256 hex hash, got %d", len(hash1))
	}
	if _, err := hex.DecodeString(hash1); err != nil {
		t.Fatalf("expected valid hex hash: %v", err)
	}
	if hash1 != hash1Repeat {
		t.Fatal("expected deterministic token hash")
	}
	if hash1 == hash2 {
		t.Fatal("expected distinct hashes for distinct tokens")
	}
}

func TestTokenGeneratorObjectKeyAndMinimumEntropy(t *testing.T) {
	gen := NewTokenGeneratorWithSizes(4, 4)

	tok, err := gen.GenerateSessionToken()
	if err != nil {
		t.Fatalf("unexpected token error: %v", err)
	}
	rawTok, err := base64.RawURLEncoding.DecodeString(tok)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if len(rawTok) < MinRandomBytes {
		t.Fatalf("expected clamped minimum %d bytes, got %d", MinRandomBytes, len(rawTok))
	}

	key1, err := gen.GenerateObjectKey("/blobs/")
	if err != nil {
		t.Fatalf("unexpected object key error: %v", err)
	}
	key2, err := gen.GenerateObjectKey("blobs")
	if err != nil {
		t.Fatalf("unexpected second object key error: %v", err)
	}
	if key1 == key2 {
		t.Fatal("expected unique object keys")
	}
	if !strings.HasPrefix(key1, "blobs/") {
		t.Fatalf("expected blobs/ prefix, got %q", key1)
	}
	hexPart := strings.TrimPrefix(key1, "blobs/")
	rawKey, err := hex.DecodeString(hexPart)
	if err != nil {
		t.Fatalf("expected valid hex key suffix: %v", err)
	}
	if len(rawKey) < MinRandomBytes {
		t.Fatalf("expected at least %d random bytes in object key, got %d", MinRandomBytes, len(rawKey))
	}

	noPrefix, err := gen.GenerateObjectKey("")
	if err != nil {
		t.Fatalf("unexpected object key without prefix error: %v", err)
	}
	if strings.Contains(noPrefix, "/") {
		t.Fatalf("expected no slash without prefix, got %q", noPrefix)
	}
}
