package main

// TODO: define the 'Car' type struct
type Car struct {
	// TODO: add the fields
}

// NewCar creates a new remote controlled car with full battery and given specifications.
func NewCar(speed, batteryDrain int) Car {
	return Car{} // TODO: implement
}

// TODO: define the 'Track' type struct
type Track struct {
	// TODO: add the fields
}

// NewTrack creates a new track
func NewTrack(distance int) Track {
	return Track{} // TODO: implement
}

// Drive drives the car one time. If there is not enough battery to drive one more time,
// the car will not move.
func Drive(car Car) Car {
	return Car{} // TODO: implement
}

// CanFinish checks if a car is able to finish a certain track.
func CanFinish(car Car, track Track) bool {
	return false // TODO: implement
}
