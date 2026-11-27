package main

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
	if existing, ok := b.subscribers[id]; ok {
		return existing
	}

	sub := &Subscriber{id: id}
	b.subscribers[id] = sub
	return sub
}
