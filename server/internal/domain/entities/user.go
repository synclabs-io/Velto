package entities

import (
	"time"

	entity_params "github.com/synclabs-io/Velto/internal/domain/entities/params"
	"github.com/synclabs-io/Velto/internal/domain/value_objects"
)

type User struct {
	id        value_objects.IDv7
	username  value_objects.Username
	password  value_objects.PasswordHash
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(params *entity_params.UserParams) (*User, error) {
	id := value_objects.GenerateIDv7()

	username, err := value_objects.NewUsername(params.Username)
	if err != nil {
		return nil, err
	}

	password, err := value_objects.NewPasswordHash(params.Password, params.Hasher)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	return &User{
		id:        id,
		username:  username,
		password:  password,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func RestoreUser(params *entity_params.RestoreUserParams) (*User, error) {
	restoredID, err := value_objects.RestoreIDv7(params.ID)
	if err != nil {
		return nil, err
	}

	restoredPassword, err := value_objects.RestorePassword(params.Password, params.Hasher)
	if err != nil {
		return nil, err
	}

	username, err := value_objects.NewUsername(params.Username)
	if err != nil {
		return nil, err
	}

	return &User{
		id:        restoredID,
		username:  username,
		password:  restoredPassword,
		createdAt: params.CreatedAt,
		updatedAt: params.UpdatedAt,
	}, nil
}

func (u *User) ID() value_objects.IDv7               { return u.id }
func (u *User) Username() value_objects.Username     { return u.username }
func (u *User) Password() value_objects.PasswordHash { return u.password }
func (u *User) CreatedAt() time.Time                 { return u.createdAt }
func (u *User) UpdatedAt() time.Time                 { return u.updatedAt }
