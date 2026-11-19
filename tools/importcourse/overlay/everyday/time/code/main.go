package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Schedule(%q) = %v\n", "7/13/2020 20:32:00", Schedule("7/13/2020 20:32:00"))
	fmt.Printf("HasPassed(%q) = %t\n", "October 3, 2019 20:32:00", HasPassed("October 3, 2019 20:32:00"))
	fmt.Printf("IsAfternoonAppointment(%q) = %t\n", "Friday, March 8, 1974 12:02:02", IsAfternoonAppointment("Friday, March 8, 1974 12:02:02"))
	fmt.Printf("Description(%q) = %q\n", "6/6/2005 10:30:00", Description("6/6/2005 10:30:00"))
	fmt.Println("AnniversaryDate() =", AnniversaryDate())
}
