package entity_params

import (
	"time"

	"github.com/google/uuid"
	"github.com/synclabs-io/Velto/internal/domain/interfaces"
)

type UserParams struct {
	Username string
	Password string
	Hasher   interfaces.PasswordHasher
}

type RestoreUserParams struct {
	ID        uuid.UUID
	Username  string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
	Hasher    interfaces.PasswordHasher
}
