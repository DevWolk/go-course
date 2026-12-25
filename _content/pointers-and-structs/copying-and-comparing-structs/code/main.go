package main

import "fmt"

type Vertex struct {
	X, Y int
}

func moveCopy(v Vertex) {
	v.X++
}

func movedRight(v Vertex) Vertex {
	v.X++
	return v
}

func moveRight(v *Vertex) {
	v.X++
}

func main() {
	a := Vertex{1, 2}
	b := a // a copy
	b.Y = 7
	fmt.Println(a, b)

	moveCopy(a)
	fmt.Println("after moveCopy(a):", a)

	a = movedRight(a)
	fmt.Println("after a = movedRight(a):", a)

	moveRight(&a)
	fmt.Println("after moveRight(&a):", a)

	c := a
	fmt.Println(a == c, &a == &c, a == Vertex{3, 2})
}
