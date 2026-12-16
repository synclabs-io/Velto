package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/synclabs-io/Velto/internal/database/generated"
	"github.com/synclabs-io/Velto/internal/domain/entities"
	domain_errors "github.com/synclabs-io/Velto/internal/domain/errors"
)

type UsersRepository struct {
	q *db.Queries
}

func NewUsersRepository(pool *pgxpool.Pool) *UsersRepository {
	return &UsersRepository{q: db.New(pool)}
}

func (r *UsersRepository) CreateUser(ctx context.Context, user *entities.User) error {
	if err := r.q.CreateUser(ctx, db.CreateUserParams{
		ID:       user.ID().UUID(),
		Username: user.Username().String(),
		Password: user.Password().String(),
	}); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return domain_errors.ErrUserAlreadyExists
		}
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}
