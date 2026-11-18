package main

import "testing"

// The subtests are in the order they were written. The last one is new.
func TestHello(t *testing.T) {
	t.Run("says hello to people", func(t *testing.T) {
		assertGreeting(t, "Chris", "", "Hello, Chris")
	})

	t.Run("greets the World when the name is empty", func(t *testing.T) {
		assertGreeting(t, "", "", "Hello, World")
	})

	t.Run("in Spanish", func(t *testing.T) {
		assertGreeting(t, "Elodie", "Spanish", "Hola, Elodie")
	})

	t.Run("in Spanish with an empty name", func(t *testing.T) {
		assertGreeting(t, "", "Spanish", "Hola, World")
	})

	t.Run("an unknown language falls back to English", func(t *testing.T) {
		assertGreeting(t, "Ana", "Klingon", "Hello, Ana")
	})

	t.Run("in French", func(t *testing.T) {
		assertGreeting(t, "Lauren", "French", "Bonjour, Lauren")
	})
}

func assertGreeting(t testing.TB, name, language, want string) {
	t.Helper()

	if got := Hello(name, language); got != want {
		t.Errorf("Hello(%q, %q) = %q, want %q", name, language, got, want)
	}
}
