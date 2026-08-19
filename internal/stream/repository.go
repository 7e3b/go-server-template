package stream

import "context"

type broker interface {}

type Repository struct {
	broker broker
}

func NewRepository(ctx context.Context, broker broker) *Repository {
	return &Repository{
		broker: broker,
	}
}