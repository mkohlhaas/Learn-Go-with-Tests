// Package synchy
package synchy

import "sync"

// Counter will increment a number.
type Counter struct {
	mu    sync.Mutex // the zero value is an unlocked mutex
	value int
}

// NewCounter returns a new Counter.
func NewCounter() *Counter {
	return &Counter{}
}

// Inc the count.
// A sync.Mutex must not be copied after its first use. If you pass a struct
// containing a mutex around your application, you must pass it by pointer.
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

// Value returns the current count.
func (c *Counter) Value() int {
	return c.value
}
