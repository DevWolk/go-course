package main

import "testing"

func TestSet(t *testing.T) {
	tests := []struct {
		p, flags, want uint8
	}{
		{0, Read, 0b001},
		{Read, Write, 0b011},
		{Read | Write, Write, 0b011}, // already set
		{Read, Read | Execute, 0b101},
		{0b1000_0000, Read, 0b1000_0001},
	}

	for _, tt := range tests {
		if got := Set(tt.p, tt.flags); got != tt.want {
			t.Errorf("Set(%08b, %08b) = %08b, want %08b: a bit is 1 when it is 1 in p or in flags", tt.p, tt.flags, got, tt.want)
		}
	}
}

func TestClear(t *testing.T) {
	tests := []struct {
		p, flags, want uint8
	}{
		{Read | Write, Write, 0b001},
		{Read, Write, 0b001}, // already cleared
		{Read | Write | Execute, Read | Execute, 0b010},
		{0b1111_1111, Read, 0b1111_1110},
		{0, Read, 0},
	}

	for _, tt := range tests {
		if got := Clear(tt.p, tt.flags); got != tt.want {
			t.Errorf("Clear(%08b, %08b) = %08b, want %08b: a bit is 1 when it is 1 in p and 0 in flags", tt.p, tt.flags, got, tt.want)
		}
	}
}

func TestToggle(t *testing.T) {
	tests := []struct {
		p, flags, want uint8
	}{
		{Read | Write, Write, 0b001},
		{Read, Write, 0b011},
		{Read | Write, Write | Execute, 0b101},
		{0b1010_1010, 0b1111_1111, 0b0101_0101},
	}

	for _, tt := range tests {
		if got := Toggle(tt.p, tt.flags); got != tt.want {
			t.Errorf("Toggle(%08b, %08b) = %08b, want %08b: a bit is 1 when p and flags differ there", tt.p, tt.flags, got, tt.want)
		}
	}
}

func TestHas(t *testing.T) {
	tests := []struct {
		p, flags uint8
		want     bool
	}{
		{Read | Write, Write, true},
		{Read | Write, Execute, false},
		{Read | Execute, Read | Execute, true},
		{Read | Write | Execute, Read | Execute, true}, // other bits do not matter
		{Read, Read | Write, false},                    // one of the two is missing
		{0, Read, false},
	}

	for _, tt := range tests {
		if got := Has(tt.p, tt.flags); got != tt.want {
			t.Errorf("Has(%08b, %08b) = %v, want %v: all bits of flags must be set in p, and other bits of p do not matter", tt.p, tt.flags, got, tt.want)
		}
	}
}

func TestSplit(t *testing.T) {
	tests := []struct {
		b, high, low uint8
	}{
		{0b1010_0011, 0b1010, 0b0011},
		{0b0000_1111, 0, 15},
		{0b1111_0000, 15, 0},
		{0b0001_0010, 1, 2},
	}

	for _, tt := range tests {
		if high, low := Split(tt.b); high != tt.high || low != tt.low {
			t.Errorf("Split(%08b) = %04b, %04b, want %04b, %04b: move the upper bits down, and use a mask for the lower ones", tt.b, high, low, tt.high, tt.low)
		}
	}
}
