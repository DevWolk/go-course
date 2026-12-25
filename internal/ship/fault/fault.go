// Package fault sorts the errors that a request itself causes. A container
// says once what kind of error it returns, and each interface answers a kind
// in its own way: the HTTP API with a status, the command line with a hint.
package fault

import "errors"

// Kind is what is wrong with a request.
type Kind int

// Kinds of errors. Internal is every error that names no other kind: the
// request was fine and the course failed.
const (
	Internal    Kind = iota
	Invalid          // the lesson cannot do what was asked
	NotFound         // there is no such thing
	Forbidden        // the learner may not change it
	Conflict         // something else is in the way at the moment
	Unavailable      // the course is stopping
)

// Error is an error of a known kind.
type Error struct {
	kind Kind
	text string
}

// New returns an error of the given kind. Containers keep it in a variable,
// so that errors.Is recognises it.
func New(kind Kind, text string) *Error { return &Error{kind: kind, text: text} }

func (e *Error) Error() string { return e.text }

// KindOf returns the kind of err, or of the error it wraps.
func KindOf(err error) Kind {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.kind
	}

	return Internal
}
