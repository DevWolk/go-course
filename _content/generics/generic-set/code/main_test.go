package main

import (
	"slices"
	"strconv"
	"testing"
)

func TestZeroValue(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("a zero Set panicked: %v. "+
				"The zero Set has a nil map; in Add, create the map with make when s.items is nil.", r)
		}
	}()

	var s Set[string]

	if s.Has("run") || s.Len() != 0 {
		t.Fatalf("zero Set: Has(\"run\") = %v, Len() = %d; want false, 0", s.Has("run"), s.Len())
	}

	s.Add("run")

	if !s.Has("run") || s.Len() != 1 {
		t.Errorf("after Add(\"run\") on a zero Set: Has(\"run\") = %v, Len() = %d; want true, 1", s.Has("run"), s.Len())
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		add     []string
		want    []string
		missing []string
	}{
		{name: "one value", add: []string{"run"}, want: []string{"run"}, missing: []string{"swim"}},
		{name: "distinct values", add: []string{"run", "bike", "swim"}, want: []string{"bike", "run", "swim"}, missing: []string{"row"}},
		{name: "duplicates kept once", add: []string{"run", "run", "bike", "run"}, want: []string{"bike", "run"}, missing: []string{""}},
		{name: "empty string is a value", add: []string{""}, want: []string{""}, missing: []string{"run"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New[string]()
			for _, v := range tt.add {
				s.Add(v)
			}

			if s.Len() != len(tt.want) {
				t.Errorf("after adding %q: Len() = %d; want %d", tt.add, s.Len(), len(tt.want))
			}

			for _, v := range tt.want {
				if !s.Has(v) {
					t.Errorf("after adding %q: Has(%q) = false; want true", tt.add, v)
				}
			}

			for _, v := range tt.missing {
				if s.Has(v) {
					t.Errorf("after adding %q: Has(%q) = true; want false", tt.add, v)
				}
			}
		})
	}
}

func TestNew(t *testing.T) {
	s := New(3, 1, 3, 2)
	if s.Len() != 3 || !s.Has(1) || !s.Has(2) || !s.Has(3) {
		t.Errorf("New(3, 1, 3, 2): Len() = %d, Has(1/2/3) = %v/%v/%v; want 3, true/true/true. "+
			"New must add every item it is given.", s.Len(), s.Has(1), s.Has(2), s.Has(3))
	}

	if e := New[int](); e.Len() != 0 || e.Has(0) {
		t.Errorf("New[int](): Len() = %d, Has(0) = %v; want 0, false", e.Len(), e.Has(0))
	}
}

type point struct{ X, Y int }

func TestStructValues(t *testing.T) {
	s := New(point{0, 0}, point{1, 2})
	s.Add(point{1, 2})

	if s.Len() != 2 || !s.Has(point{1, 2}) || s.Has(point{2, 1}) {
		t.Errorf("Set[point] with {0 0} and {1 2}: Len() = %d, Has({1 2}) = %v, Has({2 1}) = %v; want 2, true, false",
			s.Len(), s.Has(point{1, 2}), s.Has(point{2, 1}))
	}
}

func TestSorted(t *testing.T) {
	t.Run("ints", func(t *testing.T) {
		got := Sorted(New(5, -1, 3, 5, 0))
		if want := []int{-1, 0, 3, 5}; !slices.Equal(got, want) {
			t.Errorf("Sorted(New(5, -1, 3, 5, 0)) = %v; want %v", got, want)
		}
	})

	t.Run("strings", func(t *testing.T) {
		got := Sorted(New("swim", "bike", "run"))
		if want := []string{"bike", "run", "swim"}; !slices.Equal(got, want) {
			t.Errorf("Sorted(New(\"swim\", \"bike\", \"run\")) = %q; want %q", got, want)
		}
	})

	t.Run("empty", func(t *testing.T) {
		var s Set[string]
		if got := Sorted(&s); len(got) != 0 {
			t.Errorf("Sorted(zero Set) = %q; want no values", got)
		}
	})

	t.Run("result is a copy", func(t *testing.T) {
		s := New("a", "b")
		got := Sorted(s)

		if len(got) != 2 {
			t.Fatalf("Sorted(New(\"a\", \"b\")) = %q; want [\"a\" \"b\"]", got)
		}

		got[0] = "z"

		if !s.Has("a") || s.Has("z") {
			t.Error("changing the slice from Sorted changed the set; Sorted must return a new slice")
		}
	})
}

func TestMap(t *testing.T) {
	lengths := New("run", "bike", "swim").Map(func(tag string) int { return len(tag) })
	if lengths == nil || lengths.Len() != 2 || !lengths.Has(3) || !lengths.Has(4) {
		t.Errorf(`New("run", "bike", "swim").Map(len) should hold 3 and 4, one copy each`)
	}

	var empty Set[int]
	if got := empty.Map(strconv.Itoa); got == nil || got.Len() != 0 {
		t.Errorf("Map on the zero Set should return an empty set")
	}
}
