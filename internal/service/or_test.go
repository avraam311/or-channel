package service

import (
	"testing"
	"time"
)

func TestOr(t *testing.T) {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()
	<-Or(
		sig(2*time.Second),
		sig(1*time.Second),
		sig(3*time.Second),
	)
	elapsed := time.Since(start)

	if elapsed >= 2*time.Second {
		t.Errorf("or function returned after %v, want less than 2s", elapsed)
	}
}
