package main

import "fmt"

var colorMap = map[string]uint64{
	"black":  0,
	"brown":  1,
	"red":    2,
	"orange": 3,
	"yellow": 4,
	"green":  5,
	"blue":   6,
	"violet": 7,
	"grey":   8,
	"white":  9,
}

var units = []string{"ohms", "kiloohms", "megaohms", "gigaohms"}

// Label describes the resistance value given the colors of a resistor:
// the value with a unit, such as "33 ohms" or "470 kiloohms". It uses the
// largest unit that keeps the value a whole number.
func Label(colors []string) string {
	value := 10*colorMap[colors[0]] + colorMap[colors[1]]
	for range colorMap[colors[2]] {
		value *= 10
	}
	unit := 0
	for value != 0 && value%1000 == 0 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	return fmt.Sprintf("%d %s", value, units[unit])
}
