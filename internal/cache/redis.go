package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrCacheMiss = errors.New("cache miss")
)

type Cache interface {
	GetShortCode(ctx context.Context, originalURL string) (string, error)
	GetOriginalURL(ctx context.Context, shortCode string) (string, error)
	Set(ctx context.Context, shortCode, originalURL string) error
}

type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisCache(client *redis.Client, ttl time.Duration) *RedisCache {
	return &RedisCache{
		client: client,
		ttl:    ttl,
	}
}

func (c *RedisCache) GetShortCode(ctx context.Context, originalURL string) (string, error) {
	key := "url:" + originalURL
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrCacheMiss
		}
		return "", err
	}
	return val, nil
}

func (c *RedisCache) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	key := "code:" + shortCode
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrCacheMiss
		}
		return "", err
	}
	return val, nil
}

func (c *RedisCache) Set(ctx context.Context, shortCode, originalURL string) error {
	pipe := c.client.Pipeline()
	
	pipe.Set(ctx, "code:"+shortCode, originalURL, c.ttl)
	pipe.Set(ctx, "url:"+originalURL, shortCode, c.ttl)
	
	_, err := pipe.Exec(ctx)
	return err
}
