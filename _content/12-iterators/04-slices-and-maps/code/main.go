package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type watch struct {
	name    string
	battery int // percent
}

func main() {
	stock := map[string]int{"kiwi": 4, "apple": 7, "pear": 0, "fig": 2}

	// Map order is not specified, so print keys in a fixed order:
	// maps.Keys gives an iterator, slices.Sorted collects and sorts it.
	for _, name := range slices.Sorted(maps.Keys(stock)) {
		fmt.Println(name, stock[name])
	}

	// slices.Collect turns any iterator into a slice.
	counts := slices.Collect(maps.Values(stock))
	slices.Sort(counts)
	fmt.Println("counts:", counts)

	// maps.Collect builds a map from an iter.Seq2 of key-value pairs.
	// maps.All gives such pairs, so this copies stock (maps.Clone does the
	// same in one call).
	stockCopy := maps.Collect(maps.All(stock))
	stockCopy["kiwi"] = 0
	fmt.Println("kiwi in stock:", stock["kiwi"], "in the copy:", stockCopy["kiwi"])

	// slices.All yields index-value pairs; with maps.Collect that is a map
	// from position to value.
	byPos := maps.Collect(slices.All([]string{"a", "b", "c"}))
	fmt.Println("byPos[1]:", byPos[1])

	// slices.Backward walks a slice from the end without copying it.
	for i, s := range slices.Backward([]string{"first", "second", "third"}) {
		fmt.Print(i, ":", s, " ")
	}

	fmt.Println()

	// strings.SplitSeq splits lazily: no slice of parts is built.
	for part := range strings.SplitSeq("GARMIN/Apps/Logs", "/") {
		fmt.Print("[", part, "] ")
	}

	fmt.Println()

	// The slices package also has functions on plain slices that do not
	// involve iterators: SortFunc, Index, Contains and others.
	watches := []watch{{"fenix", 64}, {"forerunner", 12}, {"venu", 88}}
	slices.SortFunc(watches, func(a, b watch) int {
		return cmp.Compare(a.battery, b.battery)
	})
	fmt.Println("lowest battery first:", watches)

	names := []string{"fenix", "forerunner", "venu"}
	fmt.Println("index of venu:", slices.Index(names, "venu"))
	fmt.Println("contains epix:", slices.Contains(names, "epix"))
	fmt.Println("any name longer than 8:", slices.ContainsFunc(names, func(s string) bool { return len(s) > 8 }))

	// slices.Values turns a slice into an iter.Seq, for functions that
	// take one, such as slices.Sorted.
	fmt.Println("sorted copy:", slices.Sorted(slices.Values([]int{3, 1, 2})))
}
