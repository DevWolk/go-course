package main

func kmToMiles(km float64) float64 { return km / 1.609344 }

func milesToKm(mi float64) float64 { return mi * 1.609344 }

func init() {
	Register("km-to-mi", kmToMiles)
	Register("mi-to-km", milesToKm)
}
