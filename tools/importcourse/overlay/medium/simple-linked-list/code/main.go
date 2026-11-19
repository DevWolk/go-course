package main

import "fmt"

// main builds a list as the tests do and prints what each method returns.
func main() {
	l := New([]int{1, 2, 3})
	fmt.Printf("l := New([]int{1, 2, 3}); l.Size() = %d\n", l.Size())
	fmt.Printf("l.Array() = %v\n", l.Array())

	l.Push(4)
	fmt.Println("l.Push(4)")

	v, err := l.Peek()
	fmt.Printf("l.Peek() = %d, %v\n", v, err)

	v, err = l.Pop()
	fmt.Printf("l.Pop() = %d, %v\n", v, err)

	fmt.Printf("l.Reverse().Array() = %v\n", l.Reverse().Array())

	empty := New(nil)
	v, err = empty.Pop()
	fmt.Printf("New(nil).Pop() = %d, %v\n", v, err)
}
