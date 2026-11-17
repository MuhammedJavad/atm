package outbox

import (
	"context"
)

// Outbox persists messages in the caller's unit of work. Receive must be called
// inside a transaction, retained until processing and Commit finish.
// Failed messages are eligible for retry after a delay.
type Outbox interface {
	Receive(ctx context.Context, source, key string, limit uint16) ([]Message, error)
	Commit(ctx context.Context, msg Message, err error) error
	Save(ctx context.Context, msg Message) error
}
