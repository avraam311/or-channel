# Or Channel

A Go library that provides an `Or` function for channels. The `Or` function takes multiple channels and returns a single channel that closes as soon as any of the input channels close. This is useful for implementing timeouts, cancellations, or waiting for the first event among several.

## Installation

To install this library, use `go get`:

```bash
go get github.com/avraam311/or-channel
```

## Usage

Import the package in your Go code:

```go
import "github.com/avraam311/or-channel/internal/service"
```

Use the `Or` function to wait for the first channel to close:

```go
result := service.Or(ch1, ch2, ch3)
// result closes when any of ch1, ch2, or ch3 close
```

## Example

Here's an example from the main program:

```go
package main

import (
	"fmt"
	"time"

	"github.com/avraam311/or-channel/internal/service"
)

func main() {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()
	<-service.Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(3*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)
	fmt.Println("done after:", time.Since(start))
}
```

This program will print "done after:" followed by approximately 3 seconds, since the 3-second signal is the first to close.

## Testing

Run the tests with:

```bash
make test
```