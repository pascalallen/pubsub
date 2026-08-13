# pubsub

[![Go Reference](https://pkg.go.dev/badge/github.com/pascalallen/pubsub/v2.svg)](https://pkg.go.dev/github.com/pascalallen/pubsub/v2)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/pascalallen/pubsub)
[![Go Report Card](https://goreportcard.com/badge/github.com/pascalallen/pubsub)](https://goreportcard.com/report/github.com/pascalallen/pubsub)
![GitHub Workflow Status (with branch)](https://img.shields.io/github/actions/workflow/status/pascalallen/pubsub/go.yml?branch=main)
![GitHub](https://img.shields.io/github/license/pascalallen/pubsub)
![GitHub code size in bytes](https://img.shields.io/github/languages/code-size/pascalallen/pubsub)

pubsub is a small, concurrency-safe, in-memory publish/subscribe module for Go, built on goroutines and channels. A `Topic` fans out every published `Message` to each of its subscribers.

## Installation

Use the Go CLI tool [go](https://go.dev/dl/) to install pubsub.

```bash
go get github.com/pascalallen/pubsub/v2
```

## Usage

```go
...

import (
    "fmt"
    "github.com/pascalallen/pubsub/v2"
)

...

t := pubsub.NewTopic("my-topic")

s, err := t.Subscribe("my-subscriber")
if err != nil {
    // Subscribe returns pubsub.ErrClosed if the topic has been closed.
}

go func() {
    t.Publish(pubsub.NewMessage([]byte("hello, jupiter!")))
    t.Close()
}()

for m := range s.C() {
    fmt.Printf("Message received for subscriber %s: %s\n", s.Name, m.Data)
}

...
```

### Semantics

- Every subscriber receives every message published after it subscribes; subscribers do not compete for messages.
- Subscriber channels are buffered (capacity 16). `Publish` blocks while any subscriber's buffer is full, so keep receiving from `Subscriber.C` until you call `Unsubscribe` or `Close`.
- `Unsubscribe` and `Close` close the affected subscriber channels, so a `for m := range s.C()` loop terminates naturally. Both are idempotent, and `Publish`/`Subscribe` return `pubsub.ErrClosed` after `Close`.

## Testing

Run the test suite with the race detector and coverage:

```bash
go test -race -cover ./...
```

Create and view a coverage profile:

```bash
go test -covermode=count -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Contributing

Pull requests are welcome. For major changes, please open an issue first
to discuss what you would like to change.

Please make sure to update tests as appropriate.

## License

[MIT](LICENSE)
