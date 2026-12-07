package outbound

import "context"

type EventPublisher interface {
	Publish(ctx context.Context, topic string, key []byte, payload []byte) error
}
