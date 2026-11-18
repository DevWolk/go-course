package main

func celsiusToFahrenheit(c float64) float64 { return c*9/5 + 32 }

func fahrenheitToCelsius(f float64) float64 { return (f - 32) * 5 / 9 }

// TODO: add an init function that registers celsiusToFahrenheit as "c-to-f"
// and fahrenheitToCelsius as "f-to-c".
