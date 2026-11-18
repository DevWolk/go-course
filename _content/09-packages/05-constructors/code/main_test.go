package main

import (
	"math"
	"reflect"
	"testing"
)

// These tests use Temperature the way another package would: only through
// NewCelsius and the exported methods.

func TestFieldsAreUnexported(t *testing.T) {
	typ := reflect.TypeFor[Temperature]()

	for i := range typ.NumField() {
		if f := typ.Field(i); f.IsExported() {
			t.Errorf("Temperature has the exported field %s. Code in other packages could write "+
				"Temperature{%s: -500} and skip the checks in NewCelsius; make the field unexported.", f.Name, f.Name)
		}
	}
}

func TestNewCelsiusAccepts(t *testing.T) {
	tests := []struct {
		name       string
		c          float64
		fahrenheit float64
	}{
		{name: "freezing", c: 0, fahrenheit: 32},
		{name: "boiling", c: 100, fahrenheit: 212},
		{name: "minus forty", c: -40, fahrenheit: -40},
		{name: "absolute zero", c: AbsoluteZero, fahrenheit: -459.67},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			temp, err := NewCelsius(tt.c)
			if err != nil {
				t.Fatalf("NewCelsius(%v) returned error %q; want no error", tt.c, err)
			}

			if got := temp.Celsius(); math.Abs(got-tt.c) > 1e-9 {
				t.Errorf("NewCelsius(%v).Celsius() = %v; want %v", tt.c, got, tt.c)
			}

			if got := temp.Fahrenheit(); math.Abs(got-tt.fahrenheit) > 1e-9 {
				t.Errorf("NewCelsius(%v).Fahrenheit() = %v; want %v", tt.c, got, tt.fahrenheit)
			}
		})
	}
}

func TestNewCelsiusRejects(t *testing.T) {
	tests := []struct {
		name string
		c    float64
	}{
		{name: "below absolute zero", c: -300},
		{name: "just below absolute zero", c: AbsoluteZero - 0.01},
		{name: "negative infinity", c: math.Inf(-1)},
		{name: "positive infinity", c: math.Inf(1)},
		{name: "not a number", c: math.NaN()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			temp, err := NewCelsius(tt.c)
			if err == nil {
				t.Fatalf("NewCelsius(%v) returned no error; want an error, because a Temperature "+
					"must be a real temperature at or above absolute zero", tt.c)
			}

			if temp != (Temperature{}) {
				t.Errorf("NewCelsius(%v) returned %+v with its error; want the zero Temperature", tt.c, temp)
			}
		})
	}
}

func TestZeroValue(t *testing.T) {
	var zero Temperature

	if got := zero.Celsius(); math.Abs(got-AbsoluteZero) > 1e-9 {
		t.Errorf("Temperature{}.Celsius() = %v; want %v: the zero value should be absolute zero", got, AbsoluteZero)
	}
}
