package main

import "fmt"

// main calls the exercise's functions on a few gardens from its tests.
func main() {
	diagram := "\nVVCCGG\nVVCCGG"
	children := []string{"Alice", "Bob", "Charlie"}
	garden, err := NewGarden(diagram, children)
	fmt.Printf("NewGarden(%q, %q) error = %v\n", diagram, children, err)

	if err == nil {
		for _, child := range []string{"Bob", "Charlie", "Larry"} {
			plants, ok := garden.Plants(child)
			fmt.Printf("  Plants(%q) = %q, %t\n", child, plants, ok)
		}
	}

	diagram = "\nVRCGVVRVCGGCCGVRGCVCGCGV\nVRCCCGCRRGVCGCRVVCVGCGCV"
	garden, err = NewGarden(diagram, nil)
	fmt.Printf("NewGarden(%q, nil) error = %v\n", diagram, err)

	if err == nil {
		plants, ok := garden.Plants("Larry")
		fmt.Printf("  Plants(%q) = %q, %t\n", "Larry", plants, ok)
	}

	diagram = "\nRCC\nGGC"
	_, err = NewGarden(diagram, []string{"Alice"})
	fmt.Printf("NewGarden(%q, %q) error = %v\n", diagram, []string{"Alice"}, err)
}
