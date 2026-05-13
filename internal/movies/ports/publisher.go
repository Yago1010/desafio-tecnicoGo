package ports

import "context"

// EventPublisher emits domain events after successful writes (CQRS command side).
type EventPublisher interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
	Close() error
}
