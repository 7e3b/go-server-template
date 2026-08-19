package user

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Primary struct {
	client *pgxpool.Pool
}

func NewPrimary(ctx context.Context, client *pgxpool.Pool) *Primary {
	return &Primary{client: client}
}

func (c *Primary) setup(ctx context.Context) error {
	return nil
}
