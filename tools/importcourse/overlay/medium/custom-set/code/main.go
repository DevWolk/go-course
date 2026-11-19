package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	abc := NewFromSlice([]string{"a", "b", "c"})
	cd := NewFromSlice([]string{"c", "d"})

	fmt.Printf("New() = %v, IsEmpty() = %t\n", New(), New().IsEmpty())
	fmt.Printf("NewFromSlice([c d]) = %v\n", cd)
	fmt.Printf("NewFromSlice([a b c]).Has(%q) = %t\n", "b", abc.Has("b"))
	fmt.Printf("Subset([c d], [a b c]) = %t\n", Subset(cd, abc))
	fmt.Printf("Disjoint([c d], [a b c]) = %t\n", Disjoint(cd, abc))
	fmt.Printf("Equal([c d], [a b c]) = %t\n", Equal(cd, abc))
	fmt.Printf("Intersection([a b c], [c d]) = %v\n", Intersection(abc, cd))
	fmt.Printf("Difference([c d], [a b c]) = %v\n", Difference(cd, abc))

	cd.Add("e")
	fmt.Printf("[c d] after Add(%q) = %v\n", "e", cd)
}
