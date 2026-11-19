package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	start := Position{x: 0, y: 0, angle: 0}
	for _, prisms := range [][]Prism{
		{},
		{{id: 1, x: 10, y: 0, angle: 0}},
		{{id: 1, x: -10, y: 0, angle: 0}},
		{{id: 1, x: 10, y: 10, angle: 0}, {id: 2, x: 10, y: 0, angle: 90}},
		{{id: 2, x: 10, y: 0, angle: 0}, {id: 1, x: 20, y: 0, angle: -180}},
		{{id: 3, x: 30, y: 10, angle: 45}, {id: 1, x: 10, y: 10, angle: -90}, {id: 2, x: 10, y: 0, angle: 90}, {id: 4, x: 20, y: 0, angle: 0}},
	} {
		// Format the call first: FindSequence may reorder the prisms.
		call := fmt.Sprintf("FindSequence(%+v, %+v)", start, prisms)
		fmt.Printf("%s = %v\n", call, FindSequence(start, prisms))
	}

	up := Position{x: 0, y: 0, angle: 90}
	prisms := []Prism{{id: 3, x: 0, y: -10, angle: 0}, {id: 1, x: -10, y: 0, angle: 0}, {id: 2, x: 10, y: 0, angle: 0}}
	call := fmt.Sprintf("FindSequence(%+v, %+v)", up, prisms)
	fmt.Printf("%s = %v\n", call, FindSequence(up, prisms))
}
