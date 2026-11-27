package main

import (
	"slices"
	"testing"
)

func TestPublish(t *testing.T) {
	t.Run("stores a single message", func(t *testing.T) {
		broker := NewBroker()

		broker.Publish("hello")

		want := []string{"hello"}
		assertMessages(t, broker.messages, want)
	})

	t.Run("stores multiple messages in publish order", func(t *testing.T) {
		broker := NewBroker()

		broker.Publish("one")
		broker.Publish("two")
		broker.Publish("three")

		want := []string{"one", "two", "three"}
		assertMessages(t, broker.messages, want)
	})
}

func TestSubscribe(t *testing.T) {
	t.Run("registers a subscriber at position zero", func(t *testing.T) {
		broker := NewBroker()

		sub := broker.Subscribe("sub-1")

		if sub.id != "sub-1" {
			t.Errorf("got id %q want %q", sub.id, "sub-1")
		}
		if sub.position != 0 {
			t.Errorf("got position %d want 0", sub.position)
		}
		if broker.subscribers["sub-1"] != sub {
			t.Error("subscriber was not registered on the broker")
		}
	})

	t.Run("duplicate subscribe returns the same subscriber", func(t *testing.T) {
		broker := NewBroker()

		first := broker.Subscribe("sub-1")
		second := broker.Subscribe("sub-1")

		if first != second {
			t.Error("expected duplicate Subscribe to return the same subscriber")
		}
		if len(broker.subscribers) != 1 {
			t.Errorf("got %d subscribers want 1", len(broker.subscribers))
		}
	})

	t.Run("different ids create independent subscribers", func(t *testing.T) {
		broker := NewBroker()

		sub1 := broker.Subscribe("sub-1")
		sub2 := broker.Subscribe("sub-2")

		if sub1 == sub2 {
			t.Error("expected different subscriber ids to create different subscribers")
		}
		if len(broker.subscribers) != 2 {
			t.Errorf("got %d subscribers want 2", len(broker.subscribers))
		}
	})
}

func assertMessages(t testing.TB, got, want []string) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
