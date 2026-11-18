package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

// Summary describes a stock line, such as "apples: 3 left (50.0% of capacity)".
func Summary(name string, count int, ratio float64) string {
	return fmt.Sprintf("%s: %d left (%.1f%% of capacity)", name, count, ratio*100)
}

// Label returns the label of shelf n, such as "shelf-7".
func Label(n int) string {
	return "shelf-" + strconv.Itoa(n)
}

// FailedPath returns the path of the *fs.PathError in err's chain, or "" when
// there is none.
func FailedPath(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Path
	}

	return ""
}

func main() {
	fmt.Println(Summary("apples", 3, 0.5))
	fmt.Println(Label(7))

	_, err := os.Open("no-such-file.txt")
	fmt.Println(FailedPath(fmt.Errorf("load stock: %w", err)))
}
