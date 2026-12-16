package value_objects

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

const (
	MaxLenUsername = 32
	MinLenUsername = 3
)

var (
	ErrUsernameTooLong           = fmt.Errorf("имя пользователя должно содержать не больше %d символов", MaxLenUsername)
	ErrUsernameTooShort          = fmt.Errorf("имя пользователя должно содержать не меньше %d символов", MinLenUsername)
	ErrUsernameIsRequired        = errors.New("имя пользователя не может быть пустым")
	ErrUsernameInvalidCharacters = errors.New("имя пользователя может содержать только латинские буквы, цифры и нижнее подчёркивание")
)

type Username struct {
	value string
}

func NewUsername(value string) (Username, error) {
	if err := validateUsername(value); err != nil {
		return Username{}, err
	}

	return Username{
		value: value,
	}, nil
}

func validateUsername(value string) error {
	if value == "" {
		return ErrUsernameIsRequired
	}
	if !usernamePattern.MatchString(value) {
		return ErrUsernameInvalidCharacters
	}
	if utf8.RuneCountInString(value) > MaxLenUsername {
		return ErrUsernameTooLong
	}
	if utf8.RuneCountInString(value) < MinLenUsername {
		return ErrUsernameTooShort
	}

	return nil
}

func (u Username) String() string {
	return u.value
}
