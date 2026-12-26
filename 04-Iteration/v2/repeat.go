// Package iteration
package iteration

import "strings"

const repeatCount = 5

// Repeat returns character repeated 5 times.
func Repeat(character string) string {
	// var repeated string
	// for i := 0; i < repeatCount; i++ {
	// 	repeated += character
	// }
	// return repeated

	var repeated strings.Builder
	for range repeatCount {
		repeated.WriteString(character)
	}

	return repeated.String()
}
