package pubsub

import "github.com/oklog/ulid/v2"

// Subscriber is a registration on a Topic. Create one with Topic.Subscribe.
type Subscriber struct {
	// ID uniquely identifies the subscriber.
	ID ulid.ULID
	// Name is the caller-supplied name of the subscriber.
	Name string

	ch chan Message
}

// C returns the channel on which the subscriber receives published
// messages. The channel is closed by Topic.Unsubscribe or Topic.Close.
func (s *Subscriber) C() <-chan Message {
	return s.ch
}
