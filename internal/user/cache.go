package user

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
	"github.com/go-redis/redis"
)

type Cache struct {
	client *redis.Client
}

func NewCache(ctx context.Context, client *redis.Client) (*Cache, error) {
	c := &Cache{client: client}
	if err := c.setup(ctx); err != nil {
		err = fmt.Errorf("c.setup: %w", err)
		return nil, err
	}
	return c, nil
}

func (c *Cache) setup(ctx context.Context) error {
	return nil
}

func (c *Cache) get(ctx context.Context, id string) (*User, error) {
	log := otx.Start(ctx)
	defer log.End()
	return nil, nil
}

func (c *Cache) set(ctx context.Context, user *User) error {
	log := otx.Start(ctx)
	defer log.End()
	return nil
}
