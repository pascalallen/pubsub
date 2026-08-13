package pubsub

import "github.com/oklog/ulid/v2"

// Message is a unit of data published to a Topic.
type Message struct {
	// ID uniquely identifies the message.
	ID ulid.ULID
	// Data is the message payload.
	Data []byte
}

// NewMessage returns a Message with a fresh ULID wrapping data.
func NewMessage(data []byte) Message {
	return Message{
		ID:   ulid.Make(),
		Data: data,
	}
}
