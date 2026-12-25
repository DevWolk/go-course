package main

import (
	"fmt"
	"slices"
)

func resetArray(a [3]int) {
	a[0] = 0
}

func resetSlice(s []int) {
	s[0] = 0
}

func main() {
	array := [3]int{1, 2, 3}
	arrayCopy := array
	arrayCopy[2] = 9
	fmt.Println(array, arrayCopy, array == arrayCopy)

	resetArray(array)
	fmt.Println("after resetArray:", array)

	slice := []int{1, 2, 3}
	sameArray := slice
	sameArray[2] = 9
	fmt.Println(slice, sameArray, slices.Equal(slice, sameArray))

	resetSlice(slice)
	fmt.Println("after resetSlice:", slice)
}
