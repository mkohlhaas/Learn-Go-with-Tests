package synchy

import "testing"

func TestCounter(t *testing.T) {
	t.Run("incrementing the counter 3 times leaves it at 3", func(t *testing.T) {
		counter := NewCounter()
		counter.Inc()
		counter.Inc()
		counter.Inc()

		if counter.Value() != 3 {
			t.Errorf("got %d, want %d", counter.Value(), 3)
		}
	})

	t.Run("a new counter starts at zero", func(t *testing.T) {
		counter := NewCounter()

		if counter.Value() != 0 {
			t.Errorf("got %d, want %d", counter.Value(), 0)
		}
	})
}
