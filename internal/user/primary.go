package user

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Primary struct {
	client *pgxpool.Pool
}

func NewPrimary(ctx context.Context, client *pgxpool.Pool) (*Primary, error) {
	p := &Primary{client: client}
	if err := p.setup(ctx); err != nil {
		err = fmt.Errorf("setup: %w", err)
		return nil, err
	}
	return p, nil
}

func (c *Primary) setup(ctx context.Context) error {
	return nil
}

func (c *Primary) create(ctx context.Context, user *User) error {
	return nil
}

func (c *Primary) update(ctx context.Context, user *User) error {
	return nil
}

func (c *Primary) delete(ctx context.Context, id string) error {
	return nil
}

func (c *Primary) readById(ctx context.Context, id string) (*User, error) {
	return nil, nil
}

func (c *Primary) readByUsername(ctx context.Context, id string) (*User, error) {
	return nil, nil
}
