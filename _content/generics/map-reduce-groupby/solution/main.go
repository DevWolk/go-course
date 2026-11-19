package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Map returns a new slice with f applied to each element of s, in order.
// The result has the same length as s.
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, len(s))
	for i, v := range s {
		out[i] = f(v)
	}

	return out
}

// Reduce combines the elements of s from left to right: it starts with
// init, calls f(acc, e) for each element e and returns the final acc.
// For an empty s it returns init.
func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}

	return acc
}

// GroupBy puts the elements of s into groups by key(e). Within a group the
// elements keep their order in s.
func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	groups := make(map[K][]T)
	for _, v := range s {
		k := key(v)
		groups[k] = append(groups[k], v)
	}

	return groups
}

type activity struct {
	Sport string
	Km    float64
}

func main() {
	week := []activity{
		{"run", 10}, {"bike", 42}, {"run", 5.5}, {"swim", 1.5}, {"bike", 18},
	}

	sports := Map(week, func(a activity) string { return a.Sport })
	fmt.Println(sports)

	// A named function works as f when its type matches.
	fmt.Println(Map([]int{1, 2, 3}, strconv.Itoa))

	total := Reduce(week, 0.0, func(sum float64, a activity) float64 { return sum + a.Km })
	fmt.Println(total)

	longest := Reduce(sports, "", func(best, s string) string {
		if len(s) > len(best) {
			return s
		}

		return best
	})
	fmt.Println(longest)

	bySport := GroupBy(week, func(a activity) string { return a.Sport })
	for _, sport := range []string{"run", "bike", "swim"} {
		km := Map(bySport[sport], func(a activity) string { return strconv.FormatFloat(a.Km, 'f', -1, 64) })
		fmt.Printf("%s: %s km\n", sport, strings.Join(km, " + "))
	}
}
