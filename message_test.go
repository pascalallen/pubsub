package pubsub_test

import (
	"bytes"
	"testing"

	"github.com/pascalallen/pubsub/v2"
)

func TestNewMessage(t *testing.T) {
	t.Parallel()

	data := []byte("hello, jupiter!")
	m := pubsub.NewMessage(data)

	if !bytes.Equal(m.Data, data) {
		t.Errorf("Data = %q, want %q", m.Data, data)
	}

	var zero [16]byte
	if bytes.Equal(m.ID[:], zero[:]) {
		t.Error("ID is the zero ULID, want a generated ID")
	}
}

func TestNewMessageGeneratesDistinctIDs(t *testing.T) {
	t.Parallel()

	a := pubsub.NewMessage([]byte("a"))
	b := pubsub.NewMessage([]byte("b"))

	if a.ID == b.ID {
		t.Errorf("two messages share ID %s, want distinct IDs", a.ID)
	}
}
