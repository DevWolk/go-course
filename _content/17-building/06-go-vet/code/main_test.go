package main

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

func TestSummary(t *testing.T) {
	tests := []struct {
		name  string
		count int
		ratio float64
		want  string
	}{
		{name: "apples", count: 3, ratio: 0.5, want: "apples: 3 left (50.0% of capacity)"},
		{name: "pears", count: 0, ratio: 0, want: "pears: 0 left (0.0% of capacity)"},
	}

	for _, tt := range tests {
		got := Summary(tt.name, tt.count, tt.ratio)
		if got != tt.want {
			t.Errorf("Summary(%q, %d, %v) = %q; want %q. Each verb must match the type of its argument.",
				tt.name, tt.count, tt.ratio, got, tt.want)
		}
	}
}

func TestLabel(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{n: 7, want: "shelf-7"},
		{n: 65, want: "shelf-65"},
		{n: 120, want: "shelf-120"},
	}

	for _, tt := range tests {
		got := Label(tt.n)
		if got != tt.want {
			t.Errorf("Label(%d) = %q; want %q. string(n) makes the character with code n, not decimal digits.",
				tt.n, got, tt.want)
		}
	}
}

func TestFailedPath(t *testing.T) {
	pathErr := &fs.PathError{Op: "open", Path: "stock.csv", Err: fs.ErrNotExist}

	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "path error", err: pathErr, want: "stock.csv"},
		{name: "wrapped path error", err: fmt.Errorf("load stock: %w", pathErr), want: "stock.csv"},
		{name: "other error", err: errors.New("disk full"), want: ""},
		{name: "nil", err: nil, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("FailedPath(%v) panicked: %v. errors.As needs a pointer to the variable it fills.", tt.err, r)
				}
			}()

			if got := FailedPath(tt.err); got != tt.want {
				t.Errorf("FailedPath(%v) = %q; want %q", tt.err, got, tt.want)
			}
		})
	}
}
