package pubsub

import (
	"errors"
	"sync"

	"github.com/oklog/ulid/v2"
)

// ErrClosed is returned by Topic.Publish and Topic.Subscribe after the
// topic has been closed with Topic.Close.
var ErrClosed = errors.New("pubsub: topic closed")

// defaultBufferSize is the capacity of each subscriber's channel.
const defaultBufferSize = 16

// Topic is a named channel of communication that fans out published
// messages to all of its subscribers. A Topic must be created with
// NewTopic and must not be copied after creation.
type Topic struct {
	// ID uniquely identifies the topic.
	ID ulid.ULID
	// Name is the caller-supplied name of the topic.
	Name string

	mu          sync.RWMutex
	subscribers map[ulid.ULID]*Subscriber
	messages    []Message
	closed      bool
}

// NewTopic creates and returns a Topic with the given name.
func NewTopic(name string) *Topic {
	return &Topic{
		ID:          ulid.Make(),
		Name:        name,
		subscribers: make(map[ulid.ULID]*Subscriber),
	}
}

// Subscribe registers and returns a new subscriber with the given name.
// The subscriber's channel is buffered; keep receiving from Subscriber.C
// until Unsubscribe or Close is called, or publishers may block.
// Subscribe returns ErrClosed if the topic has been closed.
func (t *Topic) Subscribe(name string) (*Subscriber, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return nil, ErrClosed
	}

	s := &Subscriber{
		ID:   ulid.Make(),
		Name: name,
		ch:   make(chan Message, defaultBufferSize),
	}
	t.subscribers[s.ID] = s

	return s, nil
}

// Unsubscribe removes s from the topic and closes its channel. It is a
// no-op if s is unknown, already unsubscribed, or the topic is closed.
func (t *Topic) Unsubscribe(s *Subscriber) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, ok := t.subscribers[s.ID]; !ok {
		return
	}

	delete(t.subscribers, s.ID)
	close(s.ch)
}

// Publish records msg in the topic's message history (deduplicated by ID)
// and delivers it to every current subscriber. It blocks while any
// subscriber's channel buffer is full, and returns ErrClosed if the topic
// has been closed.
func (t *Topic) Publish(msg Message) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return ErrClosed
	}

	if !t.hasMessageLocked(msg.ID) {
		t.messages = append(t.messages, msg)
	}

	for _, s := range t.subscribers {
		s.ch <- msg
	}

	return nil
}

// Close marks the topic closed and closes every subscriber's channel.
// Close is idempotent; after it returns, Publish and Subscribe return
// ErrClosed.
func (t *Topic) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return
	}
	t.closed = true

	for id, s := range t.subscribers {
		delete(t.subscribers, id)
		close(s.ch)
	}
}

// AddMessage retains msg in the topic's message history without
// delivering it to subscribers. Messages are deduplicated by ID.
func (t *Topic) AddMessage(msg Message) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.hasMessageLocked(msg.ID) {
		return
	}

	t.messages = append(t.messages, msg)
}

// RemoveMessage removes the message with msg's ID from the topic's
// message history, preserving order. It is a no-op if the message is
// absent.
func (t *Topic) RemoveMessage(msg Message) {
	t.mu.Lock()
	defer t.mu.Unlock()

	for i, m := range t.messages {
		if m.ID == msg.ID {
			t.messages = append(t.messages[:i], t.messages[i+1:]...)
			return
		}
	}
}

// HasMessage reports whether a message with the given ID is in the
// topic's message history.
func (t *Topic) HasMessage(id ulid.ULID) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.hasMessageLocked(id)
}

// Messages returns a copy of the topic's message history.
func (t *Topic) Messages() []Message {
	t.mu.RLock()
	defer t.mu.RUnlock()

	msgs := make([]Message, len(t.messages))
	copy(msgs, t.messages)

	return msgs
}

// hasMessageLocked reports whether a message with the given ID is in the
// history. Callers must hold t.mu.
func (t *Topic) hasMessageLocked(id ulid.ULID) bool {
	for _, m := range t.messages {
		if m.ID == id {
			return true
		}
	}

	return false
}
