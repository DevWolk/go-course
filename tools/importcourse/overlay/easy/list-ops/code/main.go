package main

import "fmt"

// main calls the exercise's methods on a few lists from its tests.
func main() {
	div := func(x, y int) int { return x / y }
	fmt.Printf("IntList{1, 2, 3, 4}.Length() = %d\n", IntList{1, 2, 3, 4}.Length())
	fmt.Printf("IntList{2, 5}.Foldl((x, y) -> x / y, 5) = %d\n", IntList{2, 5}.Foldl(div, 5))
	fmt.Printf("IntList{2, 5}.Foldr((x, y) -> x / y, 5) = %d\n", IntList{2, 5}.Foldr(div, 5))
	fmt.Printf("IntList{1, 2, 3, 5}.Filter((x) -> x modulo 2 == 1) = %v\n", IntList{1, 2, 3, 5}.Filter(func(x int) bool { return x%2 == 1 }))
	fmt.Printf("IntList{1, 3, 5, 7}.Map((x) -> x + 1) = %v\n", IntList{1, 3, 5, 7}.Map(func(x int) int { return x + 1 }))
	fmt.Printf("IntList{1, 3, 5, 7}.Reverse() = %v\n", IntList{1, 3, 5, 7}.Reverse())
	fmt.Printf("IntList{1, 2}.Append(IntList{2, 3, 4, 5}) = %v\n", IntList{1, 2}.Append(IntList{2, 3, 4, 5}))
	fmt.Printf("IntList{}.Concat([]IntList{{1, 2}, {3}, {}, {4, 5, 6}}) = %v\n", IntList{}.Concat([]IntList{{1, 2}, {3}, {}, {4, 5, 6}}))
}
