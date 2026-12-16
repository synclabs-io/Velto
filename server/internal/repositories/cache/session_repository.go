package cache_repository

import (
	"context"
	"fmt"
	"time"

	"github.com/synclabs-io/Velto/internal/cache"
	"github.com/synclabs-io/Velto/internal/domain/entities"
)

type SessionRepository struct {
	client     *cache.RedisClient
	sessionTTL time.Duration
}

func NewSessionRepository(client *cache.RedisClient, sessionTTL time.Duration) *SessionRepository {
	return &SessionRepository{client: client, sessionTTL: sessionTTL}
}

func (r *SessionRepository) Save(ctx context.Context, session *entities.Session) error {
	key := fmt.Sprintf("session:%s", session.Token().HashRawToken())
	userKey := fmt.Sprintf("user:%s:sessions", session.UserID().String())

	sessionJSON, err := session.Serialize()
	if err != nil {
		return err
	}

	pipe := r.client.Unwrap().TxPipeline()

	pipe.Set(ctx, key, sessionJSON, r.sessionTTL)
	pipe.SAdd(ctx, userKey, key)
	pipe.Expire(ctx, userKey, r.sessionTTL)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("session pipe exec: %w", err)
	}

	return nil
}
