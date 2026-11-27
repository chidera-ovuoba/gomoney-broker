package main

import "fmt"

func main() {
	broker := NewBroker()

	broker.Publish("Message 1")
	broker.Publish("Message 2")
	broker.Publish("Message 3")
	broker.Publish("Message 4")
	broker.Publish("Message 5")

	sub1 := broker.Subscribe("sub-1")

	broker.Publish("Message 6")
	broker.Publish("Message 7")
	broker.Publish("Message 8")
	broker.Publish("Message 9")
	broker.Publish("Message 10")

	sub2 := broker.Subscribe("sub-2")

	printMessages("sub-1", broker, sub1)
	printMessages("sub-2", broker, sub2)
}

func printMessages(name string, broker *Broker, sub *Subscriber) {
	messages, err := broker.Read(sub)
	if err != nil {
		fmt.Printf("%s read error: %v\n", name, err)
		return
	}

	for _, message := range messages {
		fmt.Printf("%s: %s\n", name, message)
	}
}
