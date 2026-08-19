package stream

import (
	"github.com/nats-io/nats.go/jetstream"
)

type Broker struct {
	client jetstream.JetStream
}

func NewBroker(client jetstream.JetStream) *Broker {
	return &Broker{client: client}
}
