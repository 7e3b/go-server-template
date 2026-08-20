package order

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
)

type primary interface {
	create(context.Context, *Order) error
}

type Repository struct {
	primary primary
}

func NewRepository(primary primary) *Repository {
	return &Repository{primary: primary}
}

func (r *Repository) create(ctx context.Context, order *Order) error {
	log := otx.Start(ctx)
	defer log.End()
	if err := r.primary.create(ctx, order); err != nil {
		err = fmt.Errorf("r.primary.create: %w", err)
		log.Error(err)
		return err
	}
	return nil
}
