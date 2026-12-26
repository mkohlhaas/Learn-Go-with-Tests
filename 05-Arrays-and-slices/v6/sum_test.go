package main

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	t.Run("collections of any size", func(t *testing.T) {
		numbers := []int{1, 2, 3}

		got := Sum(numbers)
		want := 6

		if got != want {
			t.Errorf("got %d want %d given, %v", got, want, numbers)
		}
	})
}

func TestSumAllTails(t *testing.T) {
	t.Run("sums the tails of each slice", func(t *testing.T) {
		got := SumAllTails([]int{1, 2}, []int{0, 9})
		want := []int{2, 9}

		if !slices.Equal(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	})

	t.Run("handles slices of varying lengths, negatives and single-element slices", func(t *testing.T) {
		got := SumAllTails(
			[]int{1, 2, 3, 4},
			[]int{5},
			[]int{-1, 10, -3},
			[]int{100, 200, 300, 400, 500},
		)
		want := []int{9, 0, 7, 1400}

		if !slices.Equal(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	})
}
