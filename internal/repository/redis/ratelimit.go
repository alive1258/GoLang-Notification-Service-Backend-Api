package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type RateLimiter struct{ c *goredis.Client }

func NewRateLimiter(c *goredis.Client) *RateLimiter { return &RateLimiter{c: c} }

func (r *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	now := time.Now().UnixNano()
	redisKey := "rl:" + key
	pipe := r.c.TxPipeline()
	pipe.ZRemRangeByScore(ctx, redisKey, "0", time.Now().Add(-window).Format("20060102150405"))
	pipe.ZAdd(ctx, redisKey, goredis.Z{Score: float64(now), Member: now})
	pipe.Expire(ctx, redisKey, window)
	pipe.ZCard(ctx, redisKey)
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}
	count := cmds[3].(*goredis.IntCmd).Val()
	return count <= int64(limit), nil
}