package main

import (
	"context"
	"fmt"
	"testing"
)

// otherKey is how another package might store its own values.
type otherKey struct{}

func TestUserFromContext(t *testing.T) {
	alice := &User{Name: "alice"}

	tests := []struct {
		name   string
		ctx    func() context.Context
		want   *User
		wantOK bool
		hint   string
	}{
		{
			name:   "user stored with WithUser",
			ctx:    func() context.Context { return WithUser(context.Background(), alice) },
			want:   alice,
			wantOK: true,
		},
		{
			name: "no user in the context",
			ctx:  context.Background,
			hint: "ctx.Value returns nil for a missing key; use the two-result type assertion v, ok := x.(*User)",
		},
		{
			name: "nil user stored with WithUser",
			ctx:  func() context.Context { return WithUser(context.Background(), nil) },
			hint: "a nil *User passes the type assertion with ok == true; check that the pointer is not nil",
		},
		{
			name: "another package stored a string under the key \"user\"",
			ctx:  func() context.Context { return context.WithValue(context.Background(), "user", "mallory") },
			hint: "the value belongs to another package and is not yours; use an unexported key type, " +
				"such as type userKey struct{}",
		},
		{
			name: "another package stored a value after WithUser",
			ctx: func() context.Context {
				ctx := WithUser(context.Background(), alice)
				ctx = context.WithValue(ctx, "user", "mallory")

				return context.WithValue(ctx, otherKey{}, "something else")
			},
			want:   alice,
			wantOK: true,
			hint: "a value stored later under an equal key hides yours; " +
				"a key of your own unexported type cannot be equal to another package's key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, ok, panicked := callUserFromContext(tt.ctx())

			var msg string

			switch {
			case panicked != nil:
				msg = fmt.Sprintf("UserFromContext panicked: %v", panicked)
			case u != tt.want || ok != tt.wantOK:
				msg = fmt.Sprintf("UserFromContext returned (%s, %v); want (%s, %v)", describe(u), ok, describe(tt.want), tt.wantOK)
			default:
				return
			}

			if tt.hint != "" {
				msg += ". Hint: " + tt.hint
			}

			t.Error(msg)
		})
	}
}

func TestWithUserKeepsItsKeyPrivate(t *testing.T) {
	ctx := WithUser(context.Background(), &User{Name: "alice"})

	if v := ctx.Value("user"); v != nil {
		t.Errorf(`ctx.Value("user") = %v; want nil. Any package can read a value stored under a string key; `+
			"use a key of an unexported type", describe(v))
	}
}

func callUserFromContext(ctx context.Context) (u *User, ok bool, panicked any) {
	defer func() { panicked = recover() }()

	u, ok = UserFromContext(ctx)

	return u, ok, nil
}

func describe(v any) string {
	switch v := v.(type) {
	case *User:
		if v == nil {
			return "(*User)(nil)"
		}

		return fmt.Sprintf("&User{Name: %q}", v.Name)
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("%#v", v)
	}
}
