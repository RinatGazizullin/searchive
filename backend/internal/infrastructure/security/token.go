package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	MinRandomBytes          = 16
	DefaultSessionTokenSize = 32
	DefaultObjectKeySize    = 24
)

type TokenGenerator struct {
	sessionBytes   int
	objectKeyBytes int
}

func NewTokenGenerator() *TokenGenerator {
	return &TokenGenerator{
		sessionBytes:   DefaultSessionTokenSize,
		objectKeyBytes: DefaultObjectKeySize,
	}
}

func NewTokenGeneratorWithSizes(sessionBytes, objectKeyBytes int) *TokenGenerator {
	if sessionBytes < MinRandomBytes {
		sessionBytes = MinRandomBytes
	}
	if objectKeyBytes < MinRandomBytes {
		objectKeyBytes = MinRandomBytes
	}
	return &TokenGenerator{
		sessionBytes:   sessionBytes,
		objectKeyBytes: objectKeyBytes,
	}
}

func (g *TokenGenerator) GenerateSessionToken() (string, error) {
	buf := make([]byte, g.sessionBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (g *TokenGenerator) HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (g *TokenGenerator) GenerateObjectKey(prefix string) (string, error) {
	buf := make([]byte, g.objectKeyBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate object key: %w", err)
	}
	key := hex.EncodeToString(buf)
	cleaned := strings.Trim(strings.TrimSpace(prefix), "/")
	if cleaned == "" {
		return key, nil
	}
	return cleaned + "/" + key, nil
}
