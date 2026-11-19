package main

import (
	"errors"
	"fmt"
	"iter"
)

// FetchFunc returns one page of results. Pages are numbered from 1. more
// reports whether there is a page after this one. When err is not nil, the
// other results are not used.
type FetchFunc func(page int) (items []string, more bool, err error)

// All returns an iterator over the items of every page, in order.
//
// It requests page 1 when the loop asks for the first item, and each later
// page only when the loop has taken every item of the page before it. When
// fetch fails, All yields "" and the error, wrapped with the page number, and
// stops. When the loop stops, All requests no more pages.
func All(fetch FetchFunc) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for page := 1; ; page++ {
			items, more, err := fetch(page)
			if err != nil {
				yield("", fmt.Errorf("page %d: %w", page, err))
				return
			}

			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}

			if !more {
				return
			}
		}
	}
}

func main() {
	pages := [][]string{{"fenix", "forerunner"}, {"venu"}, {"instinct"}}

	fetch := func(page int) ([]string, bool, error) {
		fmt.Println("  fetching page", page)

		if page == 3 {
			return nil, false, errors.New("connection reset")
		}

		return pages[page-1], page < len(pages), nil
	}

	for item, err := range All(fetch) {
		if err != nil {
			fmt.Println("error:", err)
			break
		}

		fmt.Println(item)
	}

	fmt.Println("first item only:")

	for item := range All(fetch) {
		fmt.Println(item)
		break
	}
}
