package main

// Sum calculates the total from an array of numbers.
func Sum(numbers [5]int) int {
	// init
	sum := 0

	// calc
	for i := range 5 {
		sum += numbers[i]
	}

	// return
	return sum
}
