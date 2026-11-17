package outbox

import "time"

type Message struct {
	id          uint64
	err         *string
	processedAt *time.Time
	createdAt   time.Time
	value       uint64
	source      string
	key         string
}

func (m Message) ID() uint64                { return m.id }
func (m Message) ProcessedDate() *time.Time { return m.processedAt }
func (m Message) CreatedAt() time.Time      { return m.createdAt }
func (m Message) Value() uint64             { return m.value }
func (m Message) Source() string            { return m.source }
func (m Message) Key() string               { return m.key }

func (m Message) Error() string {
	if m.err != nil {
		return *m.err
	}
	return ""
}

func NewMessage(src, key string, id uint64) Message {
	return Message{
		source:    src,
		key:       key,
		value:     id,
		createdAt: time.Now(),
	}
}

func Restore(
	id, value uint64,
	createdAt time.Time,
	source, key string,
	processedDate *time.Time,
	err *string,
) Message {
	return Message{
		id:          id,
		processedAt: processedDate,
		createdAt:   createdAt,
		value:       value,
		source:      source,
		key:         key,
		err:         err,
	}
}
