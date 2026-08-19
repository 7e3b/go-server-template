package redis

import (
	"context"

	"github.com/go-redis/redis"
)

func New(ctx context.Context) (*redis.Client, error) {
	return &redis.Client{}, nil
}
