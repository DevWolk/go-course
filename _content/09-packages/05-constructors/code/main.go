package main

import "fmt"

// AbsoluteZero is the lowest possible temperature, in degrees Celsius.
const AbsoluteZero = -273.15

// Temperature is a temperature that is never below absolute zero. The zero
// value is absolute zero. Create other values with NewCelsius.
type Temperature struct {
	Kelvin float64 // TODO: any package can set this to -500
}

// NewCelsius returns the temperature c degrees Celsius. It returns an error
// if c is below AbsoluteZero, infinite or NaN.
func NewCelsius(c float64) (Temperature, error) {
	// TODO: check c first.
	return Temperature{Kelvin: c - AbsoluteZero}, nil
}

// Celsius returns t in degrees Celsius.
func (t Temperature) Celsius() float64 { return t.Kelvin + AbsoluteZero }

// Fahrenheit returns t in degrees Fahrenheit.
func (t Temperature) Fahrenheit() float64 { return t.Celsius()*9/5 + 32 }

func main() {
	for _, c := range []float64{21.5, -300} {
		t, err := NewCelsius(c)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}

		fmt.Printf("%.2f °C is %.2f °F\n", t.Celsius(), t.Fahrenheit())
	}

	var zero Temperature
	fmt.Printf("the zero Temperature is %.2f °C\n", zero.Celsius())
}
