package commands

import (
	"github.com/synclabs-io/Velto/internal/application/commons"
)

type CreateUserCommand struct {
	Username  string
	Password  string
	IP        string
	UserAgent string
}

type CreateUserReturnCommand struct {
	Success bool                `json:"success"`
	Session string              `json:"session"`
	User    *commons.UserResult `json:"user"`
}
