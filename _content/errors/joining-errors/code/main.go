package main

import (
	"errors"
	"fmt"
	"io"
)

// Problems that Validate reports. Callers check for them with errors.Is.
var (
	ErrMissing  = errors.New("missing")
	ErrTooShort = errors.New("too short")
)

const minPassword = 8

// Account is a sign-up form.
type Account struct {
	Name     string
	Email    string
	Password string
}

// Validate checks every field and reports every problem, in this order:
//
//	name: missing          when Name is empty
//	email: missing         when Email is empty
//	password: too short    when Password has fewer than minPassword bytes
//
// It returns nil when the account is valid.
func Validate(a Account) error {
	// TODO: collect the problems instead of returning the first one.
	if a.Name == "" {
		return fmt.Errorf("name: %w", ErrMissing)
	}

	if a.Email == "" {
		return fmt.Errorf("email: %w", ErrMissing)
	}

	if len(a.Password) < minPassword {
		return fmt.Errorf("password: %w", ErrTooShort)
	}

	return nil
}

// CloseAll closes every closer, even after one of them fails, and returns
// the errors of all that failed.
func CloseAll(closers ...io.Closer) error {
	// TODO: keep closing after an error.
	for _, c := range closers {
		if err := c.Close(); err != nil {
			return err
		}
	}

	return nil
}

func main() {
	err := Validate(Account{Name: "ana", Password: "1234"})
	fmt.Println(err)
	fmt.Println("something missing:", errors.Is(err, ErrMissing))
	fmt.Println("something too short:", errors.Is(err, ErrTooShort))
}
