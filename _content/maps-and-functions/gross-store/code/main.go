package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Units() = %v\n", Units())
	fmt.Printf("NewBill() = %v\n", NewBill())

	units := map[string]int{"half_of_a_dozen": 6, "dozen": 12}
	bill := map[string]int{}
	fmt.Printf("units = %v\n", units)
	fmt.Printf("AddItem(bill, units, %q, %q) = %t\n", "carrot", "dozen", AddItem(bill, units, "carrot", "dozen"))
	fmt.Printf("AddItem(bill, units, %q, %q) = %t\n", "pasta", "pound", AddItem(bill, units, "pasta", "pound"))
	fmt.Printf("bill = %v\n", bill)
	fmt.Printf("RemoveItem(bill, units, %q, %q) = %t\n", "carrot", "half_of_a_dozen", RemoveItem(bill, units, "carrot", "half_of_a_dozen"))
	fmt.Printf("RemoveItem(bill, units, %q, %q) = %t\n", "onion", "dozen", RemoveItem(bill, units, "onion", "dozen"))
	fmt.Printf("bill = %v\n", bill)

	quantity, ok := GetItem(bill, "carrot")
	fmt.Printf("GetItem(bill, %q) = %d, %t\n", "carrot", quantity, ok)
}
