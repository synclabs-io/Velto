package domain_errors

import "errors"

var (
	ErrUserAlreadyExists = errors.New("имя пользователя уже занято")
)
