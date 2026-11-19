package main

import "fmt"

// main calls the exercise's methods on a car. Run shows what your code
// returns now; Check runs the tests.
func main() {
	car := NewCar(5, 2)
	fmt.Printf("car = %+v\n", *car)
	fmt.Printf("car.DisplayDistance() = %q\n", car.DisplayDistance())
	fmt.Printf("car.DisplayBattery() = %q\n", car.DisplayBattery())

	car.Drive()
	fmt.Printf("after car.Drive(), car = %+v\n", *car)
	fmt.Printf("car.DisplayDistance() = %q\n", car.DisplayDistance())
	fmt.Printf("car.DisplayBattery() = %q\n", car.DisplayBattery())
	fmt.Printf("car.CanFinish(100) = %t\n", car.CanFinish(100))
	fmt.Printf("car.CanFinish(300) = %t\n", car.CanFinish(300))
}
