package value_objects

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Token struct {
	value string
}

func GenerateRawToken(lengthBytes int32) (Token, error) {
	b := make([]byte, lengthBytes)
	if _, err := rand.Read(b); err != nil {
		return Token{}, fmt.Errorf("rand read: %w", err)
	}

	return Token{
		value: hex.EncodeToString(b),
	}, nil
}

func (t Token) HashRawToken() string {
	hash := sha256.Sum256([]byte(t.value))
	return hex.EncodeToString(hash[:])
}

func (t Token) String() string {
	return t.value
}
