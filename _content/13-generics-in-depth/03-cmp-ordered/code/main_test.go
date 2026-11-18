package main

import (
	"cmp"
	"testing"
)

// maxCase is one row of a Max table. The test helper is generic too, so the
// same checks run for ints, strings and Celsius.
type maxCase[T cmp.Ordered] struct {
	name   string
	in     []T
	want   T
	wantOK bool
	hint   string
}

func checkMax[T cmp.Ordered](t *testing.T, cases []maxCase[T]) {
	t.Helper()

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Max(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Max(%v) = %v, %v; want %v, %v%s", tt.in, got, ok, tt.want, tt.wantOK, tt.hint)
			}
		})
	}
}

func TestMax(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		checkMax(t, []maxCase[int]{
			{name: "largest in the middle", in: []int{3, 9, 4}, want: 9, wantOK: true},
			{name: "largest first", in: []int{9, 3, 4}, want: 9, wantOK: true},
			{name: "largest last", in: []int{3, 4, 9}, want: 9, wantOK: true},
			{name: "all negative", in: []int{-7, -2, -5}, want: -2, wantOK: true,
				hint: ". Start from the first element, not from the zero value."},
			{name: "one element", in: []int{5}, want: 5, wantOK: true},
			{name: "empty", in: nil, want: 0, wantOK: false,
				hint: ". For an empty slice return the zero value of T and false."},
		})
	})

	t.Run("string", func(t *testing.T) {
		checkMax(t, []maxCase[string]{
			{name: "words", in: []string{"pear", "apple", "plum"}, want: "plum", wantOK: true},
			{name: "empty", in: []string{}, want: "", wantOK: false},
		})
	})

	t.Run("Celsius", func(t *testing.T) {
		checkMax(t, []maxCase[Celsius]{
			{name: "below zero", in: []Celsius{-3.5, -10, -1.25}, want: -1.25, wantOK: true,
				hint: ". Start from the first element, not from the zero value."},
			{name: "week", in: []Celsius{22.5, 18, 21}, want: 22.5, wantOK: true},
		})
	})
}

func TestMinBy(t *testing.T) {
	readings := []Reading{
		{"kitchen", 22.5},
		{"office", 21},
		{"bedroom", 18},
		{"hall", 18},
	}

	byTemp := func(r Reading) Celsius { return r.Temp }
	byRoom := func(r Reading) string { return r.Room }

	tests := []struct {
		name   string
		in     []Reading
		key    func(Reading) Celsius
		want   Reading
		wantOK bool
		hint   string
	}{
		{name: "coldest room, first of a tie", in: readings, key: byTemp, want: Reading{"bedroom", 18}, wantOK: true,
			hint: ". bedroom and hall are both 18: keep the first, and replace it only when a key is strictly smaller"},
		{name: "warmest room via a negated key", in: readings, key: func(r Reading) Celsius { return -r.Temp },
			want: Reading{"kitchen", 22.5}, wantOK: true},
		{name: "one reading", in: readings[:1], key: byTemp, want: Reading{"kitchen", 22.5}, wantOK: true},
		{name: "empty", in: nil, key: byTemp, want: Reading{}, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := MinBy(tt.in, tt.key)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("MinBy(%v) = %v, %v; want %v, %v%s", tt.in, got, ok, tt.want, tt.wantOK, tt.hint)
			}
		})
	}

	t.Run("string key", func(t *testing.T) {
		got, ok := MinBy(readings, byRoom)
		if got != (Reading{"bedroom", 18}) || !ok {
			t.Errorf("MinBy(readings, byRoom) = %v, %v; want {bedroom 18}, true", got, ok)
		}
	})

	t.Run("shortest word", func(t *testing.T) {
		words := []string{"kiwi", "fig", "pear", "yam"}

		got, ok := MinBy(words, func(w string) int { return len(w) })
		if got != "fig" || !ok {
			t.Errorf("MinBy(%q, len) = %q, %v; want \"fig\", true (the first of the shortest words)", words, got, ok)
		}
	})
}

// Bytes is a named type with underlying type int64.
type Bytes int64

func TestSumBy(t *testing.T) {
	readings := []Reading{{"kitchen", 22.5}, {"bedroom", 18}, {"office", 21}, {"hall", 18}}

	t.Run("Celsius", func(t *testing.T) {
		if got := SumBy(readings, func(r Reading) Celsius { return r.Temp }); got != 79.5 {
			t.Errorf("SumBy(readings, temp) = %v; want 79.5", got)
		}
	})

	t.Run("negative Celsius", func(t *testing.T) {
		in := []Reading{{"porch", -1.5}, {"shed", 2.25}}
		if got := SumBy(in, func(r Reading) Celsius { return r.Temp }); got != 0.75 {
			t.Errorf("SumBy(%v, temp) = %v; want 0.75", in, got)
		}
	})

	t.Run("int", func(t *testing.T) {
		if got := SumBy(readings, func(r Reading) int { return len(r.Room) }); got != 24 {
			t.Errorf("SumBy(readings, len of room name) = %d; want 24", got)
		}
	})

	t.Run("named int64", func(t *testing.T) {
		files := []string{"a.fit", "b.fit"}
		size := map[string]Bytes{"a.fit": 1 << 40, "b.fit": 512}

		if got := SumBy(files, func(name string) Bytes { return size[name] }); got != 1<<40+512 {
			t.Errorf("SumBy(files, size) = %d; want %d", got, Bytes(1<<40+512))
		}
	})

	t.Run("empty", func(t *testing.T) {
		if got := SumBy([]Reading{}, func(r Reading) Celsius { return r.Temp }); got != 0 {
			t.Errorf("SumBy(empty) = %v; want 0", got)
		}
	})
}
