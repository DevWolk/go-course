package main

import (
	"maps"
	"slices"
	"strconv"
	"testing"
)

func TestMap(t *testing.T) {
	t.Run("int to string", func(t *testing.T) {
		got := Map([]int{1, 20, -3}, strconv.Itoa)
		if want := []string{"1", "20", "-3"}; !slices.Equal(got, want) {
			t.Errorf("Map([1 20 -3], strconv.Itoa) = %q; want %q", got, want)
		}
	})

	t.Run("string to length", func(t *testing.T) {
		got := Map([]string{"run", "bike", ""}, func(s string) int { return len(s) })
		if want := []int{3, 4, 0}; !slices.Equal(got, want) {
			t.Errorf("Map([run bike \"\"], len) = %v; want %v", got, want)
		}
	})

	t.Run("struct field", func(t *testing.T) {
		week := []activity{{"run", 10}, {"bike", 42}}

		got := Map(week, func(a activity) float64 { return a.Km })
		if want := []float64{10, 42}; !slices.Equal(got, want) {
			t.Errorf("Map(week, km) = %v; want %v", got, want)
		}
	})

	t.Run("empty", func(t *testing.T) {
		if got := Map([]int{}, strconv.Itoa); len(got) != 0 {
			t.Errorf("Map(empty slice) = %q; want an empty result", got)
		}
	})

	t.Run("calls f once per element, in order", func(t *testing.T) {
		var calls []int

		Map([]int{5, 6, 7}, func(n int) bool {
			calls = append(calls, n)
			return true
		})

		if want := []int{5, 6, 7}; !slices.Equal(calls, want) {
			t.Errorf("Map([5 6 7], f) called f with %v; want %v", calls, want)
		}
	})
}

func TestReduce(t *testing.T) {
	tests := []struct {
		name   string
		reduce func() any
		want   any
	}{
		{
			name:   "sum",
			reduce: func() any { return Reduce([]int{1, 2, 3, 4}, 0, func(acc, n int) int { return acc + n }) },
			want:   10,
		},
		{
			name:   "init is the starting value",
			reduce: func() any { return Reduce([]int{1, 2}, 100, func(acc, n int) int { return acc + n }) },
			want:   103,
		},
		{
			name:   "left to right: (((10 - 1) - 2) - 3)",
			reduce: func() any { return Reduce([]int{1, 2, 3}, 10, func(acc, n int) int { return acc - n }) },
			want:   4,
		},
		{
			name: "accumulator of another type",
			reduce: func() any {
				return Reduce([]string{"run", "bike"}, 0, func(acc int, s string) int { return acc + len(s) })
			},
			want: 7,
		},
		{
			name:   "order of elements",
			reduce: func() any { return Reduce([]string{"a", "b", "c"}, ">", func(acc, s string) string { return acc + s }) },
			want:   ">abc",
		},
		{
			name:   "empty returns init",
			reduce: func() any { return Reduce([]int{}, 42, func(acc, n int) int { return acc + n }) },
			want:   42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.reduce(); got != tt.want {
				t.Errorf("Reduce returned %v; want %v. Start with acc = init and set acc = f(acc, e) for each e, in order.",
					got, tt.want)
			}
		})
	}
}

func TestGroupBy(t *testing.T) {
	t.Run("by first letter", func(t *testing.T) {
		words := []string{"bike", "run", "bus", "row", "boat"}

		got := GroupBy(words, func(w string) string { return w[:1] })
		want := map[string][]string{
			"b": {"bike", "bus", "boat"},
			"r": {"run", "row"},
		}

		// slices.Equal is generic; its type argument is inferred from got.
		if !maps.EqualFunc(got, want, slices.Equal) {
			t.Errorf("GroupBy(%q, first letter) = %q; want %q (each group in input order)", words, got, want)
		}
	})

	t.Run("int keys", func(t *testing.T) {
		words := []string{"run", "bike", "swim", "row"}

		got := GroupBy(words, func(w string) int { return len(w) })
		want := map[int][]string{3: {"run", "row"}, 4: {"bike", "swim"}}

		if !maps.EqualFunc(got, want, slices.Equal) {
			t.Errorf("GroupBy(%q, len) = %v; want %v", words, got, want)
		}
	})

	t.Run("structs", func(t *testing.T) {
		week := []activity{{"run", 10}, {"bike", 42}, {"run", 5.5}}

		got := GroupBy(week, func(a activity) string { return a.Sport })
		want := map[string][]activity{
			"run":  {{"run", 10}, {"run", 5.5}},
			"bike": {{"bike", 42}},
		}

		if !maps.EqualFunc(got, want, slices.Equal) {
			t.Errorf("GroupBy(week, sport) = %v; want %v", got, want)
		}
	})

	t.Run("empty", func(t *testing.T) {
		if got := GroupBy([]string{}, func(w string) int { return len(w) }); len(got) != 0 {
			t.Errorf("GroupBy(empty slice) = %v; want no groups", got)
		}
	})
}
