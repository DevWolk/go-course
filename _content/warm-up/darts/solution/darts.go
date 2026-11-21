package main

import "math"

func Score(x, y float64) int {
	distance := math.Hypot(x, y)

	switch {
	case distance <= 1.0:
		return 10
	case distance <= 5.0:
		return 5
	case distance <= 10.0:
		return 1
	default:
		return 0
	}
}
