package main

import (
	"math"
	"slices"
	"testing"
)

// The registry is package state, filled by init functions before any test
// runs. These tests run one after another and do not register new names.

var wantNames = []string{"c-to-f", "f-to-c", "km-to-mi", "mi-to-km"}

func TestNames(t *testing.T) {
	got := Names()

	switch {
	case slices.Equal(got, wantNames):
		// correct
	case len(got) == 0:
		t.Fatalf("Names() = %q; want %q. Register the converters in init functions in length.go and "+
			"temperature.go, and make Register store them and Names return them.", got, wantNames)
	case slices.Equal(slices.Sorted(slices.Values(got)), wantNames):
		t.Fatalf("Names() = %q; want %q. The names are right but not sorted: sort them, because map "+
			"iteration order is random and init order depends on file names.", got, wantNames)
	default:
		t.Fatalf("Names() = %q; want %q", got, wantNames)
	}
}

func TestNamesReturnsCopy(t *testing.T) {
	first := Names()
	if len(first) == 0 {
		t.Skip("Names returns nothing yet; TestNames says why")
	}

	first[0] = "changed"

	if got := Names(); len(got) == 0 || got[0] == "changed" {
		t.Errorf("after changing the slice that Names returned, Names() = %q. "+
			"Return a new slice each time, so callers cannot change the registry through it.", got)
	}
}

func TestLookup(t *testing.T) {
	tests := []struct {
		name    string
		in, out float64
	}{
		{name: "c-to-f", in: 100, out: 212},
		{name: "c-to-f", in: -40, out: -40},
		{name: "f-to-c", in: 32, out: 0},
		{name: "km-to-mi", in: 1.609344, out: 1},
		{name: "mi-to-km", in: 10, out: 16.09344},
	}

	for _, tt := range tests {
		conv, ok := Lookup(tt.name)
		if !ok || conv == nil {
			t.Errorf("Lookup(%q) found no converter; want the one registered under that name", tt.name)
			continue
		}

		if got := conv(tt.in); math.Abs(got-tt.out) > 1e-9 {
			t.Errorf("Lookup(%q) converts %v to %v; want %v. Did you register the right function under this name?",
				tt.name, tt.in, got, tt.out)
		}
	}

	if conv, ok := Lookup("kelvin"); ok || conv != nil {
		t.Errorf(`Lookup("kelvin") found a converter (ok = %v); want nil, false for a name nobody registered`, ok)
	}
}

func TestRegisterPanics(t *testing.T) {
	negate := func(v float64) float64 { return -v }

	tests := []struct {
		name string
		reg  string
		conv Converter
	}{
		{name: "empty name", reg: "", conv: negate},
		{name: "nil converter", reg: "negate", conv: nil},
		{name: "name already registered", reg: "c-to-f", conv: negate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !panics(func() { Register(tt.reg, tt.conv) }) {
				t.Errorf("Register(%q, conv) returned normally; want a panic for %s", tt.reg, tt.name)
			}
		})
	}

	if conv, ok := Lookup("c-to-f"); ok && conv != nil && conv(100) != 212 {
		t.Errorf(`after a duplicate Register("c-to-f", ...), Lookup("c-to-f") converts 100 to %v; `+
			"want 212: a duplicate must not replace the first converter", conv(100))
	}

	if _, ok := Lookup("negate"); ok {
		t.Error(`Register("negate", nil) stored the name; check the arguments before storing`)
	}

	if _, ok := Lookup(""); ok {
		t.Error(`Register("", conv) stored the converter and then panicked; check the arguments before storing`)
	}
}

// panics reports whether f panics.
func panics(f func()) (panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()

	f()

	return false
}
