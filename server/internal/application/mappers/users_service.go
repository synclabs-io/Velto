package mappers_service

import (
	"github.com/synclabs-io/Velto/internal/application/commons"
	"github.com/synclabs-io/Velto/internal/domain/entities"
)

func MapUserEntityToUserResult(user *entities.User) *commons.UserResult {
	return &commons.UserResult{
		ID:        user.ID().UUID(),
		Username:  user.Username().String(),
		CreatedAt: user.CreatedAt(),
		UpdatedAt: user.UpdatedAt(),
	}
}
