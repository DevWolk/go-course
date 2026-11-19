package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("CanFastAttack(true) = %t\n", CanFastAttack(true))
	fmt.Printf("CanFastAttack(false) = %t\n", CanFastAttack(false))
	fmt.Printf("CanSpy(false, false, false) = %t\n", CanSpy(false, false, false))
	fmt.Printf("CanSpy(false, true, false) = %t\n", CanSpy(false, true, false))
	fmt.Printf("CanSignalPrisoner(false, true) = %t\n", CanSignalPrisoner(false, true))
	fmt.Printf("CanSignalPrisoner(true, true) = %t\n", CanSignalPrisoner(true, true))
	fmt.Printf("CanFreePrisoner(false, false, true, false) = %t\n", CanFreePrisoner(false, false, true, false))
	fmt.Printf("CanFreePrisoner(false, false, false, true) = %t\n", CanFreePrisoner(false, false, false, true))
	fmt.Printf("CanFreePrisoner(false, true, false, true) = %t\n", CanFreePrisoner(false, true, false, true))
}
