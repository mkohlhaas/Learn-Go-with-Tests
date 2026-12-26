// Package synchy provides small, concurrency-safe primitives.
package synchy

import "sync/atomic"

// Counter is a concurrency-safe counter.
//
// A Counter must not be copied after first use.
// The zero value is ready to use.
type Counter struct {
	value atomic.Int64
}

// NewCounter returns a new Counter with a value of zero.
//
// It returns a pointer so that the counter's state is never copied, which
// matters because a Counter must not be copied after first use.
func NewCounter() *Counter {
	return &Counter{}
}

// Inc increments the counter by one.
func (c *Counter) Inc() {
	c.value.Add(1)
}

// Value returns the current value of the counter.
func (c *Counter) Value() int {
	return int(c.value.Load())
}

// Add adds delta to the counter and returns the new value.
func (c *Counter) Add(delta int) int {
	return int(c.value.Add(int64(delta)))
}

// Reset sets the counter back to zero and returns the previous value.
func (c *Counter) Reset() int {
	return int(c.value.Swap(0))
}
