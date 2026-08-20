package stream

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
)

type broker interface {
	publish(context.Context, string) error
	subscribe(context.Context) (<-chan string, error)
}

type Repository struct {
	broker broker
}

func NewRepository(broker broker) *Repository {
	return &Repository{broker: broker}
}

func (r *Repository) Publish(ctx context.Context, id string) error {
	log := otx.Start(ctx)
	defer log.End()
	err := r.broker.publish(log.Ctx(), id)
	if err != nil {
		err = fmt.Errorf("r.broker.publish: %w", err)
		log.Error(err)
		return err
	}
	return nil
}

func (r *Repository) Subscribe(ctx context.Context) (<-chan string, error) {
	log := otx.Start(ctx)
	defer log.End()
	ch, err := r.broker.subscribe(log.Ctx())
	if err != nil {
		err = fmt.Errorf("r.broker.subscribe: %w", err)
		log.Error(err)
		return nil, err
	}
	return ch, nil
}
