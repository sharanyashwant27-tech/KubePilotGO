package utils

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Cache struct {
	client  *redis.Client
	enabled bool
}

func NewCache(redisURL string, log *zap.Logger) *Cache {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Warn("invalid redis url, cache disabled", zap.Error(err))
		return &Cache{}
	}
	client := redis.NewClient(options)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Warn("redis unavailable, cache disabled", zap.Error(err))
		return &Cache{}
	}
	log.Info("redis cache connected")
	return &Cache{client: client, enabled: true}
}

func (c *Cache) Enabled() bool { return c != nil && c.enabled }

func (c *Cache) Get(ctx context.Context, key string) (string, bool) {
	if !c.Enabled() {
		return "", false
	}
	value, err := c.client.Get(ctx, key).Result()
	return value, err == nil
}

func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) {
	if c.Enabled() {
		_ = c.client.Set(ctx, key, value, ttl).Err()
	}
}
