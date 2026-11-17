package ddd

import (
	"time"

	"github.com/google/uuid"
)

type (
	Metadata map[string]interface{}
	event    struct {
		id         string
		key        string
		payload    interface{}
		metadata   Metadata
		occurredAt time.Time
	}
	Event interface {
		ID() string
		Key() string
		Payload() interface{}
		Metadata() Metadata
		OccurredAt() time.Time
	}
)

func newEvent(key string, payload interface{}, metadata Metadata) event {
	return event{
		id:         uuid.NewString(),
		key:        key,
		payload:    payload,
		metadata:   metadata,
		occurredAt: time.Now().UTC(),
	}
}

func (e event) ID() string            { return e.id }
func (e event) Key() string           { return e.key }
func (e event) Payload() interface{}  { return e.payload }
func (e event) Metadata() Metadata    { return e.metadata }
func (e event) OccurredAt() time.Time { return e.occurredAt }
