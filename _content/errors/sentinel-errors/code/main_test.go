package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestReserve(t *testing.T) {
	tests := []struct {
		name     string
		item     string
		qty      int
		wantErr  error // the sentinel errors.Is must find; nil means success
		wantLeft int   // units of item left in stock afterwards
	}{
		{name: "enough stock", item: "apple", qty: 2, wantLeft: 1},
		{name: "the last units", item: "apple", qty: 3, wantLeft: 0},
		{name: "not enough stock", item: "apple", qty: 5, wantErr: ErrOutOfStock, wantLeft: 3},
		{name: "sold out", item: "pear", qty: 1, wantErr: ErrOutOfStock, wantLeft: 0},
		{name: "unknown item", item: "kiwi", qty: 1, wantErr: ErrUnknownItem, wantLeft: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := map[string]int{"apple": 3, "pear": 0}
			call := fmt.Sprintf("Reserve(stock, %q, %d)", tt.item, tt.qty)

			err := Reserve(stock, tt.item, tt.qty)

			switch {
			case tt.wantErr == nil && err != nil:
				t.Errorf("%s returned %q; want nil", call, err)
			case tt.wantErr != nil && err == nil:
				t.Errorf("%s returned nil; want an error that matches %s", call, sentinelName(tt.wantErr))
			case tt.wantErr != nil && !errors.Is(err, tt.wantErr):
				t.Errorf("%s returned %q; errors.Is(err, %s) is false. Wrap the sentinel with %%w.",
					call, err, sentinelName(tt.wantErr))
			}

			if err != nil && !strings.Contains(err.Error(), tt.item) {
				t.Errorf("%s returned %q; the message should name the item %q", call, err, tt.item)
			}

			if left := stock[tt.item]; left != tt.wantLeft {
				t.Errorf("after %s, stock[%q] = %d; want %d", call, tt.item, left, tt.wantLeft)
			}
		})
	}
}

func TestStatusCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
		hint string // shown when the result is wrong
	}{
		{name: "no error", err: nil, want: 200},
		{name: "unknown item", err: ErrUnknownItem, want: 404},
		{name: "out of stock", err: ErrOutOfStock, want: 409},
		{
			name: "unknown item with context",
			err:  fmt.Errorf("reserve kiwi: %w", ErrUnknownItem),
			want: 404,
			hint: "== only compares the outermost error; errors.Is also looks at the wrapped ones",
		},
		{
			name: "out of stock wrapped twice",
			err:  fmt.Errorf("checkout: %w", fmt.Errorf("reserve 5 apple: %w", ErrOutOfStock)),
			want: 409,
			hint: "== only compares the outermost error; errors.Is also looks at the wrapped ones",
		},
		{name: "another error", err: errors.New("database is down"), want: 500},
		{
			name: "same text, different error",
			err:  errors.New("out of stock"),
			want: 500,
			hint: "this error only has the same text; errors.Is compares errors, not messages",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StatusCode(tt.err)
			if got == tt.want {
				return
			}

			msg := fmt.Sprintf("StatusCode(%v) = %d; want %d", tt.err, got, tt.want)
			if tt.hint != "" {
				msg += ". Hint: " + tt.hint
			}

			t.Error(msg)
		})
	}
}

func sentinelName(err error) string {
	switch err {
	case ErrUnknownItem:
		return "ErrUnknownItem"
	case ErrOutOfStock:
		return "ErrOutOfStock"
	default:
		return fmt.Sprintf("%q", err)
	}
}
