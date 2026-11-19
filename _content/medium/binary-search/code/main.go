package main

import "fmt"

// SearchInts returns the index of key in the sorted slice list, or -1 if key
// is not in list.
func SearchInts(list []int, key int) int {
	return 0 // TODO: search with the algorithm described in the lesson
}

func main() {
	list := []int{4, 8, 12, 16, 23, 28, 32}
	fmt.Println(SearchInts(list, 23), SearchInts(list, 5))
}
