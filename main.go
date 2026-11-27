package main

import "fmt"

func main() {
	broker := NewBroker()

	broker.Publish("payment received")
	broker.Publish("wallet credited")
	broker.Publish("transfer started")
	broker.Publish("transfer completed")
	broker.Publish("receipt generated")

	sub1 := broker.Subscribe("sub-1")

	broker.Publish("refund requested")
	broker.Publish("refund approved")
	broker.Publish("wallet debited")
	broker.Publish("notification sent")
	broker.Publish("audit log written")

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
