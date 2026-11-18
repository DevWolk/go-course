package main

import (
	"fmt"
	"testing"
)

func TestIPAddrIsStringer(t *testing.T) {
	if _, ok := any(IPAddr{}).(fmt.Stringer); !ok {
		t.Error("IPAddr does not implement fmt.Stringer: add a method func (ip IPAddr) String() string")
	}
}

func TestIPAddrString(t *testing.T) {
	for _, ip := range []IPAddr{
		{127, 0, 0, 1},
		{8, 8, 8, 8},
		{1, 2, 3, 4},
		{0, 0, 0, 0},
		{255, 255, 255, 255},
		{192, 168, 0, 10},
	} {
		want := fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
		if got := fmt.Sprint(ip); got != want {
			t.Errorf("fmt.Sprint(IPAddr{%d, %d, %d, %d}) = %q, want %q", ip[0], ip[1], ip[2], ip[3], got, want)
		}
	}
}
