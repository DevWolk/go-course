package main

import (
	"errors"
	"slices"
)

var (
	ErrNoSolutionFound = errors.New("no combination of coins adds up to the target")
	ErrNegativeTarget  = errors.New("negative target")
)

// Change returns the fewest coins that add up to target, in ascending order.
// Every coin value can be used any number of times.
func Change(coins []int, target int) ([]int, error) {
	if target < 0 {
		return nil, ErrNegativeTarget
	}

	// fewest[n] is the smallest number of coins that add up to n, or -1 if
	// there is none. last[n] is one of these coins.
	fewest := make([]int, target+1)
	last := make([]int, target+1)
	for n := 1; n <= target; n++ {
		fewest[n] = -1
		for _, coin := range coins {
			if coin > n || fewest[n-coin] == -1 {
				continue
			}
			if count := fewest[n-coin] + 1; fewest[n] == -1 || count < fewest[n] {
				fewest[n], last[n] = count, coin
			}
		}
	}
	if fewest[target] == -1 {
		return nil, ErrNoSolutionFound
	}

	change := make([]int, 0, fewest[target])
	for n := target; n > 0; n -= last[n] {
		change = append(change, last[n])
	}
	slices.Sort(change)
	return change, nil
}
