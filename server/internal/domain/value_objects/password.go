package value_objects

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/synclabs-io/Velto/internal/domain/interfaces"
)

const (
	MinLenPassword = 15
	MaxLenPassword = 128
)

var (
	ErrPasswordRequired = errors.New(
		"пароль не может быть пустым",
	)
	ErrPasswordTooShort = fmt.Errorf(
		"пароль должен содержать не меньше %d символов",
		MinLenPassword,
	)
	ErrPasswordTooLong = fmt.Errorf(
		"пароль должен содержать не больше %d символов",
		MaxLenPassword,
	)
	ErrPasswordInvalidUTF8 = errors.New(
		"пароль должен быть корректной строкой UTF-8",
	)
)

type PasswordHash struct {
	value  string
	hasher interfaces.PasswordHasher
}

func NewPasswordHash(plain string, hasher interfaces.PasswordHasher) (PasswordHash, error) {
	if err := validatePassword(plain); err != nil {
		return PasswordHash{}, err
	}

	hashPassword, err := hasher.Hash(plain)
	if err != nil {
		return PasswordHash{}, err
	}

	return PasswordHash{
		value:  hashPassword,
		hasher: hasher,
	}, nil
}

func validatePassword(value string) error {
	if value == "" {
		return ErrPasswordRequired
	}
	if utf8.RuneCountInString(value) > MaxLenPassword {
		return ErrPasswordTooLong
	}
	if utf8.RuneCountInString(value) < MinLenPassword {
		return ErrPasswordTooShort
	}
	if !utf8.ValidString(value) {
		return ErrPasswordInvalidUTF8
	}

	return nil
}

func RestorePassword(passwordHash string, hasher interfaces.PasswordHasher) (PasswordHash, error) {
	if err := hasher.Decode(passwordHash); err != nil {
		return PasswordHash{}, err
	}

	return PasswordHash{
		value: passwordHash,
		hasher: hasher,
	}, nil
}

func (p PasswordHash) String() string {
	return p.value
}
