# In-Memory Message Broker

Simple Go pub/sub broker for the GoMoney take-home assessment.

## Requirements

- Go 1.22+

## Run

```bash
go test ./...
go run .
```

`go run .` publishes 10 messages, creates two subscribers, and prints 20 lines (10 each, same order).

## Design notes

- Messages are stored in a slice so publication order is preserved.
- Each subscriber has its own read position, so one subscriber reading does not affect another.
- `Publish` lives on the broker — publishing means appending to the broker’s message store.
- Subscribing with the same ID again is a no-op and returns the existing subscriber.
- Late subscribers start at position 0, so they can read the full message history.
