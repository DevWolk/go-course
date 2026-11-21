package main

import "slices"

// Combinations returns, in lexicographic order, every set of size distinct
// digits from 1 to 9 that adds up to sum and contains none of exclude.
func Combinations(sum, size int, exclude []int) [][]int {
	var result [][]int
	var combo []int
	var search func(next, remaining int)
	search = func(next, remaining int) {
		if len(combo) == size {
			if remaining == 0 {
				result = append(result, slices.Clone(combo))
			}
			return
		}
		for d := next; d <= 9 && d <= remaining; d++ {
			if slices.Contains(exclude, d) {
				continue
			}
			combo = append(combo, d)
			search(d+1, remaining-d)
			combo = combo[:len(combo)-1]
		}
	}
	search(1, sum)
	return result
}
