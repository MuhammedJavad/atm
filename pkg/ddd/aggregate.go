package ddd

import "context"

const (
	AggregateNameKey    = "aggregate-name"
	AggregateIDKey      = "aggregate-id"
	AggregateVersionKey = "aggregate-version"
)

type (
	aggregate struct {
		id     uint64
		name   string
		user   string
		events []Event
	}
	Aggregate interface {
		Equals(other aggregate) bool
		ID() uint64
		Name() string
		User() string
		Events() []Event
		ClearEvents()
		AddEvent(name string, payload interface{})
	}
)

func NewAggregate(id uint64, user, name string) *aggregate {
	return &aggregate{
		id:     id,
		name:   name,
		user:   user,
		events: make([]Event, 0),
	}
}

func (a aggregate) Equals(other aggregate) bool { return a.id == other.id }
func (a aggregate) ID() uint64                  { return a.id }
func (a aggregate) Name() string                { return a.name }
func (a aggregate) User() string                { return a.user }
func (a aggregate) Events() []Event             { return a.events }
func (a *aggregate) ClearEvents()               { a.events = []Event{} }

func (a *aggregate) AddEvent(name string, payload interface{}) {
	a.events = append(
		a.events,
		newEvent(
			name,
			payload,
			Metadata{
				AggregateNameKey: a.name,
				AggregateIDKey:   a.id,
			},
		),
	)
}

func Publish[T Aggregate](
	ctx context.Context,
	publisher EventPublisher[Event],
	aggregates ...T,
) error {
	for _, agg := range aggregates {
		for _, event := range agg.Events() {
			if err := publisher.Publish(ctx, event); err != nil {
				return err
			}
		}
	}

	return nil
}
