package main

import "fmt"

// main builds a list and prints what the exercise's methods return.
func main() {
	l := NewList(1, 2, 3)
	fmt.Println("l := NewList(1, 2, 3)")
	fmt.Printf("l.Count() = %d\n", l.Count())

	l.Push(4)
	l.Unshift(0)
	fmt.Println("l.Push(4); l.Unshift(0)")
	fmt.Printf("l.Count() = %d\n", l.Count())

	l.Reverse()
	fmt.Println("l.Reverse()")

	v, err := l.Shift()
	fmt.Printf("l.Shift() = %d, %v\n", v, err)

	v, err = l.Pop()
	fmt.Printf("l.Pop() = %d, %v\n", v, err)

	fmt.Printf("l.Delete(2) = %t\n", l.Delete(2))
	fmt.Printf("l.Count() = %d\n", l.Count())
}
