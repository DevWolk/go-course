package main

type Planet string

// earthYear is the length of an Earth year in seconds.
const earthYear = 31557600

// orbitalPeriods holds the orbital period of each planet in Earth years.
var orbitalPeriods = map[Planet]float64{
	"Mercury": 0.2408467,
	"Venus":   0.61519726,
	"Earth":   1.0,
	"Mars":    1.8808158,
	"Jupiter": 11.862615,
	"Saturn":  29.447498,
	"Uranus":  84.016846,
	"Neptune": 164.79132,
}

// Age returns the age in years of the given planet, or -1 if the planet is
// not in the table.
func Age(seconds float64, planet Planet) float64 {
	period, ok := orbitalPeriods[planet]
	if !ok {
		return -1
	}
	return seconds / earthYear / period
}
