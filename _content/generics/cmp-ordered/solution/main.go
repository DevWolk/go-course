package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Number is any type whose underlying type is int, int64 or float64.
type Number interface {
	~int | ~int64 | ~float64
}

// Celsius is a temperature. Its underlying type is float64, so it satisfies
// both cmp.Ordered and Number.
type Celsius float64

// Reading is one temperature measurement.
type Reading struct {
	Room string
	Temp Celsius
}

// Max returns the largest element of s and true. For an empty s it returns
// the zero value of T and false.
func Max[T cmp.Ordered](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T

		return zero, false
	}

	best := s[0]
	for _, v := range s[1:] {
		if v > best {
			best = v
		}
	}

	return best, true
}

// MinBy returns the element of s with the smallest key and true. When
// several elements share the smallest key, it returns the first of them.
// For an empty s it returns the zero value of T and false.
func MinBy[T any, K cmp.Ordered](s []T, key func(T) K) (T, bool) {
	if len(s) == 0 {
		var zero T

		return zero, false
	}

	best, bestKey := s[0], key(s[0])
	for _, v := range s[1:] {
		if k := key(v); cmp.Less(k, bestKey) {
			best, bestKey = v, k
		}
	}

	return best, true
}

// SumBy returns the sum of f(e) over the elements e of s, or 0 for an empty s.
func SumBy[T any, N Number](s []T, f func(T) N) N {
	var total N
	for _, v := range s {
		total += f(v)
	}

	return total
}

func main() {
	readings := []Reading{
		{"kitchen", 22.5},
		{"bedroom", 18},
		{"office", 21},
		{"hall", 18},
	}

	// Coldest first; rooms with the same temperature by name.
	slices.SortFunc(readings, func(a, b Reading) int {
		return cmp.Or(cmp.Compare(a.Temp, b.Temp), strings.Compare(a.Room, b.Room))
	})
	fmt.Println(readings)

	temps := []Celsius{22.5, 18, 21, 18}
	fmt.Println(Max(temps))
	fmt.Println(MinBy(readings, func(r Reading) string { return r.Room }))
	fmt.Println(SumBy(readings, func(r Reading) Celsius { return r.Temp }))
	fmt.Println(SumBy(readings, func(r Reading) int { return len(r.Room) }))
}
