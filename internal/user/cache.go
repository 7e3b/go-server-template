package user

import (
	"context"

	"github.com/go-redis/redis"
)

type Cache struct {
	client *redis.Client
}

func NewCache(ctx context.Context, client *redis.Client) *Cache {
	return &Cache{client: client}
}

func (c *Cache) setup(ctx context.Context) error {
	return nil
}
