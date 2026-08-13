package pubsub_test

import (
	"bytes"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/pascalallen/pubsub/v2"
)

func TestNewTopic(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	if topic.Name != "test-topic" {
		t.Errorf("Name = %q, want %q", topic.Name, "test-topic")
	}

	var zero [16]byte
	if bytes.Equal(topic.ID[:], zero[:]) {
		t.Error("ID is the zero ULID, want a generated ID")
	}
	if len(topic.Messages()) != 0 {
		t.Errorf("Messages() has %d entries, want 0", len(topic.Messages()))
	}
}

func TestPublishFansOut(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	subs := make([]*pubsub.Subscriber, 3)
	for i := range subs {
		s, err := topic.Subscribe(fmt.Sprintf("subscriber-%d", i))
		if err != nil {
			t.Fatalf("Subscribe returned error: %v", err)
		}
		subs[i] = s
	}

	msgs := make([]pubsub.Message, 5)
	for i := range msgs {
		msgs[i] = pubsub.NewMessage(fmt.Appendf(nil, "message-%d", i))
		if err := topic.Publish(msgs[i]); err != nil {
			t.Fatalf("Publish returned error: %v", err)
		}
	}
	topic.Close()

	for _, s := range subs {
		var received []pubsub.Message
		for m := range s.C() {
			received = append(received, m)
		}

		if len(received) != len(msgs) {
			t.Fatalf("subscriber %s received %d messages, want %d", s.Name, len(received), len(msgs))
		}
		for i, m := range received {
			if m.ID != msgs[i].ID {
				t.Errorf("subscriber %s message %d = %s, want %s", s.Name, i, m.ID, msgs[i].ID)
			}
		}
	}
}

func TestPublishRecordsHistory(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")
	m := pubsub.NewMessage([]byte("hello"))

	if err := topic.Publish(m); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}
	if !topic.HasMessage(m.ID) {
		t.Error("HasMessage = false after Publish, want true")
	}

	if err := topic.Publish(m); err != nil {
		t.Fatalf("second Publish returned error: %v", err)
	}
	if got := len(topic.Messages()); got != 1 {
		t.Errorf("history has %d entries after duplicate Publish, want 1", got)
	}
}

func TestUnsubscribe(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	gone, err := topic.Subscribe("gone")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}
	stays, err := topic.Subscribe("stays")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	topic.Unsubscribe(gone)
	topic.Unsubscribe(gone) // double-unsubscribe must not panic

	if _, ok := <-gone.C(); ok {
		t.Error("unsubscribed channel yielded a message, want closed")
	}

	m := pubsub.NewMessage([]byte("hello"))
	if err := topic.Publish(m); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}

	got := <-stays.C()
	if got.ID != m.ID {
		t.Errorf("remaining subscriber received %s, want %s", got.ID, m.ID)
	}
}

func TestClose(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	s, err := topic.Subscribe("test-subscriber")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	topic.Close()
	topic.Close() // double-close must not panic

	for range s.C() {
		t.Error("received message on closed topic")
	}

	if err := topic.Publish(pubsub.NewMessage(nil)); !errors.Is(err, pubsub.ErrClosed) {
		t.Errorf("Publish after Close = %v, want ErrClosed", err)
	}
	if _, err := topic.Subscribe("late"); !errors.Is(err, pubsub.ErrClosed) {
		t.Errorf("Subscribe after Close = %v, want ErrClosed", err)
	}

	topic.Unsubscribe(s) // unsubscribe after close must not panic
}

func TestBufferedDelivery(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	if _, err := topic.Subscribe("idle"); err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	// The subscriber never reads; 16 publishes must fit in the buffer
	// without blocking.
	for i := range 16 {
		if err := topic.Publish(pubsub.NewMessage([]byte{byte(i)})); err != nil {
			t.Fatalf("Publish %d returned error: %v", i, err)
		}
	}
}

func TestAddMessage(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	s, err := topic.Subscribe("test-subscriber")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	m := pubsub.NewMessage([]byte("hello"))
	topic.AddMessage(m)
	topic.AddMessage(m) // deduplicated by ID

	if got := len(topic.Messages()); got != 1 {
		t.Errorf("history has %d entries, want 1", got)
	}

	select {
	case got := <-s.C():
		t.Errorf("AddMessage delivered %s to subscriber, want no delivery", got.ID)
	default:
	}
}

func TestRemoveMessage(t *testing.T) {
	t.Parallel()

	newTopic := func(msgs ...pubsub.Message) *pubsub.Topic {
		topic := pubsub.NewTopic("test-topic")
		for _, m := range msgs {
			topic.AddMessage(m)
		}
		return topic
	}

	a := pubsub.NewMessage([]byte("a"))
	b := pubsub.NewMessage([]byte("b"))
	c := pubsub.NewMessage([]byte("c"))

	t.Run("middle preserves order", func(t *testing.T) {
		t.Parallel()

		topic := newTopic(a, b, c)
		topic.RemoveMessage(b)

		got := topic.Messages()
		if len(got) != 2 || got[0].ID != a.ID || got[1].ID != c.ID {
			t.Errorf("history = %v, want [a c]", got)
		}
	})

	t.Run("first", func(t *testing.T) {
		t.Parallel()

		topic := newTopic(a, b, c)
		topic.RemoveMessage(a)

		got := topic.Messages()
		if len(got) != 2 || got[0].ID != b.ID || got[1].ID != c.ID {
			t.Errorf("history = %v, want [b c]", got)
		}
	})

	t.Run("last", func(t *testing.T) {
		t.Parallel()

		topic := newTopic(a, b, c)
		topic.RemoveMessage(c)

		got := topic.Messages()
		if len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID {
			t.Errorf("history = %v, want [a b]", got)
		}
	})

	t.Run("empty history does not panic", func(t *testing.T) {
		t.Parallel()

		topic := newTopic()
		topic.RemoveMessage(a)

		if got := len(topic.Messages()); got != 0 {
			t.Errorf("history has %d entries, want 0", got)
		}
	})

	t.Run("absent message is a no-op", func(t *testing.T) {
		t.Parallel()

		topic := newTopic(a, b)
		topic.RemoveMessage(c)

		if got := len(topic.Messages()); got != 2 {
			t.Errorf("history has %d entries, want 2", got)
		}
	})
}

func TestHasMessage(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")
	m := pubsub.NewMessage([]byte("hello"))
	topic.AddMessage(m)

	if !topic.HasMessage(m.ID) {
		t.Error("HasMessage = false for retained message, want true")
	}
	if topic.HasMessage(pubsub.NewMessage(nil).ID) {
		t.Error("HasMessage = true for unknown ID, want false")
	}
}

func TestMessagesReturnsCopy(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")
	a := pubsub.NewMessage([]byte("a"))
	b := pubsub.NewMessage([]byte("b"))
	topic.AddMessage(a)

	got := topic.Messages()
	got[0] = b

	if !topic.HasMessage(a.ID) {
		t.Error("mutating the returned slice changed topic state")
	}
}

func TestConcurrentPublishSubscribe(t *testing.T) {
	t.Parallel()

	const (
		publishers  = 4
		messages    = 25
		subscribers = 4
	)

	topic := pubsub.NewTopic("test-topic")

	var wg sync.WaitGroup

	for i := range subscribers {
		s, err := topic.Subscribe(fmt.Sprintf("subscriber-%d", i))
		if err != nil {
			t.Fatalf("Subscribe returned error: %v", err)
		}

		wg.Go(func() {
			count := 0
			for range s.C() {
				count++
			}
			if count != publishers*messages {
				t.Errorf("subscriber %s received %d messages, want %d", s.Name, count, publishers*messages)
			}
		})
	}

	var pubWg sync.WaitGroup
	for i := range publishers {
		pubWg.Go(func() {
			for j := range messages {
				if err := topic.Publish(pubsub.NewMessage(fmt.Appendf(nil, "%d-%d", i, j))); err != nil {
					t.Errorf("Publish returned error: %v", err)
				}
			}
		})
	}

	pubWg.Wait()
	topic.Close()
	wg.Wait()
}
