package entity_params

import (
	"time"

	"github.com/google/uuid"
)

type SaveSessionParams struct {
	UserID    uuid.UUID
	IP        string
	UserAgent string
}

type SessionParams struct {
	UserID    uuid.UUID `json:"user_id"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}
