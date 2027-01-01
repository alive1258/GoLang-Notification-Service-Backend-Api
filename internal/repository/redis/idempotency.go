package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

var ErrDuplicate = errors.New("duplicate request")

type IdempotencyStore struct{ c *goredis.Client }

func NewIdempotencyStore(c *goredis.Client) *IdempotencyStore { return &IdempotencyStore{c: c} }

// SetNX returns ErrDuplicate if key already exists.
func (s *IdempotencyStore) SetNX(ctx context.Context, key string, ttl time.Duration) error {
	ok, err := s.c.SetNX(ctx, "idem:"+key, "1", ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return ErrDuplicate
	}
	return nil
}