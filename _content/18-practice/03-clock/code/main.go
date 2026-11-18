package main

import "fmt"

// Clock is a time of day without a date.
// TODO: choose a representation. Two clocks for the same time must be equal with ==.
type Clock struct{}

// New returns the clock for h hours and m minutes after midnight. h and m may
// be negative or out of range; the clock wraps around.
func New(h, m int) Clock {
	return Clock{} // TODO
}

// Add returns the clock m minutes later.
func (c Clock) Add(m int) Clock {
	return Clock{} // TODO
}

// Subtract returns the clock m minutes earlier.
func (c Clock) Subtract(m int) Clock {
	return Clock{} // TODO
}

// String formats the clock as hh:mm, for example 08:05.
func (c Clock) String() string {
	return "" // TODO
}

func main() {
	c := New(10, 30)
	fmt.Println(c, c.Add(90), c.Subtract(11*60))
	fmt.Println(New(10, 30) == New(34, 30))
}
