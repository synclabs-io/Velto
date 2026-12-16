package entities

import (
	"encoding/json"
	"fmt"
	"time"

	entity_params "github.com/synclabs-io/Velto/internal/domain/entities/params"
	"github.com/synclabs-io/Velto/internal/domain/value_objects"
)

type Session struct {
	userID    value_objects.IDv7
	token     value_objects.Token
	ip        value_objects.IPAddress
	userAgent value_objects.UserAgent
	createdAt time.Time
}

func NewSession(params *entity_params.SaveSessionParams) (*Session, error) {
	userID, err := value_objects.RestoreIDv7(params.UserID)
	if err != nil {
		return nil, err
	}

	token, err := value_objects.GenerateRawToken(32)
	if err != nil {
		return nil, err
	}

	ip, err := value_objects.NewIPAddress(params.IP)
	if err != nil {
		return nil, err
	}

	userAgent, err := value_objects.NewUserAgent(params.UserAgent)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	return &Session{
		userID:    userID,
		token:     token,
		ip:        ip,
		userAgent: userAgent,
		createdAt: now,
	}, nil
}

func (s *Session) Serialize() ([]byte, error) {
	sessionJSON, err := json.Marshal(entity_params.SessionParams{
		UserID: s.userID.UUID(),
		IP: s.ip.String(),
		UserAgent: s.userAgent.String(),
		CreatedAt: s.createdAt.UTC(),
	})
	if err != nil {
		return nil, fmt.Errorf("session json marshal: %w", err)
	}

	return sessionJSON, nil
}

func (s *Session) UserID() value_objects.IDv7         { return s.userID }
func (s *Session) Token() value_objects.Token         { return s.token }
func (s *Session) IP() value_objects.IPAddress        { return s.ip }
func (s *Session) UserAgent() value_objects.UserAgent { return s.userAgent }
func (s *Session) CreatedAt() time.Time               { return s.createdAt }
