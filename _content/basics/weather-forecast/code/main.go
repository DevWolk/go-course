package main

import "fmt"

// main calls the exercise's function and shows the variables it sets. Run
// shows what your code does now; Check runs the tests.
func main() {
	fmt.Printf("Forecast(%q, %q) = %q\n", "Goblinocus", "sunny", Forecast("Goblinocus", "sunny"))
	fmt.Printf("CurrentLocation = %q, CurrentCondition = %q\n", CurrentLocation, CurrentCondition)
	fmt.Printf("Forecast(%q, %q) = %q\n", "Goblinocus", "foggy", Forecast("Goblinocus", "foggy"))
	fmt.Printf("CurrentLocation = %q, CurrentCondition = %q\n", CurrentLocation, CurrentCondition)
}
