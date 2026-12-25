package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

var errFetch = errors.New("fetch failed")

// pager is a fake paginated source. It serves pages[0] as page 1 and so on,
// fails with errFetch on page failOn (0 means never), and records every page
// it was asked for.
type pager struct {
	t         *testing.T
	pages     [][]string
	failOn    int
	requested []int
}

func (p *pager) fetch(page int) ([]string, bool, error) {
	p.requested = append(p.requested, page)

	if len(p.requested) > 20 {
		p.t.Fatalf("All requested more than 20 pages (%v). Stop when more is false, when fetch fails, and when yield returns false.",
			p.requested)
	}

	if page == p.failOn {
		return []string{"item from a failed request"}, true, errFetch
	}

	if page < 1 || page > len(p.pages) {
		p.t.Errorf("All requested page %d; the source has pages 1 to %d and said so with more = false", page, len(p.pages))
		return nil, false, nil
	}

	return p.pages[page-1], page < len(p.pages), nil
}

// result is one pair that All yielded.
type result struct {
	item string
	err  error
}

func (r result) String() string {
	if r.err != nil {
		return fmt.Sprintf("(%q, %q)", r.item, r.err)
	}

	return fmt.Sprintf("%q", r.item)
}

func TestAll(t *testing.T) {
	threePages := [][]string{{"a", "b"}, {"c"}, {"d", "e"}}

	tests := []struct {
		name          string
		pages         [][]string
		failOn        int
		take          int      // yield returns false after this many pairs; 0 means never
		wantItems     []string // items yielded with a nil error, in order
		wantErr       bool     // whether the last pair carries an error
		wantRequested []int
	}{
		{name: "three pages", pages: threePages, wantItems: []string{"a", "b", "c", "d", "e"}, wantRequested: []int{1, 2, 3}},
		{name: "one page", pages: [][]string{{"a"}}, wantItems: []string{"a"}, wantRequested: []int{1}},
		{name: "no items", pages: [][]string{{}}, wantItems: nil, wantRequested: []int{1}},
		{
			name: "empty page in the middle", pages: [][]string{{"a"}, {}, {"b"}},
			wantItems: []string{"a", "b"}, wantRequested: []int{1, 2, 3},
		},
		{
			name: "error on page 1", pages: threePages, failOn: 1,
			wantItems: nil, wantErr: true, wantRequested: []int{1},
		},
		{
			name: "error on page 2", pages: threePages, failOn: 2,
			wantItems: []string{"a", "b"}, wantErr: true, wantRequested: []int{1, 2},
		},
		{
			name: "break on the first item", pages: threePages, take: 1,
			wantItems: []string{"a"}, wantRequested: []int{1},
		},
		{
			name: "break on the last item of page 1", pages: threePages, take: 2,
			wantItems: []string{"a", "b"}, wantRequested: []int{1},
		},
		{
			name: "break on page 3", pages: threePages, take: 4,
			wantItems: []string{"a", "b", "c", "d"}, wantRequested: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &pager{t: t, pages: tt.pages, failOn: tt.failOn}

			var got []result

			stopped := false
			afterStop := 0

			// Call the iterator by hand, so that a call after yield returned
			// false is counted instead of causing a panic.
			All(p.fetch)(func(item string, err error) bool {
				if stopped {
					afterStop++
				}

				got = append(got, result{item, err})
				stopped = tt.take > 0 && len(got) >= tt.take

				return !stopped
			})

			checkResults(t, got, tt.wantItems, tt.wantErr, tt.failOn)

			if afterStop > 0 {
				t.Errorf("yield returned false after %d pairs, but All yielded %d more. Return as soon as yield returns false.",
					tt.take, afterStop)
			}

			if !slices.Equal(p.requested, tt.wantRequested) {
				t.Errorf("All requested pages %v; want %v. Request a page only when the loop needs its first item, "+
					"and none after an error or after yield returns false.", p.requested, tt.wantRequested)
			}
		})
	}
}

func checkResults(t *testing.T, got []result, wantItems []string, wantErr bool, failOn int) {
	t.Helper()

	var items []string

	for i, r := range got {
		last := i == len(got)-1
		if r.err == nil {
			items = append(items, r.item)
			continue
		}

		if !last {
			t.Errorf("All yielded %v and then went on; after an error it should stop", got)
			return
		}
	}

	if !slices.Equal(items, wantItems) {
		t.Errorf("All yielded the items %q; want %q (all pairs: %v)", items, wantItems, got)
	}

	var lastErr error
	if len(got) > 0 {
		lastErr = got[len(got)-1].err
	}

	switch {
	case !wantErr && lastErr != nil:
		t.Errorf("All yielded the error %q; want no error", lastErr)
	case wantErr && lastErr == nil:
		t.Errorf("All yielded %v; want the items and then one pair with the fetch error", got)
	case wantErr && !errors.Is(lastErr, errFetch):
		t.Errorf("All yielded the error %q; errors.Is(err, errFetch) is false. Wrap the error from fetch with %%w.", lastErr)
	case wantErr && !strings.Contains(lastErr.Error(), fmt.Sprint("page ", failOn)):
		t.Errorf("All yielded the error %q; the message should name the page, as in \"page %d: ...\"", lastErr, failOn)
	case wantErr && got[len(got)-1].item != "":
		t.Errorf("All yielded the item %q with the error; want \"\": a failed request has no items", got[len(got)-1].item)
	}
}

// TestNoFetchBeforeRange checks that All itself requests nothing: the first
// request happens when a loop asks for the first item.
func TestNoFetchBeforeRange(t *testing.T) {
	p := &pager{t: t, pages: [][]string{{"a"}}}

	All(p.fetch)

	if len(p.requested) != 0 {
		t.Errorf("calling All requested pages %v before any loop ran; want none. Do the work inside the function you return.",
			p.requested)
	}
}

// TestSecondLoop checks that each loop over one iterator value starts a new
// walk from page 1.
func TestSecondLoop(t *testing.T) {
	p := &pager{t: t, pages: [][]string{{"a", "b"}, {"c"}}}
	seq := All(p.fetch)

	want := []string{"a", "b", "c"}

	for _, loop := range []string{"first", "second"} {
		p.requested = nil

		var got []string

		for item, err := range seq {
			if err != nil {
				t.Fatalf("%s loop over the same iterator: error %q; want none", loop, err)
			}

			got = append(got, item)
		}

		if !slices.Equal(got, want) || !slices.Equal(p.requested, []int{1, 2}) {
			t.Fatalf("%s loop over the same iterator: items %q from pages %v; want %q from pages [1 2]. "+
				"Declare the page number inside the function you return, so that each loop starts from page 1.",
				loop, got, p.requested, want)
		}
	}
}
