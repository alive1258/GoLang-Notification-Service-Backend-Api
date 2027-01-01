package redis

import (
	"context"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

type DistributedLock struct{ c *goredis.Client }

func NewDistributedLock(c *goredis.Client) *DistributedLock { return &DistributedLock{c: c} }

func (l *DistributedLock) Acquire(ctx context.Context, key string, ttl time.Duration) (string, bool, error) {
	token := uuid.NewString()
	ok, err := l.c.SetNX(ctx, "lock:"+key, token, ttl).Result()
	if err != nil {
		return "", false, err
	}
	return token, ok, nil
}

var releaseScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
else
  return 0
end
`

func (l *DistributedLock) Release(ctx context.Context, key, token string) error {
	_, err := l.c.Eval(ctx, releaseScript, []string{"lock:" + key}, token).Result()
	return err
}