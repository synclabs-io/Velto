package value_objects

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

const MaxLenUserAgent = 1024

type UserAgent struct {
	value string
}

func NewUserAgent(value string) (UserAgent, error) {
	if len(value) > MaxLenUserAgent {
		return UserAgent{}, fmt.Errorf(
			"User-Agent должен занимать не больше %d байт",
			MaxLenUserAgent,
		)
	}

	if !utf8.ValidString(value) {
		return UserAgent{}, errors.New("User-Agent содержит некорректную строку UTF-8")
	}

	return UserAgent{value: value}, nil
}

func (ua UserAgent) String() string {
	return ua.value
}
