package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("NeedsLicense(%q) = %t\n", "car", NeedsLicense("car"))
	fmt.Printf("NeedsLicense(%q) = %t\n", "bike", NeedsLicense("bike"))
	fmt.Printf("ChooseVehicle(%q, %q) = %q\n", "Ford Pinto", "Bugatti Veyron", ChooseVehicle("Ford Pinto", "Bugatti Veyron"))
	fmt.Printf("ChooseVehicle(%q, %q) = %q\n", "Ford Focus", "Ford Pinto", ChooseVehicle("Ford Focus", "Ford Pinto"))
	fmt.Printf("CalculateResellPrice(40000, 2) = %v\n", CalculateResellPrice(40000, 2))
	fmt.Printf("CalculateResellPrice(40000, 7) = %v\n", CalculateResellPrice(40000, 7))
	fmt.Printf("CalculateResellPrice(50000, 11) = %v\n", CalculateResellPrice(50000, 11))
}
