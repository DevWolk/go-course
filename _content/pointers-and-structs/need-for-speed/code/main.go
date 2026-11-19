package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("NewCar(5, 2) = %+v\n", NewCar(5, 2))
	fmt.Printf("NewTrack(800) = %+v\n", NewTrack(800))

	car := Car{speed: 5, batteryDrain: 2, battery: 100}
	fmt.Printf("Drive(%+v) = %+v\n", car, Drive(car))

	tired := Car{speed: 5, batteryDrain: 7, battery: 3}
	fmt.Printf("Drive(%+v) = %+v\n", tired, Drive(tired))

	short := Track{distance: 30}
	long := Track{distance: 300}
	fmt.Printf("CanFinish(%+v, %+v) = %t\n", car, short, CanFinish(car, short))
	fmt.Printf("CanFinish(%+v, %+v) = %t\n", car, long, CanFinish(car, long))
}
