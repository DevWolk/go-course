package main

type PuzzleDetails struct {
	Pieces      int
	Border      int
	Inside      int
	Rows        int
	Columns     int
	AspectRatio float64
	Format      string
}

func JigsawData(details PuzzleDetails) (PuzzleDetails, error) {
	return PuzzleDetails{}, nil // TODO: implement
}
