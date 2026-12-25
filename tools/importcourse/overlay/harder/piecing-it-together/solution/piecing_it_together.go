package main

import "errors"

type PuzzleDetails struct {
	Pieces      int
	Border      int
	Inside      int
	Rows        int
	Columns     int
	AspectRatio float64
	Format      string
}

var (
	errInsufficient  = errors.New("Insufficient data")
	errContradictory = errors.New("Contradictory data")
)

// JigsawData tries the puzzles of every size that the known numbers allow and
// returns the one that fits all the known details.
func JigsawData(details PuzzleDetails) (PuzzleDetails, error) {
	largest := max(details.Pieces, details.Border, details.Inside, details.Rows, details.Columns)
	if largest == 0 {
		// Without a number, puzzles of any size fit, unless the ratio and the
		// format contradict each other.
		if details.AspectRatio != 0 && details.Format != "" && details.Format != format(details.AspectRatio) {
			return PuzzleDetails{}, errContradictory
		}
		return PuzzleDetails{}, errInsufficient
	}

	// A side is at most 2 longer than the largest known number, or longer by
	// the aspect ratio. One more makes room for a second puzzle that fits.
	limit := float64(largest + 3)
	switch ratio := details.AspectRatio; {
	case ratio > 1:
		limit *= ratio
	case ratio > 0:
		limit /= ratio
	}

	var found []PuzzleDetails
	for rows := 1; rows <= int(limit); rows++ {
		for columns := 1; columns <= int(limit); columns++ {
			p := puzzle(rows, columns)
			if p.exceeds(details) {
				break // more columns only add pieces
			}
			if p.fits(details) {
				found = append(found, p)
			}
		}
		if len(found) > 1 {
			return PuzzleDetails{}, errInsufficient
		}
	}
	if len(found) == 0 {
		return PuzzleDetails{}, errContradictory
	}
	return found[0], nil
}

// puzzle returns all the details of a puzzle of the given size.
func puzzle(rows, columns int) PuzzleDetails {
	p := PuzzleDetails{
		Pieces:      rows * columns,
		Inside:      max(rows-2, 0) * max(columns-2, 0),
		Rows:        rows,
		Columns:     columns,
		AspectRatio: float64(columns) / float64(rows),
	}
	p.Border = p.Pieces - p.Inside
	p.Format = format(p.AspectRatio)
	return p
}

// format returns the format of a puzzle with the given aspect ratio.
func format(ratio float64) string {
	switch {
	case ratio < 1:
		return "portrait"
	case ratio > 1:
		return "landscape"
	default:
		return "square"
	}
}

// exceeds reports whether one of p's numbers is larger than the known one.
func (p PuzzleDetails) exceeds(known PuzzleDetails) bool {
	over := func(n, known int) bool { return known != 0 && n > known }
	return over(p.Pieces, known.Pieces) || over(p.Border, known.Border) ||
		over(p.Inside, known.Inside) || over(p.Rows, known.Rows) || over(p.Columns, known.Columns)
}

// fits reports whether p agrees with every known detail.
func (p PuzzleDetails) fits(known PuzzleDetails) bool {
	same := func(n, known int) bool { return known == 0 || n == known }
	return same(p.Pieces, known.Pieces) && same(p.Border, known.Border) &&
		same(p.Inside, known.Inside) && same(p.Rows, known.Rows) && same(p.Columns, known.Columns) &&
		(known.AspectRatio == 0 || p.AspectRatio == known.AspectRatio) &&
		(known.Format == "" || p.Format == known.Format)
}
