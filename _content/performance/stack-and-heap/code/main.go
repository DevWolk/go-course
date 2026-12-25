package main

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

func scaled(p Point, k int) Point {
	return Point{p.X * k, p.Y * k}
}

func newPoint(x, y int) *Point {
	return &Point{x, y}
}

func sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}

	return total
}

// What the functions below store here outlives them.
var (
	keptPoint  *Point
	keptValue  any
	keptString string
	keptFunc   func() int
)

// The compiler does not know these values, because they are variables.
var (
	size = 1000
	text = []byte("kilometres and minutes per kilometre")
)

func returnValue() {
	p := scaled(Point{1, 2}, 3)
	size = max(size, p.X)
}

func dropPointer() {
	p := newPoint(1, 2)
	size = max(size, p.X)
}

func keepPointer() {
	keptPoint = newPoint(1, 2)
}

func fixedSize() {
	nums := make([]int, 100)
	size = max(size, sum(nums))
}

func hugeSize() {
	nums := make([]int, 10_000)
	size = max(size, sum(nums))
}

func variableSize() {
	nums := make([]int, size)
	size = max(size, sum(nums))
}

func intInInterface() {
	keptValue = size
}

func bytesToString() {
	keptString = string(text)
}

func keepClosure() {
	calls := 0
	keptFunc = func() int {
		calls++
		return calls
	}
}

func main() {
	for _, c := range []struct {
		name string
		f    func()
	}{
		{"return a struct", returnValue},
		{"return a pointer, use it and forget it", dropPointer},
		{"return a pointer and keep it", keepPointer},
		{"make a slice of 100 ints", fixedSize},
		{"make a slice of 10,000 ints", hugeSize},
		{"make a slice of size ints", variableSize},
		{"store an int in an interface", intInInterface},
		{"convert []byte to string", bytesToString},
		{"keep a closure that changes a variable", keepClosure},
	} {
		fmt.Printf("%-40s %v allocations\n", c.name, testing.AllocsPerRun(100, c.f))
	}
}
