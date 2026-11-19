package main

import (
	"errors"
	"fmt"
)

// Errors that Reserve returns. Callers check for them with errors.Is.
var (
	ErrUnknownItem = errors.New("unknown item")
	ErrOutOfStock  = errors.New("out of stock")
)

// Reserve takes qty units of item out of stock.
//
// When stock has no such item, the error matches ErrUnknownItem. When fewer
// than qty units are left, it matches ErrOutOfStock. Both messages name the
// item. On failure stock is not changed.
func Reserve(stock map[string]int, item string, qty int) error {
	have, ok := stock[item]
	if !ok {
		return ErrUnknownItem // TODO: name the item in the message
	}

	if have < qty {
		return fmt.Errorf("only %d left", have) // TODO: name the item, keep ErrOutOfStock in the chain
	}

	stock[item] = have - qty

	return nil
}

// StatusCode picks the HTTP status code for an error from Reserve.
func StatusCode(err error) int {
	switch {
	case err == nil:
		return 200 // OK
	case err == ErrUnknownItem: // TODO: this misses wrapped errors
		return 404 // Not Found
	case err == ErrOutOfStock:
		return 409 // Conflict
	default:
		return 500 // Internal Server Error
	}
}

func main() {
	stock := map[string]int{"apple": 3}

	for _, item := range []string{"apple", "apple", "kiwi"} {
		err := Reserve(stock, item, 2)
		fmt.Println(StatusCode(err), err)
	}
}
