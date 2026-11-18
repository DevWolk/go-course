package main

import (
	"fmt"
	"path/filepath"
)

// FormatBytes formats n bytes for people. Below 1024 it prints the number
// and "B". From 1024 on it divides by 1024 until the value is below 1024, or
// the unit is GiB, and prints one decimal place and the unit: KiB, MiB or GiB.
func FormatBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}

	value := float64(n) / 1024
	unit := 0
	units := []string{"KiB", "MiB", "GiB"}

	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}

	return fmt.Sprintf("%.1f %s", value, units[unit])
}

// TotalByExt adds up file sizes by file name extension.
func TotalByExt(files map[string]int64) map[string]int64 {
	totals := map[string]int64{}
	for name, size := range files {
		totals[filepath.Ext(name)] += size
	}

	return totals
}

func main() {
	for _, n := range []int64{0, 1023, 1024, 1536, 5 << 20, 3 << 30, 2048 << 30} {
		fmt.Printf("%d: %s\n", n, FormatBytes(n))
	}
}
