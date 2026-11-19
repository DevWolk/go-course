package main

import "fmt"

// main calls the exercise's functions and methods on a few inputs. Run shows
// what your code returns now; Check runs the tests.
func main() {
	address := map[string]string{"street": "Main St."}
	fmt.Printf("NewResident(%q, 29, %v) = %+v\n", "Matthew Sanabria", address, NewResident("Matthew Sanabria", 29, address))

	resident := &Resident{Name: "Matthew Sanabria", Age: 29, Address: map[string]string{"street": "Main St."}}
	nameless := &Resident{Age: 41, Address: map[string]string{"street": "Main St."}}
	fmt.Printf("resident = %+v\n", resident)
	fmt.Printf("resident.HasRequiredInfo() = %t\n", resident.HasRequiredInfo())
	fmt.Printf("nameless = %+v\n", nameless)
	fmt.Printf("nameless.HasRequiredInfo() = %t\n", nameless.HasRequiredInfo())
	fmt.Printf("Count([]*Resident{resident, nameless}) = %d\n", Count([]*Resident{resident, nameless}))

	resident.Delete()
	fmt.Printf("after resident.Delete(), resident = %+v\n", resident)
}
