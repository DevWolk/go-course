package main

import "fmt"

// main measures a few goals from the tests with two buckets.
func main() {
	for _, tc := range []struct {
		one, two, goal int
		start          string
	}{
		{3, 5, 1, "one"},
		{3, 5, 1, "two"},
		{7, 11, 2, "one"},
		{1, 3, 3, "two"},
		{6, 15, 5, "one"},
		{3, 5, 1, "three"},
	} {
		bucket, moves, other, err := Solve(tc.one, tc.two, tc.goal, tc.start)
		fmt.Printf("Solve(%d, %d, %d, %q) = %q, %d, %d, %v\n", tc.one, tc.two, tc.goal, tc.start, bucket, moves, other, err)
	}
}
