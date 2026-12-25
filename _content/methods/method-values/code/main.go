package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

func (v Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

type Counter struct {
	total int
}

func (c *Counter) Add(n int) {
	c.total += n
}

// each calls f with every number.
func each(numbers []int, f func(int)) {
	for _, n := range numbers {
		f(n)
	}
}

func main() {
	c := &Counter{}
	each([]int{1, 2, 3}, c.Add)
	fmt.Println(c.total)

	v := Vertex{3, 4}
	abs := v.Abs // copies v
	v.X = 0
	fmt.Println(abs(), v.Abs())

	add := (*Counter).Add
	add(c, 100)
	fmt.Println(c.total)

	fmt.Printf("%T\n%T\n%T\n", c.Add, (*Counter).Add, Vertex.Abs)
}
