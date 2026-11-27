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
	sub := b.subscribers[id]
	if sub != nil {
		return sub
	}

	sub = &Subscriber{id: id}
	b.subscribers[id] = sub
	return sub
}
