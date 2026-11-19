package main

import "fmt"

// main names a robot, resets it and names a second one. Names are random.
func main() {
	r := new(Robot)
	name, err := r.Name()
	fmt.Printf("r.Name() = %q, %v\n", name, err)

	name, err = r.Name()
	fmt.Printf("r.Name() = %q, %v\n", name, err)

	r.Reset()
	fmt.Println("r.Reset()")

	name, err = r.Name()
	fmt.Printf("r.Name() = %q, %v\n", name, err)

	other := new(Robot)
	name, err = other.Name()
	fmt.Printf("other.Name() = %q, %v\n", name, err)
}
