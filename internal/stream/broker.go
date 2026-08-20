package stream

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
	"github.com/nats-io/nats.go/jetstream"
)

type Broker struct {
	client jetstream.JetStream
}

func NewBroker(ctx context.Context, client jetstream.JetStream) (*Broker, error) {
	b := &Broker{client: client}
	if err := b.setup(ctx); err != nil {
		err = fmt.Errorf("b.setup: %w", err)
		return nil, err
	}
	return b, nil
}

func (b *Broker) setup(ctx context.Context) error {
	return nil
}

func (b *Broker) publish(ctx context.Context, id string) error {
	log := otx.Start(ctx)
	defer log.End()
	return nil
}

func (b *Broker) subscribe(ctx context.Context) (<-chan string, error) {
	log := otx.Start(ctx)
	defer log.End()
	return nil, nil
}
