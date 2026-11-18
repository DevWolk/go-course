package main

import (
	"fmt"
	"strings"
)

// Number is satisfied by every type whose underlying type is int, int64 or
// float64, including named types such as Celsius.
type Number interface {
	~int | ~int64 | ~float64
}

// Celsius is a named type with underlying type float64.
type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

// Sum adds up the elements of s. The + operator is allowed because every
// type in Number's type set supports it.
func Sum[T Number](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}

	return total
}

// CountByte counts how often b occurs in s. len and indexing work because
// strings and byte slices both support them and both yield bytes.
func CountByte[T ~string | ~[]byte](s T, b byte) int {
	n := 0

	for i := 0; i < len(s); i++ {
		if s[i] == b {
			n++
		}
	}

	return n
}

// JoinAll calls String on each element. The constraint is an ordinary
// method interface, so T can be any type with a String method.
func JoinAll[T fmt.Stringer](items []T, sep string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = item.String()
	}

	return strings.Join(parts, sep)
}

// Temperature mixes a type set with a method: the underlying type must be
// float64 and the type must have a String method.
type Temperature interface {
	~float64
	fmt.Stringer
}

// Average returns the mean of s formatted by T's String method. T also
// satisfies Number, because ~float64 is part of Number's type set.
func Average[T Temperature](s []T) string {
	if len(s) == 0 {
		return "no data"
	}

	return (Sum(s) / T(len(s))).String()
}

// Index returns the position of v in s, or -1. comparable allows ==.
func Index[T comparable](s []T, v T) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}

	return -1
}

type point struct{ X, Y int }

func main() {
	week := []Celsius{18.5, 21, 22.5}

	fmt.Println(Sum([]int{1, 2, 3}), Sum(week))
	fmt.Println(CountByte("banana", 'a'), CountByte([]byte("banana"), 'n'))

	// []Celsius goes in as it is. A func taking []fmt.Stringer would need
	// a new slice with each element converted.
	fmt.Println(JoinAll(week, " "))
	fmt.Println(Average(week))

	// Structs whose fields are comparable are comparable too.
	fmt.Println(Index([]point{{0, 0}, {1, 2}}, point{1, 2}))
}
