package main

import (
	"fmt"
	"io"
	"os"
)

// Greet sends a personalised greeting to writer.
func Greet(writer io.Writer, name string) {
	_, err := fmt.Fprintf(writer, "Hello, %s", name)
	if err != nil {
		panic(err)
	}
}

func main() {
	Greet(os.Stdout, "Elodie")
}
