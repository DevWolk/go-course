package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Println("FavoriteCards() =", FavoriteCards())
	fmt.Println("GetItem([1 2 4 1], 2) =", GetItem([]int{1, 2, 4, 1}, 2))
	fmt.Println("GetItem([1 2 4 1], 10) =", GetItem([]int{1, 2, 4, 1}, 10))
	fmt.Println("SetItem([1 2 4 1], 2, 6) =", SetItem([]int{1, 2, 4, 1}, 2, 6))
	fmt.Println("PrependItems([3 2 6 4 8], 5, 1) =", PrependItems([]int{3, 2, 6, 4, 8}, 5, 1))
	fmt.Println("RemoveItem([3 2 6 4 8], 2) =", RemoveItem([]int{3, 2, 6, 4, 8}, 2))
}
