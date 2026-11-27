package main

import (
	"errors"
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

func TestRead(t *testing.T) {
	t.Run("returns all messages from the start", func(t *testing.T) {
		broker := NewBroker()
		broker.Publish("one")
		broker.Publish("two")
		sub := broker.Subscribe("sub-1")

		got, err := broker.Read(sub)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertMessages(t, got, []string{"one", "two"})
	})

	t.Run("does not return the same messages twice", func(t *testing.T) {
		broker := NewBroker()
		broker.Publish("one")
		sub := broker.Subscribe("sub-1")

		broker.Read(sub)
		got, err := broker.Read(sub)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertMessages(t, got, []string{})
	})

	t.Run("only returns new messages after a previous read", func(t *testing.T) {
		broker := NewBroker()
		sub := broker.Subscribe("sub-1")
		broker.Publish("one")
		broker.Read(sub)
		broker.Publish("two")

		got, err := broker.Read(sub)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertMessages(t, got, []string{"two"})
	})

	t.Run("subscribers read independently", func(t *testing.T) {
		broker := NewBroker()
		broker.Publish("one")
		broker.Publish("two")

		sub1 := broker.Subscribe("sub-1")
		sub2 := broker.Subscribe("sub-2")

		got1, err1 := broker.Read(sub1)
		got2, err2 := broker.Read(sub2)

		if err1 != nil {
			t.Fatalf("sub1 error: %v", err1)
		}
		if err2 != nil {
			t.Fatalf("sub2 error: %v", err2)
		}
		assertMessages(t, got1, []string{"one", "two"})
		assertMessages(t, got2, []string{"one", "two"})
	})

	t.Run("empty broker returns empty slice", func(t *testing.T) {
		broker := NewBroker()
		sub := broker.Subscribe("sub-1")

		got, err := broker.Read(sub)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertMessages(t, got, []string{})
		if sub.position != 0 {
			t.Errorf("got position %d want 0", sub.position)
		}
	})

	t.Run("unregistered subscriber returns an error", func(t *testing.T) {
		broker := NewBroker()
		fake := &Subscriber{id: "ghost"}

		_, err := broker.Read(fake)

		if !errors.Is(err, ErrNotSubscribed) {
			t.Errorf("got error %v want %v", err, ErrNotSubscribed)
		}
	})
}

func assertMessages(t testing.TB, got, want []string) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
