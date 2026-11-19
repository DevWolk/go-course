package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("InterestRate(-300) = %v\n", InterestRate(-300))
	fmt.Printf("InterestRate(999.9999) = %v\n", InterestRate(999.9999))
	fmt.Printf("InterestRate(1000) = %v\n", InterestRate(1000))
	fmt.Printf("InterestRate(5639998.742909) = %v\n", InterestRate(5639998.742909))
	fmt.Printf("Interest(555.55) = %.2f\n", Interest(555.55))
	fmt.Printf("Interest(34600.80) = %.2f\n", Interest(34600.80))
	fmt.Printf("AnnualBalanceUpdate(1000) = %.2f\n", AnnualBalanceUpdate(1000))
	fmt.Printf("YearsBeforeDesiredBalance(100, 125.80) = %d\n", YearsBeforeDesiredBalance(100, 125.80))
	fmt.Printf("YearsBeforeDesiredBalance(2345.67, 12345.6789) = %d\n", YearsBeforeDesiredBalance(2345.67, 12345.6789))
}
