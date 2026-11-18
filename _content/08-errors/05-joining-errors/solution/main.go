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
	var errs []error

	if a.Name == "" {
		errs = append(errs, fmt.Errorf("name: %w", ErrMissing))
	}

	if a.Email == "" {
		errs = append(errs, fmt.Errorf("email: %w", ErrMissing))
	}

	if len(a.Password) < minPassword {
		errs = append(errs, fmt.Errorf("password: %w", ErrTooShort))
	}

	return errors.Join(errs...) // nil when errs is empty
}

// CloseAll closes every closer, even after one of them fails, and returns
// the errors of all that failed.
func CloseAll(closers ...io.Closer) error {
	var errs []error

	for _, c := range closers {
		errs = append(errs, c.Close()) // errors.Join drops the nil ones
	}

	return errors.Join(errs...)
}

func main() {
	err := Validate(Account{Name: "ana", Password: "1234"})
	fmt.Println(err)
	fmt.Println("something missing:", errors.Is(err, ErrMissing))
	fmt.Println("something too short:", errors.Is(err, ErrTooShort))
}
