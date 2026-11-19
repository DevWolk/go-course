package main

import "fmt"

// main fills a knapsack with a few item sets from the tests.
func main() {
	for _, tc := range []struct {
		maximumWeight int
		items         []Item
	}{
		{100, []Item{}},
		{10, []Item{{Weight: 100, Value: 1}}},
		{10, []Item{{Weight: 2, Value: 5}, {Weight: 2, Value: 5}, {Weight: 2, Value: 5}, {Weight: 2, Value: 5}, {Weight: 10, Value: 21}}},
		{10, []Item{{Weight: 2, Value: 20}, {Weight: 2, Value: 20}, {Weight: 2, Value: 20}, {Weight: 2, Value: 20}, {Weight: 10, Value: 50}}},
		{10, []Item{{Weight: 5, Value: 10}, {Weight: 4, Value: 40}, {Weight: 6, Value: 30}, {Weight: 4, Value: 50}}},
	} {
		call := fmt.Sprintf("Knapsack(%d, %+v)", tc.maximumWeight, tc.items)
		fmt.Printf("%s = %d\n", call, Knapsack(tc.maximumWeight, tc.items))
	}
}
