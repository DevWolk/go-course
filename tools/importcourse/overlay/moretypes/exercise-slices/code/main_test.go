package main

import "testing"

func TestPicSize(t *testing.T) {
	for _, size := range []struct{ dx, dy int }{{1, 1}, {3, 2}, {2, 5}, {256, 256}} {
		p := Pic(size.dx, size.dy)
		if len(p) != size.dy {
			t.Errorf("len(Pic(%d, %d)) = %d, want dy = %d rows", size.dx, size.dy, len(p), size.dy)
			continue
		}

		for y, row := range p {
			if len(row) != size.dx {
				t.Errorf("len(Pic(%d, %d)[%d]) = %d, want dx = %d values", size.dx, size.dy, y, len(row), size.dx)
				break
			}
		}
	}
}

func TestPicRowsAreSeparate(t *testing.T) {
	const dx, dy = 4, 3

	p := picOfSize(t, dx, dy)

	for y, row := range p {
		for x := range row {
			row[x] = uint8(y*dx + x)
		}
	}

	for y, row := range p {
		for x, v := range row {
			if v != uint8(y*dx+x) {
				t.Fatalf("writing to one row of Pic(%d, %d) changed row %d: rows share memory; allocate each row with make", dx, dy, y)
			}
		}
	}
}

func TestPicDrawsSomething(t *testing.T) {
	const dx, dy = 256, 256

	p := picOfSize(t, dx, dy)
	first := p[0][0]

	for _, row := range p {
		for _, v := range row {
			if v != first {
				return
			}
		}
	}

	t.Errorf("every value of Pic(%d, %d) is %d: compute each value from x and y, for example (x+y)/2, x*y or x^y", dx, dy, first)
}

// picOfSize returns Pic(dx, dy) and stops the test if its size is wrong.
func picOfSize(t *testing.T, dx, dy int) [][]uint8 {
	t.Helper()

	p := Pic(dx, dy)
	if len(p) != dy {
		t.Fatalf("Pic(%d, %d) has %d rows, want %d; see TestPicSize", dx, dy, len(p), dy)
	}

	for y, row := range p {
		if len(row) != dx {
			t.Fatalf("row %d of Pic(%d, %d) has %d values, want %d; see TestPicSize", y, dx, dy, len(row), dx)
		}
	}

	return p
}
