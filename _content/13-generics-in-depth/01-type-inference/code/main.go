package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Both returns a and b as a slice. Both arguments have the same type T.
func Both[T any](a, b T) []T {
	return []T{a, b}
}

// Filter returns the elements of s for which keep returns true.
// S is any slice type with elements of type E, so a named slice type such as
// Names comes back as itself, not as []string.
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	var out S

	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}

	return out
}

// Names is a named slice type with its own method.
type Names []string

func (n Names) String() string { return strings.Join(n, ", ") }

// Decode parses JSON into a new value of type T. T appears only in the
// result, so the caller has to name it.
func Decode[T any](data []byte) (T, error) {
	var v T
	err := json.Unmarshal(data, &v)

	return v, err
}

// Convert converts a number of type From to type To.
func Convert[To, From ~int | ~int64 | ~float64](v From) To {
	return To(v)
}

type config struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func main() {
	// T is inferred from the arguments.
	fmt.Printf("%T %v\n", Both("a", "b"), Both("a", "b"))

	// Untyped constants of different kinds: T becomes float64, as it would
	// in the expression 1 + 2.5.
	fmt.Printf("%T %v\n", Both(1, 2.5), Both(1, 2.5))

	// S is inferred as Names and E as string, so the result is a Names and
	// keeps its String method.
	team := Names{"ann", "bob", "alex"}
	a := Filter(team, func(s string) bool { return strings.HasPrefix(s, "a") })
	fmt.Printf("%T: %v\n", a, a)

	// Nothing in the arguments says what T is: write it.
	cfg, err := Decode[config]([]byte(`{"host": "localhost", "port": 8080}`))
	if err != nil {
		fmt.Println("decode:", err)
		return
	}

	fmt.Printf("%T %+v\n", cfg, cfg)

	// Give the first type argument; From is inferred from 3.
	ratio := Convert[float64](3)
	fmt.Printf("%T %v\n", ratio, ratio)

	// Instantiate without calling: the result is an ordinary function value.
	// E is inferred from S = Names through the constraint ~[]E.
	filterNames := Filter[Names]
	fmt.Printf("%T\n", filterNames)
}
