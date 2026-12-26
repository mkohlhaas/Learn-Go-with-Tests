package main

import (
	"fmt"
	"io"
	"os"
)

const (
	finalWord      = "Go!"
	countdownStart = 3
)

// Countdown prints a countdown from 3 to out.
func Countdown(out io.Writer) {
	for i := countdownStart; i > 0; i-- {
		_, err := fmt.Fprintln(out, i)
		if err != nil {
			panic(err)
		}
	}
	_, err := fmt.Fprint(out, finalWord)
	if err != nil {
		panic(err)
	}
}

func main() {
	Countdown(os.Stdout)
}
