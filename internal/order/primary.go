package order

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Primary struct {
	client *pgxpool.Pool
}

func NewPrimary(ctx context.Context, client *pgxpool.Pool) (*Primary, error) {
	p := &Primary{client: client}
	if err := p.setup(ctx); err != nil {
		err = fmt.Errorf("p.setup: %w", err)
		return nil, err
	}
	return p, nil
}

func (c *Primary) setup(ctx context.Context) error {
	return nil
}

func (c *Primary) create(ctx context.Context, user *Order) error {
	log := otx.Start(ctx)
	defer log.End()
	return nil
}
