package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Sleeper allows you to put delays.
type Sleeper interface {
	Sleep()
}

// TimeSleeper is an implementation of Sleeper with a predefined delay.
type TimeSleeper struct{}

// Sleep will pause execution for the defined Duration.
func (d *TimeSleeper) Sleep() {
	time.Sleep(1 * time.Second)
}

const (
	finalWord      = "Go!"
	countdownStart = 3
)

// Countdown prints a countdown from 3 to out with a delay between count provided by Sleeper.
func Countdown(out io.Writer, sleeper Sleeper) {
	for i := countdownStart; i > 0; i-- {
		_, err := fmt.Fprintln(out, i)
		if err != nil {
			panic(err)
		}
		sleeper.Sleep()
	}

	_, err := fmt.Fprint(out, finalWord)
	if err != nil {
		panic(err)
	}
}

func main() {
	sleeper := &TimeSleeper{}
	Countdown(os.Stdout, sleeper)
}
