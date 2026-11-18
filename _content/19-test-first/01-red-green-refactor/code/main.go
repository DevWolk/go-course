package main

import "fmt"

const (
	spanish = "Spanish"

	englishHelloPrefix = "Hello, "
	spanishHelloPrefix = "Hola, "
)

// Hello returns a greeting for name in language. An empty name greets the
// World; an unknown language falls back to English.
func Hello(name, language string) string {
	if name == "" {
		name = "World"
	}

	if language == spanish {
		return spanishHelloPrefix + name
	}

	return englishHelloPrefix + name
}

func main() {
	fmt.Println(Hello("Chris", ""))
	fmt.Println(Hello("Elodie", "Spanish"))
	fmt.Println(Hello("Lauren", "French"))
}
