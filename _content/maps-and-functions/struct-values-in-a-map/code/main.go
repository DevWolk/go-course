package main

import "fmt"

type Vertex struct {
	X, Y int
}

func main() {
	m := map[string]Vertex{"a": {1, 2}}

	// m["a"].X = 5 does not compile.
	v := m["a"]
	v.X = 5
	fmt.Println("before storing v:", m)
	m["a"] = v
	fmt.Println("after storing v:", m)

	p := map[string]*Vertex{"a": {1, 2}}
	p["a"].X = 5
	fmt.Println(*p["a"])

	// p["b"].X = 5 compiles, but panics: there is no struct behind p["b"].
	fmt.Println(p["b"] == nil)
}
