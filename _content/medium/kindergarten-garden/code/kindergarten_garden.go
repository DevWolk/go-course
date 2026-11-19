package main

// Define the Garden type here.
type Garden map[string][]string

// The diagram argument starts each row with a '\n'.  This allows Go's
// raw string literals to present diagrams in source code nicely as two
// rows flush left, for example,
//
//     diagram := `
//     VVCCGG
//     VVCCGG`
//
// If the children argument is empty, use the list of children defined in the instructions.
// If it is not empty, use the given value.

func NewGarden(diagram string, children []string) (*Garden, error) {
	return nil, nil // TODO: implement
}

func (g *Garden) Plants(child string) ([]string, bool) {
	return nil, false // TODO: implement
}
