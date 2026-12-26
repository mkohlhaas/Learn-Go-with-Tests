package main

import "fmt"

type Language int

const (
	english Language = iota
	spanish
	french
)

var greetings = map[Language]string{
	english: "Hello",
	spanish: "Hola",
	french:  "Bonjour",
}

// Hello returns a personalised greeting in a given language.
func Hello(name string, language Language) string {
	if name == "" {
		name = "World"
	}

	return greeting(language) + name
}

func greeting(language Language) string {
	greeting, ok := greetings[language]
	if !ok {
		greeting = greetings[english]
	}
	return greeting + ", "
}

func main() {
	fmt.Println(Hello("world", english))
}
