package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, tc := range []struct {
		seconds float64
		planet  Planet
	}{
		{1000000000, "Earth"},
		{2134835688, "Mercury"},
		{901876382, "Jupiter"},
		{1821023456, "Neptune"},
		{680804807, "Sun"},
	} {
		fmt.Printf("Age(%.0f, %q) = %.2f\n", tc.seconds, tc.planet, Age(tc.seconds, tc.planet))
	}
}
