package mappers_errors

import (
	"errors"
	"net/http"

	domain_errors "github.com/synclabs-io/Velto/internal/domain/errors"
	vo "github.com/synclabs-io/Velto/internal/domain/value_objects"
)

type ErrorsResponse struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type errorRules struct {
	target error
	status int
	code   string
	field  string
}

var registrationErrorRules = []errorRules{
	{
		target: domain_errors.ErrUserAlreadyExists,
		status: http.StatusConflict,
		code:   "username_taken",
		field:  "username",
	},
	{vo.ErrUsernameIsRequired, http.StatusBadRequest, "username_required", "username"},
	{vo.ErrUsernameTooShort, http.StatusBadRequest, "username_too_short", "username"},
	{vo.ErrUsernameTooLong, http.StatusBadRequest, "username_too_long", "username"},
	{vo.ErrUsernameInvalidCharacters, http.StatusBadRequest, "username_invalid_characters", "username"},
	{vo.ErrPasswordRequired, http.StatusBadRequest, "password_required", "password"},
	{vo.ErrPasswordTooShort, http.StatusBadRequest, "password_too_short", "password"},
	{vo.ErrPasswordTooLong, http.StatusBadRequest, "password_too_long", "password"},
	{vo.ErrPasswordInvalidUTF8, http.StatusBadRequest, "password_invalid_encoding", "password"},
}

func MapRegistrationError(err error) ErrorsResponse {
	for _, rule := range registrationErrorRules {
		if errors.Is(err, rule.target) {
			return ErrorsResponse{
				Status:  rule.status,
				Code:    rule.code,
				Message: rule.target.Error(),
				Field:   rule.field,
			}
		}
	}

	return ErrorsResponse{
		Status:  http.StatusInternalServerError,
		Code:    "internal_error",
		Message: "не удалось выполнить запрос",
	}
}
