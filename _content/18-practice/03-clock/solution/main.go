package main

import "fmt"

// Clock is a time of day without a date, in minutes after midnight.
type Clock int

// New returns the clock for h hours and m minutes after midnight. h and m may
// be negative or out of range; the clock wraps around.
func New(h, m int) Clock {
	c := Clock((h*60 + m) % 1440)
	if c < 0 {
		c += 1440
	}
	return c
}

// Add returns the clock m minutes later.
func (c Clock) Add(m int) Clock {
	return New(0, int(c)+m)
}

// Subtract returns the clock m minutes earlier.
func (c Clock) Subtract(m int) Clock {
	return New(0, int(c)-m)
}

// String formats the clock as hh:mm, for example 08:05.
func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c/60, c%60)
}

func main() {
	c := New(10, 30)
	fmt.Println(c, c.Add(90), c.Subtract(11*60))
	fmt.Println(New(10, 30) == New(34, 30))
}
