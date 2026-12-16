package services

import (
	"context"
	"log/slog"

	"github.com/synclabs-io/Velto/internal/application/commands"
	mappers_service "github.com/synclabs-io/Velto/internal/application/mappers"
	"github.com/synclabs-io/Velto/internal/domain/entities"
	entity_params "github.com/synclabs-io/Velto/internal/domain/entities/params"
	"github.com/synclabs-io/Velto/internal/domain/interfaces"
)

type ISessionRepository interface {
	Save(ctx context.Context, session *entities.Session) error
}

type IUsersRepository interface {
	CreateUser(ctx context.Context, user *entities.User) error
}

type UsersService struct {
	userRepo    IUsersRepository
	sessionRepo ISessionRepository
	hasher      interfaces.PasswordHasher
	logger      *slog.Logger
}

func NewUsersService(
	userRepo IUsersRepository,
	sessionRepo ISessionRepository,
	hasher interfaces.PasswordHasher,
	logger *slog.Logger,
) *UsersService {
	return &UsersService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		hasher:      hasher,
		logger:      logger,
	}
}

func (s *UsersService) CreateUser(ctx context.Context, cmd *commands.CreateUserCommand) (*commands.CreateUserReturnCommand, error) {
	user, err := entities.NewUser(&entity_params.UserParams{
		Username: cmd.Username,
		Password: cmd.Password,
		Hasher:   s.hasher,
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "entity new user",
			slog.String("error", err.Error()),
			slog.String("username", cmd.Username),
		)
		return nil, err
	}

	session, err := entities.NewSession(&entity_params.SaveSessionParams{
		UserID:    user.ID().UUID(),
		IP:        cmd.IP,
		UserAgent: cmd.UserAgent,
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "entity new session",
			slog.String("error", err.Error()),
			slog.String("user_id", user.ID().String()),
			slog.String("username", user.Username().String()),
		)
		return nil, err
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		slog.ErrorContext(ctx, "repo create user",
			slog.String("error", err.Error()),
			slog.String("user_id", user.ID().String()),
			slog.String("username", user.Username().String()),
		)
		return nil, err
	}

	if err := s.sessionRepo.Save(ctx, session); err != nil {
		slog.ErrorContext(ctx, "session save",
			slog.String("error", err.Error()),
			slog.String("user_id", user.ID().String()),
			slog.String("username", user.Username().String()),
		)
		return nil, err
	}

	return &commands.CreateUserReturnCommand{
		Success: true,
		Session: session.Token().String(),
		User:    mappers_service.MapUserEntityToUserResult(user),
	}, nil
}
