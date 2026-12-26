package main

import (
	"fmt"
	"io"
	"os"
)

// Countdown prints a countdown from 3 to out.
func Countdown(out io.Writer) {
	_, err := fmt.Fprint(out, "3")
	if err != nil {
		panic(err)
	}
}

func main() {
	Countdown(os.Stdout)
}
