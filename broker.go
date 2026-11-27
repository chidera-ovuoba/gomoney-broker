package main

import (
	"errors"
	"slices"
)

var ErrNotSubscribed = errors.New("subscriber is not registered")

type Broker struct {
	messages    []string
	subscribers map[string]*Subscriber
}

type Subscriber struct {
	id       string
	position int
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[string]*Subscriber),
	}
}

func (b *Broker) Publish(message string) {
	b.messages = append(b.messages, message)
}

func (b *Broker) Subscribe(id string) *Subscriber {
	sub := b.subscribers[id]
	if sub != nil {
		return sub
	}

	sub = &Subscriber{id: id}
	b.subscribers[id] = sub
	return sub
}

func (b *Broker) Read(sub *Subscriber) ([]string, error) {
	if sub == nil || b.subscribers[sub.id] != sub {
		return nil, ErrNotSubscribed
	}

	if sub.position >= len(b.messages) {
		return []string{}, nil
	}

	messages := slices.Clone(b.messages[sub.position:])
	sub.position = len(b.messages)
	return messages, nil
}
