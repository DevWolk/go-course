//nolint:gosec // In the context of this exercise, it is fine to use math.Rand instead of crypto.Rand.
package main

import (
	"sort"
	"testing"
)

func TestRollADie(t *testing.T) {
	const tests = 100
	var got int
	foundDifferent := false
	var last int
	for i := range tests {
		got = RollADie()
		if got < 1 || got > 20 {
			t.Fatalf("RollADie() out of range: %d", got)
		}
		if i > 0 && got != last {
			foundDifferent = true
		}
		last = got
	}
	if !foundDifferent {
		t.Fatalf("RollADie() always generates the same number: %d", got)
	}

	// A fair die misses a given number in 2000 rolls about once in 10^44 runs.
	const rolls = 2000
	var seen [21]bool
	for range rolls {
		got = RollADie()
		if got < 1 || got > 20 {
			t.Fatalf("RollADie() out of range: %d", got)
		}
		seen[got] = true
	}
	for n := 1; n <= 20; n++ {
		if !seen[n] {
			t.Errorf("RollADie() never returned %d in %d rolls; every number from 1 to 20 must be possible", n, rolls)
		}
	}
}

func TestWandEnergy(t *testing.T) {
	const tests = 250
	const bucketSize float64 = 0.8
	var got float64
	foundDifferent := false
	var last float64
	numBuckets := int(12.0 / bucketSize)
	buckets := make([]int, numBuckets)
	for i := range tests {
		got = GenerateWandEnergy()
		if got < 0.0 || got >= 12.0 {
			t.Fatalf("GenerateWandEnergy() out of range: %f", got)
		}
		if i > 0 && got != last {
			foundDifferent = true
		}
		buckets[int(got/bucketSize)]++
		last = got
	}
	if !foundDifferent {
		t.Fatalf("GenerateWandEnergy() always generates the same number: %f", got)
	}

	var low, high float64
	for i, v := range buckets {
		if v == 0 {
			low = float64(i) * bucketSize
			high = float64(i+1) * bucketSize
			break
		}
	}
	if high != 0.0 {
		t.Errorf("GenerateWandEnergy() results are not uniformly distributed. %.2f to %.2f should contain values.", low, high)
	}
}

func TestShuffleAnimals(t *testing.T) {
	const tests = 100
	animals := []string{"ant", "beaver", "cat", "dog", "elephant", "fox", "giraffe", "hedgehog"}
	foundDifferent := false
	var last []string
	var got []string
	for i := range tests {
		got = ShuffleAnimals()
		gotSorted := make([]string, len(got))
		copy(gotSorted, got)
		sort.Strings(gotSorted)
		if !slicesEqual(gotSorted, animals) {
			t.Fatalf("ShuffleAnimals() returns incorrect slice: %v", got)
		}
		if i > 0 && !foundDifferent && !slicesEqual(last, got) {
			foundDifferent = true
		}
		last = got
	}
	if !foundDifferent {
		t.Errorf("ShuffleAnimals() always generates the same slice: %v", got)
	}
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	size := len(a)
	for i := range size {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
