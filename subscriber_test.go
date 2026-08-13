package pubsub_test

import (
	"testing"

	"github.com/pascalallen/pubsub/v2"
)

func TestSubscribe(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	s, err := topic.Subscribe("test-subscriber")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	if s.Name != "test-subscriber" {
		t.Errorf("Name = %q, want %q", s.Name, "test-subscriber")
	}
	if s.C() == nil {
		t.Error("C() returned nil channel")
	}
}

func TestSubscribeGeneratesDistinctIDs(t *testing.T) {
	t.Parallel()

	topic := pubsub.NewTopic("test-topic")

	a, err := topic.Subscribe("a")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}
	b, err := topic.Subscribe("b")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	if a.ID == b.ID {
		t.Errorf("two subscribers share ID %s, want distinct IDs", a.ID)
	}
}
