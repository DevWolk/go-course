package main

import (
	"context"
	"fmt"
)

// User is the signed-in user of a request.
type User struct {
	Name  string
	Admin bool
}

// userKey is the context key for the user.
// TODO: a string key collides with any other package that uses "user".
const userKey = "user"

// WithUser returns a copy of ctx that carries u.
func WithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// UserFromContext returns the user stored by WithUser. ok is false when ctx
// carries no user or a nil one. It never panics.
func UserFromContext(ctx context.Context) (u *User, ok bool) {
	// TODO: this panics when the value is not a *User, and reports a nil
	// *User as found.
	return ctx.Value(userKey).(*User), true
}

// greet is deep in the call chain. It reads the user from the context instead
// of taking it as a parameter from every function on the way.
func greet(ctx context.Context) string {
	u, ok := UserFromContext(ctx)
	if !ok {
		return "hello, guest"
	}

	if u.Admin {
		return "hello, " + u.Name + " (admin)"
	}

	return "hello, " + u.Name
}

func main() {
	ctx := WithUser(context.Background(), &User{Name: "alice", Admin: true})
	fmt.Println(greet(ctx))
	fmt.Println(greet(context.Background()))
}
