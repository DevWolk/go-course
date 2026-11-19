package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		account Account
		want    []string // the lines of the error message; nil means no error
	}{
		{
			name:    "valid",
			account: Account{Name: "ana", Email: "ana@example.com", Password: "correct horse"},
		},
		{
			name:    "short password",
			account: Account{Name: "ana", Email: "ana@example.com", Password: "1234"},
			want:    []string{"password: too short"},
		},
		{
			name:    "no email and short password",
			account: Account{Name: "ana", Password: "1234"},
			want:    []string{"email: missing", "password: too short"},
		},
		{
			name:    "everything wrong",
			account: Account{},
			want:    []string{"name: missing", "email: missing", "password: too short"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.account)

			if tt.want == nil {
				if err != nil {
					t.Errorf("Validate(%+v) returned\n%v\nwant nil", tt.account, err)
				}

				return
			}

			if err == nil {
				t.Fatalf("Validate(%+v) returned nil; want\n%s", tt.account, strings.Join(tt.want, "\n"))
			}

			if got := strings.Split(err.Error(), "\n"); !slices.Equal(got, tt.want) {
				t.Errorf("Validate(%+v) returned:\n%v\nwant every problem, one per line:\n%s\n"+
					"Check every field before returning, then combine the errors with errors.Join.",
					tt.account, err, strings.Join(tt.want, "\n"))
			}
		})
	}
}

func TestValidateKeepsSentinels(t *testing.T) {
	err := Validate(Account{})

	for _, s := range []struct {
		name string
		err  error
	}{{"ErrMissing", ErrMissing}, {"ErrTooShort", ErrTooShort}} {
		if !errors.Is(err, s.err) {
			t.Errorf("Validate(Account{}) returned\n%v\nerrors.Is(err, %s) is false; "+
				"wrap each sentinel with %%w and join the errors with errors.Join", err, s.name)
		}
	}
}

func TestCloseAll(t *testing.T) {
	errDisk := errors.New("disk full")
	errNet := errors.New("connection reset")

	tests := []struct {
		name string
		errs []error // what each closer's Close returns
	}{
		{name: "no closers"},
		{name: "all succeed", errs: []error{nil, nil, nil}},
		{name: "the second fails", errs: []error{nil, errDisk, nil}},
		{name: "the first and the last fail", errs: []error{errDisk, nil, errNet}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakes := make([]*fakeCloser, len(tt.errs))
			closers := make([]io.Closer, len(tt.errs))

			for i, e := range tt.errs {
				fakes[i] = &fakeCloser{err: e}
				closers[i] = fakes[i]
			}

			err := CloseAll(closers...)

			for i, f := range fakes {
				if !f.closed {
					t.Errorf("closer %d of %d was never closed; keep closing after an error", i+1, len(fakes))
				}
			}

			if !slices.ContainsFunc(tt.errs, func(e error) bool { return e != nil }) && err != nil {
				t.Errorf("CloseAll returned %q; want nil when every Close succeeds", err)
			}

			for i, e := range tt.errs {
				if e != nil && !errors.Is(err, e) {
					t.Errorf("CloseAll returned %s, which does not include %q from closer %d; "+
						"return the errors of all closers that failed", describe(err), e, i+1)
				}
			}
		})
	}
}

type fakeCloser struct {
	err    error
	closed bool
}

func (f *fakeCloser) Close() error {
	f.closed = true

	return f.err
}

func describe(err error) string {
	if err == nil {
		return "nil"
	}

	return fmt.Sprintf("%q", err)
}
